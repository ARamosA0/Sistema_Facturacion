// Package service holds the platform subscription's use cases: the admin's
// plans, the owner's plan and payment method, the gateway's callbacks, the
// renewal job and what the subscription allows the other modules.
package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/repository"
)

type Service struct {
	pool    *pgxpool.Pool
	gateway model.Gateway // nil until a gateway is configured: no checkout, no charge
}

func New(pool *pgxpool.Pool, gateway model.Gateway) *Service {
	return &Service{pool: pool, gateway: gateway}
}

var _ contracts.Subscriptions = (*Service)(nil)

func access(s repository.Subscription, now time.Time) model.Status {
	return model.Access(s.Trial, s.PaidThrough, s.MandateReference != nil, now)
}

// nextCharge is when to charge once the subscription has a plan and a payment
// method: at the end of the period, or at once when it is already over.
func nextCharge(s repository.Subscription, now time.Time) *time.Time {
	if !s.PlanID.Valid || s.MandateReference == nil {
		return nil
	}
	if st := access(s, now); st == model.Trial || st == model.Active {
		return &s.PaidThrough
	}
	return &now
}

func record(ctx context.Context, tx pgx.Tx, orgID, actor uuid.UUID, origin, action, resourceType, resourceID string, after any) error {
	m := audit.RequestMetaFrom(ctx)
	if origin == "" {
		origin = m.Origin
	}
	e := audit.Event{OrganizationID: orgID, ActorID: actor, Action: action, ResourceType: resourceType, ResourceID: resourceID,
		RequestID: m.RequestID, Origin: origin}
	e.After, _ = json.Marshal(after)
	return audit.NewService(tx).Record(ctx, e)
}

// Suspended reports whether the organization may only read, close what is open and pay.
func (s *Service) Suspended(ctx context.Context, orgID uuid.UUID) (bool, error) {
	sub, err := repository.GetSubscription(ctx, s.pool, orgID)
	return err == nil && access(sub, time.Now()) == model.Suspended, err
}

// PointsOfSaleLimit is the chosen plan's limit; 0 means none (also while on trial without a plan).
func (s *Service) PointsOfSaleLimit(ctx context.Context, orgID uuid.UUID) (int, error) {
	sub, err := repository.GetSubscription(ctx, s.pool, orgID)
	if err != nil || !sub.PlanID.Valid {
		return 0, err
	}
	p, err := repository.GetPlan(ctx, s.pool, sub.PlanID.UUID)
	if err != nil || p.MaxPointsOfSale == nil {
		return 0, err
	}
	return *p.MaxPointsOfSale, nil
}
