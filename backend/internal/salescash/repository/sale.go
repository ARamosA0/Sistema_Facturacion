package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

const saleColumns = `id, organization_id, cash_session_id, point_of_sale_id, seller_id, departure_id,
	passenger_count, unit_fare_amount, total_amount, currency, payment_method, status, created_at`

// LockIdempotencyKey serializes requests that share a key until commit, so a
// concurrent retry waits and then finds the sale the first one created.
func LockIdempotencyKey(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, key string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "sales:"+orgID.String()+":"+key)
	return err
}

func FindSaleByKey(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, key string) (model.Sale, bool, error) {
	rows, _ := tx.Query(ctx, `SELECT `+saleColumns+` FROM sales WHERE organization_id = $1 AND idempotency_key = $2`, orgID, key)
	s, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Sale])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Sale{}, false, nil
	}
	return s, err == nil, err
}

func InsertSale(ctx context.Context, tx pgx.Tx, s model.Sale, key string) (model.Sale, error) {
	rows, _ := tx.Query(ctx, `
		INSERT INTO sales (id, organization_id, cash_session_id, point_of_sale_id, seller_id, departure_id,
			passenger_count, unit_fare_amount, total_amount, currency, payment_method, idempotency_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING `+saleColumns,
		s.ID, s.OrganizationID, s.CashSessionID, s.PointOfSaleID, s.SellerID, s.DepartureID,
		s.PassengerCount, s.UnitFareAmount, s.TotalAmount, s.Currency, s.PaymentMethod, key)
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Sale])
}

// InsertSaleMovement records the cash a sale brings into its session.
func InsertSaleMovement(ctx context.Context, tx pgx.Tx, s model.Sale) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO cash_movements (organization_id, cash_session_id, sale_id, kind, amount)
		VALUES ($1, $2, $3, 'sale', $4)`, s.OrganizationID, s.CashSessionID, s.ID, s.TotalAmount)
	return err
}
