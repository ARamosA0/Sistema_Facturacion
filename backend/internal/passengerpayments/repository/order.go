package repository

import (
	"context"
	"errors"
	"time"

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

// OrderRow is an order as the owner's history lists it.
type OrderRow struct {
	ID                uuid.UUID  `json:"id"`
	SaleID            uuid.UUID  `json:"sale_id"`
	PointOfSaleID     uuid.UUID  `json:"point_of_sale_id"`
	Provider          string     `json:"provider"`
	ProviderReference string     `json:"provider_reference"`
	Amount            int64      `json:"amount"`
	Currency          string     `json:"currency"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	ExpiresAt         time.Time  `json:"expires_at"`
	PaidAt            *time.Time `json:"paid_at"`
}

// ListOrders lists the organization's orders created in [from, to), newest first.
func ListOrders(ctx context.Context, q querier, orgID uuid.UUID, from, to time.Time) ([]OrderRow, error) {
	rows, err := q.Query(ctx, `SELECT id, sale_id, point_of_sale_id, provider, provider_reference, amount, currency, status,
			created_at, expires_at, paid_at
		FROM passenger_payment_orders WHERE organization_id = $1 AND created_at >= $2 AND created_at < $3
		ORDER BY created_at DESC`, orgID, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[OrderRow])
}
