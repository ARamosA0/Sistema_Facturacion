package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/repository"
)

// ChargeDue charges the subscriptions whose renewal or retry is due, of every
// organization (the worker calls it). It returns how many were answered.
func (s *Service) ChargeDue(ctx context.Context) (int, error) {
	if s.gateway == nil {
		return 0, nil
	}
	due, err := repository.DueOrganizations(ctx, s.pool, 50)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, orgID := range due {
		answered, err := s.charge(ctx, orgID)
		if err != nil {
			return n, err
		}
		if answered {
			n++
		}
	}
	return n, nil
}

// charge records the invoice before calling the gateway, so a lost answer is
// asked again with the same idempotency key and never charges twice.
func (s *Service) charge(ctx context.Context, orgID uuid.UUID) (bool, error) {
	var inv repository.OpenInvoice
	var mandate string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		sub, err := repository.LockSubscription(ctx, tx, orgID)
		if err != nil || sub.NextChargeAt == nil || sub.NextChargeAt.After(time.Now()) {
			return err // charged meanwhile
		}
		mandate = *sub.MandateReference
		inv, err = repository.OpenInvoiceOf(ctx, tx, orgID, sub.PlanID.UUID)
		return err
	})
	if err != nil || mandate == "" {
		return false, err
	}
	res, err := s.gateway.Charge(ctx, model.Charge{
		MandateReference: mandate, IdempotencyKey: fmt.Sprintf("%s:%d", inv.ID, inv.Attempts), Amount: inv.Amount, Currency: inv.Currency,
	})
	if err != nil {
		// shortcut: asked again on every worker tick; back off if a gateway outage floods it.
		slog.WarnContext(ctx, "subscription charge unanswered: asked again later", "organization_id", orgID, "invoice_id", inv.ID, "error", err)
		return false, nil
	}
	return true, pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		sub, err := repository.LockSubscription(ctx, tx, orgID)
		if err != nil {
			return err
		}
		now := time.Now()
		if res.Paid {
			through := model.PaidThrough(access(sub, now), sub.PaidThrough, now)
			if ok, err := repository.PayInvoice(ctx, tx, inv.ID, res.Reference, through.AddDate(0, -1, 0), through); err != nil || !ok {
				return err
			}
			if err := repository.Renew(ctx, tx, orgID, through); err != nil {
				return err
			}
			return record(ctx, tx, orgID, uuid.Nil, "worker", "subscription.renewed", "subscription_invoice", inv.ID.String(),
				map[string]any{"amount": inv.Amount, "paid_through": through})
		}
		if ok, err := repository.DeclineInvoice(ctx, tx, inv.ID, inv.Attempts); err != nil || !ok {
			return err
		}
		var next *time.Time
		if at, ok := model.NextRetry(sub.PaidThrough, now); ok {
			next = &at
		}
		if err := repository.SetNextCharge(ctx, tx, orgID, next); err != nil {
			return err
		}
		return record(ctx, tx, orgID, uuid.Nil, "worker", "subscription.charge_declined", "subscription_invoice", inv.ID.String(),
			map[string]any{"attempt": inv.Attempts + 1, "next_charge_at": next})
	})
}
