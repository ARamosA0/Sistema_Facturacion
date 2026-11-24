package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

const documentColumns = `id, organization_id, cash_session_id, point_of_sale_id, object_key, closed_by`

// InsertCashCloseDocument keeps the first row of a session: redelivery is a no-op.
func InsertCashCloseDocument(ctx context.Context, pool *pgxpool.Pool, orgID, sessionID, posID uuid.UUID, key string, closedBy uuid.UUID, closedAt time.Time) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO cash_close_documents (organization_id, cash_session_id, point_of_sale_id, object_key, closed_by, closed_at)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (cash_session_id) DO NOTHING`, orgID, sessionID, posID, key, closedBy, closedAt)
	return err
}

// InsertZCloseDocument keeps the first row of a business day: redelivery is a no-op.
func InsertZCloseDocument(ctx context.Context, pool *pgxpool.Pool, orgID, dayID, posID uuid.UUID, key string, closedBy uuid.UUID, closedAt time.Time) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO cash_close_documents (organization_id, business_day_id, point_of_sale_id, object_key, closed_by, closed_at)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (business_day_id) DO NOTHING`, orgID, dayID, posID, key, closedBy, closedAt)
	return err
}

// LatestXClosedBy is the X close document the user did last.
func LatestXClosedBy(ctx context.Context, pool *pgxpool.Pool, orgID, userID uuid.UUID) (model.CashCloseDocument, error) {
	rows, _ := pool.Query(ctx, `SELECT `+documentColumns+` FROM cash_close_documents
		WHERE organization_id = $1 AND closed_by = $2 AND cash_session_id IS NOT NULL
		ORDER BY closed_at DESC, id DESC LIMIT 1`, orgID, userID)
	return oneDocument(rows)
}

// LatestZOfPoint is the point's most recent Z close document. Documents stored
// before closed_at existed have none: NULLs would sort first, so they are left out.
func LatestZOfPoint(ctx context.Context, pool *pgxpool.Pool, orgID, posID uuid.UUID) (model.CashCloseDocument, error) {
	rows, _ := pool.Query(ctx, `SELECT `+documentColumns+` FROM cash_close_documents
		WHERE organization_id = $1 AND point_of_sale_id = $2 AND business_day_id IS NOT NULL AND closed_at IS NOT NULL
		ORDER BY closed_at DESC, id DESC LIMIT 1`, orgID, posID)
	return oneDocument(rows)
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
