package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
)

const orderColumns = `id, sale_id, provider, provider_reference, amount, currency, status, expires_at, payment_url, qr_data`

// StoredOrder is an order with what verifying its callbacks needs.
type StoredOrder struct {
	model.Order
	OrganizationID uuid.UUID
	SecretName     string
}

func scanOrder(row pgx.Row) (StoredOrder, error) {
	var o StoredOrder
	err := row.Scan(&o.ID, &o.SaleID, &o.Provider, &o.ProviderReference, &o.Amount, &o.Currency, &o.Status,
		&o.ExpiresAt, &o.PaymentURL, &o.QRData, &o.OrganizationID, &o.SecretName)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, contracts.ErrNotFound
	}
	return o, err
}

func OrderOfSale(ctx context.Context, q querier, orgID, saleID uuid.UUID) (StoredOrder, error) {
	return scanOrder(q.QueryRow(ctx, `SELECT `+orderColumns+`, organization_id, secret_name
		FROM passenger_payment_orders WHERE organization_id = $1 AND sale_id = $2`, orgID, saleID))
}

// OrderOfPointSale is the sale's order only if the sale is of that point of sale.
func OrderOfPointSale(ctx context.Context, q querier, orgID, posID, saleID uuid.UUID) (StoredOrder, error) {
	return scanOrder(q.QueryRow(ctx, `SELECT `+orderColumns+`, organization_id, secret_name
		FROM passenger_payment_orders WHERE organization_id = $1 AND point_of_sale_id = $2 AND sale_id = $3`, orgID, posID, saleID))
}

// LockOrder finds an order by its ID alone: a callback carries no tenant. The ID is unguessable.
func LockOrder(ctx context.Context, q querier, id uuid.UUID) (StoredOrder, error) {
	return scanOrder(q.QueryRow(ctx, `SELECT `+orderColumns+`, organization_id, secret_name
		FROM passenger_payment_orders WHERE id = $1 FOR UPDATE`, id))
}

// InsertOrder returns contracts.ErrConflict when the sale already has an order.
func InsertOrder(ctx context.Context, q querier, o StoredOrder, posID uuid.UUID) (model.Order, error) {
	err := q.QueryRow(ctx, `
		INSERT INTO passenger_payment_orders (id, organization_id, sale_id, point_of_sale_id, provider, secret_name,
			provider_reference, amount, currency, expires_at, payment_url, qr_data)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING status`,
		o.ID, o.OrganizationID, o.SaleID, posID, o.Provider, o.SecretName, o.ProviderReference, o.Amount, o.Currency,
		o.ExpiresAt, o.PaymentURL, o.QRData).Scan(&o.Status)
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return model.Order{}, contracts.ErrConflict
	}
	return o.Order, err
}

func SetOrderStatus(ctx context.Context, q querier, id uuid.UUID, status string) error {
	_, err := q.Exec(ctx, `UPDATE passenger_payment_orders SET status = $2, paid_at = coalesce(paid_at, now()) WHERE id = $1`, id, status)
	return err
}

// RecordCallback keeps a verified callback once per provider event: a retry of
// the same event leaves the first record as it is.
func RecordCallback(ctx context.Context, q querier, provider, eventID string, orderID uuid.UUID, outcome string, body []byte) error {
	_, err := q.Exec(ctx, `
		INSERT INTO passenger_payment_webhooks (provider, event_id, order_id, outcome, body)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`, provider, eventID, orderID, outcome, body)
	return err
}
