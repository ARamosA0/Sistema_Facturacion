package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

const documentColumns = `id, organization_id, cash_session_id, point_of_sale_id, object_key`

// InsertCashCloseDocument keeps the first row of a session: redelivery is a no-op.
func InsertCashCloseDocument(ctx context.Context, pool *pgxpool.Pool, orgID, sessionID, posID uuid.UUID, key string) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO cash_close_documents (organization_id, cash_session_id, point_of_sale_id, object_key)
		VALUES ($1, $2, $3, $4) ON CONFLICT (cash_session_id) DO NOTHING`, orgID, sessionID, posID, key)
	return err
}

// InsertZCloseDocument keeps the first row of a business day: redelivery is a no-op.
func InsertZCloseDocument(ctx context.Context, pool *pgxpool.Pool, orgID, dayID, posID uuid.UUID, key string) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO cash_close_documents (organization_id, business_day_id, point_of_sale_id, object_key)
		VALUES ($1, $2, $3, $4) ON CONFLICT (business_day_id) DO NOTHING`, orgID, dayID, posID, key)
	return err
}

func FindDocumentByDay(ctx context.Context, pool *pgxpool.Pool, orgID, dayID uuid.UUID) (model.CashCloseDocument, error) {
	rows, _ := pool.Query(ctx, `SELECT `+documentColumns+` FROM cash_close_documents
		WHERE organization_id = $1 AND business_day_id = $2`, orgID, dayID)
	return oneDocument(rows)
}

func FindDocumentBySession(ctx context.Context, pool *pgxpool.Pool, orgID, sessionID uuid.UUID) (model.CashCloseDocument, error) {
	rows, _ := pool.Query(ctx, `SELECT `+documentColumns+` FROM cash_close_documents
		WHERE organization_id = $1 AND cash_session_id = $2`, orgID, sessionID)
	return oneDocument(rows)
}

func FindDocument(ctx context.Context, pool *pgxpool.Pool, orgID, id uuid.UUID) (model.CashCloseDocument, error) {
	rows, _ := pool.Query(ctx, `SELECT `+documentColumns+` FROM cash_close_documents
		WHERE organization_id = $1 AND id = $2`, orgID, id)
	return oneDocument(rows)
}

func oneDocument(rows pgx.Rows) (model.CashCloseDocument, error) {
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.CashCloseDocument])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.CashCloseDocument{}, contracts.ErrNotFound
	}
	return d, err
}
