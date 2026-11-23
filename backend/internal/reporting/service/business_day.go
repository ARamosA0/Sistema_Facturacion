package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/repository"
)

// Both day projections are idempotent writes, so redelivery needs no dedup.
func (s *Service) projectDayOpened(ctx context.Context, e contracts.Event) error {
	var d contracts.BusinessDayOpened
	if err := json.Unmarshal(e.Payload, &d); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return repository.OpenDay(ctx, tx, e.OrganizationID, d) })
}

func (s *Service) projectDayClosed(ctx context.Context, e contracts.Event) error {
	var z contracts.BusinessDayClosed
	if err := json.Unmarshal(e.Payload, &z); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return repository.CloseDay(ctx, tx, e.OrganizationID, z) })
}

// BusinessDays lists operational days, newest first: a worker only its own
// point's; owners and admins every point's, optionally one.
func (s *Service) BusinessDays(ctx context.Context, p contracts.Principal, orgID, pointID uuid.UUID) ([]model.BusinessDaySummary, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleAdmin, contracts.RoleOwner, contracts.RoleWorker); err != nil {
		return nil, err
	}
	if p.Role == contracts.RoleWorker {
		if !p.PointOfSaleID.Valid || (pointID != uuid.Nil && pointID != p.PointOfSaleID.UUID) {
			return nil, contracts.ErrForbidden
		}
		pointID = p.PointOfSaleID.UUID
	}
	return repository.ListDays(ctx, s.pool, orgID, pointID)
}
