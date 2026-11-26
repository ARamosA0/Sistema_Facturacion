package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
)

// OpenInvoice is the month being charged.
type OpenInvoice struct {
	ID       uuid.UUID
	Amount   int64
	Currency string
	Attempts int
}

// OpenInvoiceOf returns the organization's open invoice, creating it with the
// plan's price when there is none.
func OpenInvoiceOf(ctx context.Context, tx pgx.Tx, orgID, planID uuid.UUID) (OpenInvoice, error) {
	var inv OpenInvoice
	err := tx.QueryRow(ctx, `SELECT id, amount, currency, attempts FROM subscription_invoices
		WHERE organization_id = $1 AND status = 'open'`, orgID).Scan(&inv.ID, &inv.Amount, &inv.Currency, &inv.Attempts)
	if !errors.Is(err, pgx.ErrNoRows) {
		return inv, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO subscription_invoices (id, organization_id, plan_id, amount, currency)
		SELECT $1, $2, id, price_amount, currency FROM subscription_plans WHERE id = $3
		RETURNING id, amount, currency, attempts`, uuid.Must(uuid.NewV7()), orgID, planID).
		Scan(&inv.ID, &inv.Amount, &inv.Currency, &inv.Attempts)
	return inv, err
}

// PayInvoice reports whether the invoice was still open.
func PayInvoice(ctx context.Context, tx pgx.Tx, id uuid.UUID, chargeRef string, start, end time.Time) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE subscription_invoices SET status = 'paid', charge_reference = $2, period_start = $3,
		period_end = $4, paid_at = now() WHERE id = $1 AND status = 'open'`, id, chargeRef, start, end)
	return tag.RowsAffected() == 1, err
}

// DeclineInvoice counts a decline of the charge made with attempts; false if
// another answer for it was already counted.
func DeclineInvoice(ctx context.Context, tx pgx.Tx, id uuid.UUID, attempts int) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE subscription_invoices SET attempts = attempts + 1
		WHERE id = $1 AND status = 'open' AND attempts = $2`, id, attempts)
	return tag.RowsAffected() == 1, err
}

// ListInvoices lists the organization's invoices, newest first.
func ListInvoices(ctx context.Context, q querier, orgID uuid.UUID) ([]model.Invoice, error) {
	rows, _ := q.Query(ctx, `SELECT i.id, p.name, i.amount, i.currency, i.status, i.attempts, i.period_start, i.period_end,
			i.paid_at, i.created_at
		FROM subscription_invoices i JOIN subscription_plans p ON p.id = i.plan_id
		WHERE i.organization_id = $1 ORDER BY i.created_at DESC`, orgID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Invoice])
}
