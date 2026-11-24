// Package service holds the transport use cases. The organization's owner (or
// a platform admin, audited) administers routes and departures.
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
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// administrators may create and read routes and departures.
var administrators = []contracts.Role{contracts.RoleAdmin, contracts.RoleOwner}

// inTx runs fn and records its audit event atomically.
func (s *Service) inTx(ctx context.Context, fn func(tx pgx.Tx, a *audit.Service) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(tx, audit.NewService(tx)) })
}

func event(ctx context.Context, actor contracts.Principal, orgID uuid.UUID, action, resourceType string, resourceID uuid.UUID, after any) audit.Event {
	m := audit.RequestMetaFrom(ctx)
	return audit.Event{
		OrganizationID: orgID, ActorID: actor.UserID, Action: action, ResourceType: resourceType,
		ResourceID: resourceID.String(), RequestID: m.RequestID, Origin: m.Origin, After: marshal(after),
	}
}

func marshal(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
