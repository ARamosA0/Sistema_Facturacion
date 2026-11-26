package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

func (s *Service) CreatePointOfSale(ctx context.Context, p model.Principal, orgID uuid.UUID, name string) (model.PointOfSale, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return model.PointOfSale{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return model.PointOfSale{}, model.ValidationError{Field: "name"}
	}
	var pos model.PointOfSale
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if err := s.withinPlan(ctx, tx, orgID); err != nil {
			return err
		}
		var err error
		if pos, err = repository.InsertPointOfSale(ctx, tx, orgID, name); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, some(orgID), "point_of_sale.created", "point_of_sale", pos.ID, pos))
	})
	return pos, err
}

func (s *Service) ListPointsOfSale(ctx context.Context, p model.Principal, orgID uuid.UUID) ([]model.PointOfSale, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return nil, err
	}
	return repository.ListPointsOfSale(ctx, s.pool, orgID)
}

// GetPointOfSale: a worker may read only its own point of sale; any other ID
// is forbidden whether or not it exists.
func (s *Service) GetPointOfSale(ctx context.Context, p model.Principal, orgID, posID uuid.UUID) (model.PointOfSale, error) {
	if err := p.AuthorizeOrganization(orgID); err != nil {
		return model.PointOfSale{}, err
	}
	if p.Role == model.RoleWorker && (!p.PointOfSaleID.Valid || p.PointOfSaleID.UUID != posID) {
		return model.PointOfSale{}, model.ErrForbidden
	}
	return repository.FindPointOfSale(ctx, s.pool, orgID, posID)
}

// withinPlan refuses a point of sale beyond the plan's limit. The lock on the
// organization's row serializes it with a plan change, which takes it too.
func (s *Service) withinPlan(ctx context.Context, tx pgx.Tx, orgID uuid.UUID) error {
	if s.Subscriptions == nil {
		return nil
	}
	n, err := repository.LockAndCountPointsOfSale(ctx, tx, orgID)
	if err != nil {
		return err
	}
	limit, err := s.Subscriptions.PointsOfSaleLimit(ctx, orgID)
	if err == nil && limit > 0 && n >= limit {
		return contracts.ErrPlanLimit
	}
	return err
}
