package service

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

var rucPattern = regexp.MustCompile(`^[0-9]{11}$`)

func (s *Service) ListOrganizations(ctx context.Context, p model.Principal) ([]model.Organization, error) {
	if p.Role != model.RoleAdmin {
		return nil, model.ErrForbidden
	}
	return repository.ListOrganizations(ctx, s.pool)
}

func (s *Service) GetOrganization(ctx context.Context, p model.Principal, orgID uuid.UUID) (model.Organization, error) {
	if err := p.AuthorizeOrganization(orgID); err != nil {
		return model.Organization{}, err
	}
	return repository.FindOrganization(ctx, s.pool, orgID)
}

// CreateOrganization registers a company together with its first owner.
func (s *Service) CreateOrganization(ctx context.Context, p model.Principal, in model.CreateOrganizationInput) (model.Organization, model.User, error) {
	if p.Role != model.RoleAdmin {
		return model.Organization{}, model.User{}, model.ErrForbidden
	}
	legalName := strings.TrimSpace(in.LegalName)
	if legalName == "" {
		return model.Organization{}, model.User{}, model.ValidationError{Field: "legal_name"}
	}
	if in.TaxID != nil && !rucPattern.MatchString(*in.TaxID) {
		return model.Organization{}, model.User{}, model.ValidationError{Field: "tax_id"}
	}
	owner := model.User{Email: normalizeEmail(in.OwnerEmail), Role: model.RoleOwner}
	hash, err := validateCredentials(owner.Email, in.OwnerPassword)
	if err != nil {
		if v, ok := err.(model.ValidationError); ok {
			err = model.ValidationError{Field: "owner." + v.Field}
		}
		return model.Organization{}, model.User{}, err
	}

	var org model.Organization
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if org, err = repository.InsertOrganization(ctx, tx, legalName, in.TaxID); err != nil {
			return err
		}
		owner.OrganizationID = some(org.ID)
		if owner, err = repository.InsertUser(ctx, tx, owner, hash); err != nil {
			return err
		}
		if err := a.Record(ctx, event(ctx, p, some(org.ID), "organization.created", "organization", org.ID, org)); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, some(org.ID), "owner.created", "user", owner.ID,
			map[string]any{"email": owner.Email, "role": owner.Role}))
	})
	return org, owner, err
}
