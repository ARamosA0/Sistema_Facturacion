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

// UpdateOrganization replaces the organization's commercial and contact data.
// The legal name and RUC are the admin's to change: an owner sending
// different ones is refused. Audited with the values before and after.
func (s *Service) UpdateOrganization(ctx context.Context, p model.Principal, orgID uuid.UUID, in model.OrganizationProfileInput) (model.Organization, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return model.Organization{}, err
	}
	var next model.Organization
	var err error
	for _, f := range []struct {
		dst     **string
		src     *string
		field   string
		pattern *regexp.Regexp
	}{
		{&next.TradeName, in.TradeName, "trade_name", nil},
		{&next.FiscalAddress, in.FiscalAddress, "fiscal_address", nil},
		{&next.Department, in.Department, "department", nil},
		{&next.Province, in.Province, "province", nil},
		{&next.District, in.District, "district", nil},
		{&next.Ubigeo, in.Ubigeo, "ubigeo", ubigeoPattern},
		{&next.Phone, in.Phone, "phone", phonePattern},
	} {
		if *f.dst, err = optional(f.src, f.field, f.pattern); err != nil {
			return model.Organization{}, err
		}
	}
	if next.ContactEmail, err = optionalEmail(in.ContactEmail, "contact_email"); err != nil {
		return model.Organization{}, err
	}
	if in.LegalName != nil && strings.TrimSpace(*in.LegalName) == "" {
		return model.Organization{}, model.ValidationError{Field: "legal_name"}
	}
	if in.TaxID != nil && !rucPattern.MatchString(*in.TaxID) {
		return model.Organization{}, model.ValidationError{Field: "tax_id"}
	}
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		before, err := repository.FindOrganizationForUpdate(ctx, tx, orgID)
		if err != nil {
			return err
		}
		next.ID, next.LegalName, next.TaxID = before.ID, before.LegalName, before.TaxID
		if in.LegalName != nil {
			next.LegalName = strings.TrimSpace(*in.LegalName)
		}
		if in.TaxID != nil {
			next.TaxID = in.TaxID
		}
		if p.Role != model.RoleAdmin && (next.LegalName != before.LegalName || !samePtr(next.TaxID, before.TaxID)) {
			return model.ErrForbidden
		}
		if next, err = repository.UpdateOrganization(ctx, tx, next); err != nil {
			return err
		}
		return a.Record(ctx, changed(ctx, p, some(orgID), "organization.updated", "organization", orgID, before, next))
	})
	return next, err
}

func samePtr(a, b *string) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
