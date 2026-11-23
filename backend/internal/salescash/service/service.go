// Package service holds the sales and cash use cases. Only a worker, at its
// own point of sale, opens cash sessions and sells.
package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

type Service struct {
	pool     *pgxpool.Pool
	capacity contracts.CapacityGateway
}

func New(pool *pgxpool.Pool, capacity contracts.CapacityGateway) *Service {
	return &Service{pool: pool, capacity: capacity}
}

// sellerPoint returns the point of sale of a worker of orgID; any other
// principal may not operate cash.
func sellerPoint(p contracts.Principal, orgID uuid.UUID) (uuid.UUID, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleWorker); err != nil {
		return uuid.Nil, err
	}
	if !p.PointOfSaleID.Valid {
		return uuid.Nil, contracts.ErrForbidden
	}
	return p.PointOfSaleID.UUID, nil
}

// inTx runs fn and its audit events atomically.
func (s *Service) inTx(ctx context.Context, fn func(tx pgx.Tx, a *audit.Service) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(tx, audit.NewService(tx)) })
}

func event(ctx context.Context, actor contracts.Principal, orgID uuid.UUID, action, resourceType string, resourceID uuid.UUID, after any) audit.Event {
	m := audit.RequestMetaFrom(ctx)
	payload, _ := json.Marshal(after)
	return audit.Event{
		OrganizationID: orgID, ActorID: actor.UserID, Action: action, ResourceType: resourceType,
		ResourceID: resourceID.String(), RequestID: m.RequestID, Origin: m.Origin, After: payload,
	}
}
