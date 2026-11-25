package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/repository"
)

// SetFiscalSetting turns issuance on or off for the organization (pos nil) or
// for one point of sale, overriding the organization's. Owner only; audited.
func (s *Service) SetFiscalSetting(ctx context.Context, p contracts.Principal, orgID uuid.UUID, pos *uuid.UUID, enabled bool) (model.FiscalSetting, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner); err != nil {
		return model.FiscalSetting{}, err
	}
	var setting model.FiscalSetting
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		var err error
		if setting, err = repository.UpsertFiscalSetting(ctx, tx, orgID, pos, enabled); err != nil {
			return err
		}
		resource := orgID
		if pos != nil {
			resource = *pos
		}
		return a.Record(ctx, event(ctx, p, orgID, "fiscal_settings.updated", "fiscal_settings", resource, setting))
	})
	return setting, err
}

// EffectiveIssuance tells whether a point's sales carry a fiscal choice: the
// worker's own point, or the one an owner (or admin) names.
func (s *Service) EffectiveIssuance(ctx context.Context, p contracts.Principal, orgID uuid.UUID, pos *uuid.UUID) (bool, error) {
	if p.Role == contracts.RoleWorker {
		own, err := sellerPoint(p, orgID)
		if err != nil {
			return false, err
		}
		pos = &own
	} else if err := p.AuthorizeOrganization(orgID); err != nil {
		return false, err
	}
	if pos == nil {
		return false, contracts.ValidationError{Field: "point_of_sale_id"}
	}
	return repository.IssueEnabled(ctx, s.pool, orgID, *pos)
}

// ListFiscalSettings is the organization's setting and each point's override.
func (s *Service) ListFiscalSettings(ctx context.Context, p contracts.Principal, orgID uuid.UUID) ([]model.FiscalSetting, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner, contracts.RoleAdmin); err != nil {
		return nil, err
	}
	return repository.ListFiscalSettings(ctx, s.pool, orgID)
}
