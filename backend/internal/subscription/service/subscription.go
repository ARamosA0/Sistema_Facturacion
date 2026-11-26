package service

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/repository"
)

// Subscription is the organization's subscription as its owner (or the admin) reads it.
func (s *Service) Subscription(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (model.Subscription, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner, contracts.RoleAdmin); err != nil {
		return model.Subscription{}, err
	}
	return s.view(ctx, orgID)
}

func (s *Service) view(ctx context.Context, orgID uuid.UUID) (model.Subscription, error) {
	sub, err := repository.GetSubscription(ctx, s.pool, orgID)
	if err != nil {
		return model.Subscription{}, err
	}
	v := model.Subscription{
		Status: access(sub, time.Now()), PaidThrough: sub.PaidThrough, GraceEndsAt: sub.PaidThrough.Add(model.GracePeriod),
		HasPaymentMethod: sub.MandateReference != nil, NextChargeAt: sub.NextChargeAt,
	}
	if sub.PlanID.Valid {
		plan, err := repository.GetPlan(ctx, s.pool, sub.PlanID.UUID)
		if err != nil {
			return v, err
		}
		v.Plan = &plan
	}
	if v.Plans, err = repository.ListPlans(ctx, s.pool, true); err != nil {
		return v, err
	}
	v.Invoices, err = repository.ListInvoices(ctx, s.pool, orgID)
	return v, err
}

// ChoosePlan sets the plan the next renewal charges. Its limit of points of
// sale holds at once, so a plan below the organization's points is refused.
func (s *Service) ChoosePlan(ctx context.Context, p contracts.Principal, orgID, planID uuid.UUID) (model.Subscription, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner); err != nil {
		return model.Subscription{}, err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		points, err := repository.CountPointsOfSale(ctx, tx, orgID)
		if err != nil {
			return err
		}
		plan, err := repository.GetPlan(ctx, tx, planID)
		if errors.Is(err, contracts.ErrNotFound) || err == nil && !plan.Active {
			return contracts.ValidationError{Field: "plan_id"}
		} else if err != nil {
			return err
		}
		if plan.MaxPointsOfSale != nil && points > *plan.MaxPointsOfSale {
			return contracts.ErrPlanLimit
		}
		sub, err := repository.LockSubscription(ctx, tx, orgID)
		if err != nil {
			return err
		}
		sub.PlanID = uuid.NullUUID{UUID: planID, Valid: true}
		if err := repository.SetPlan(ctx, tx, orgID, planID, nextCharge(sub, time.Now())); err != nil {
			return err
		}
		return record(ctx, tx, orgID, p.UserID, "", "subscription.plan_chosen", "subscription", orgID.String(),
			map[string]any{"plan_id": planID, "plan": plan.Name})
	})
	if err != nil {
		return model.Subscription{}, err
	}
	return s.view(ctx, orgID)
}

// StartCheckout opens the gateway's page where the owner stores the payment
// method the renewals are charged to.
func (s *Service) StartCheckout(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (string, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner); err != nil {
		return "", err
	}
	if s.gateway == nil {
		return "", model.ErrNoGateway
	}
	id := uuid.Must(uuid.NewV7())
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.InsertCheckout(ctx, tx, id, orgID, s.gateway.Name(), p.UserID); err != nil {
			return err
		}
		return record(ctx, tx, orgID, p.UserID, "", "subscription.checkout_started", "subscription_checkout", id.String(),
			map[string]string{"gateway": s.gateway.Name()})
	})
	if err != nil {
		return "", err
	}
	return s.gateway.CreateMandate(ctx, id)
}

// HandleWebhook applies a gateway callback that stores an owner's payment
// method. A forged one is model.ErrUnverified and is not kept; a repeated one
// changes nothing. With a plan, the charge is scheduled.
func (s *Service) HandleWebhook(ctx context.Context, gateway string, h http.Header, body []byte) error {
	if s.gateway == nil || gateway != s.gateway.Name() {
		return contracts.ErrNotFound
	}
	e, err := s.gateway.VerifyWebhook(h, body)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		orgID, owner, first, err := repository.CompleteCheckout(ctx, tx, gateway, e.EventID, e.CheckoutID, body)
		if err != nil || !first {
			return err
		}
		sub, err := repository.LockSubscription(ctx, tx, orgID)
		if err != nil {
			return err
		}
		sub.MandateReference = &e.MandateReference
		if err := repository.SetMandate(ctx, tx, orgID, gateway, e.MandateReference, nextCharge(sub, time.Now())); err != nil {
			return err
		}
		return record(ctx, tx, orgID, owner, "gateway:"+gateway, "subscription.payment_method_stored", "subscription",
			orgID.String(), map[string]string{"gateway": gateway, "checkout_id": e.CheckoutID.String()})
	})
}
