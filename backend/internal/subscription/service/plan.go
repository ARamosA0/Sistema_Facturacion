package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/repository"
)

// CreatePlan adds a plan to the catalog. Only the platform admin manages plans;
// a plan is never edited: another price is another plan.
func (s *Service) CreatePlan(ctx context.Context, p contracts.Principal, in model.PlanInput) (model.Plan, error) {
	if p.Role != contracts.RoleAdmin {
		return model.Plan{}, contracts.ErrForbidden
	}
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return model.Plan{}, contracts.ValidationError{Field: "name"}
	case in.PriceAmount <= 0:
		return model.Plan{}, contracts.ValidationError{Field: "price_amount"}
	case in.MaxPointsOfSale != nil && *in.MaxPointsOfSale <= 0:
		return model.Plan{}, contracts.ValidationError{Field: "max_points_of_sale"}
	}
	var plan model.Plan
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if plan, err = repository.InsertPlan(ctx, tx, uuid.Must(uuid.NewV7()), in); err != nil {
			return err
		}
		return record(ctx, tx, uuid.Nil, p.UserID, "", "subscription_plan.created", "subscription_plan", plan.ID.String(), plan)
	})
	return plan, err
}

// SetPlanActive retires a plan from, or returns it to, what owners may choose.
// The organizations already on it keep it.
func (s *Service) SetPlanActive(ctx context.Context, p contracts.Principal, id uuid.UUID, active bool) (model.Plan, error) {
	if p.Role != contracts.RoleAdmin {
		return model.Plan{}, contracts.ErrForbidden
	}
	var plan model.Plan
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if plan, err = repository.SetPlanActive(ctx, tx, id, active); err != nil {
			return err
		}
		return record(ctx, tx, uuid.Nil, p.UserID, "", "subscription_plan.updated", "subscription_plan", plan.ID.String(), plan)
	})
	return plan, err
}

func (s *Service) ListPlans(ctx context.Context, p contracts.Principal) ([]model.Plan, error) {
	if p.Role != contracts.RoleAdmin {
		return nil, contracts.ErrForbidden
	}
	return repository.ListPlans(ctx, s.pool, false)
}
