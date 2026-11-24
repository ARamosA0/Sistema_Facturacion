package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

// querier is satisfied by *pgxpool.Pool and pgx.Tx.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

const dayColumns = `id, point_of_sale_id, status, opened_by, opened_at, closed_by, closed_at,
	(SELECT coalesce(sum(s.total_amount), 0) FROM daily_sales s
	 WHERE s.organization_id = reported_business_days.organization_id AND s.business_day_id = reported_business_days.id)`

// OpenDay is idempotent: redelivery keeps the first row.
func OpenDay(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, d contracts.BusinessDayOpened) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO reported_business_days (id, organization_id, point_of_sale_id, status, opened_by, opened_at)
		VALUES ($1, $2, $3, 'open', $4, $5) ON CONFLICT (id) DO NOTHING`,
		d.BusinessDayID, orgID, d.PointOfSaleID, d.OpenedBy, d.OpenedAt)
	return err
}

// CloseDay is idempotent and does not need the opening event first.
func CloseDay(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, z contracts.BusinessDayClosed) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO reported_business_days (id, organization_id, point_of_sale_id, status, opened_by, opened_at, closed_by, closed_at)
		VALUES ($1, $2, $3, 'closed', $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET status = 'closed', closed_by = EXCLUDED.closed_by, closed_at = EXCLUDED.closed_at`,
		z.BusinessDayID, orgID, z.PointOfSaleID, z.OpenedBy, z.OpenedAt, z.ClosedBy, z.ClosedAt)
	return err
}

// ListDays returns the days of one point (or of every point when pointID is
// uuid.Nil), newest first.
// shortcut: returns every day; paginate when a point accumulates years of days.
func ListDays(ctx context.Context, q querier, orgID, pointID uuid.UUID) ([]model.BusinessDaySummary, error) {
	rows, _ := q.Query(ctx, `SELECT `+dayColumns+` FROM reported_business_days
		WHERE organization_id = $1 AND ($2::uuid IS NULL OR point_of_sale_id = $2)
		ORDER BY opened_at DESC, id DESC`, orgID, nullable(pointID))
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.BusinessDaySummary])
}

func LatestDay(ctx context.Context, q querier, orgID, pointID uuid.UUID) (model.BusinessDaySummary, error) {
	rows, _ := q.Query(ctx, `SELECT `+dayColumns+` FROM reported_business_days
		WHERE organization_id = $1 AND ($2::uuid IS NULL OR point_of_sale_id = $2)
		ORDER BY opened_at DESC, id DESC LIMIT 1`, orgID, nullable(pointID))
	return oneDay(rows)
}

func FindDay(ctx context.Context, q querier, orgID, id uuid.UUID) (model.BusinessDaySummary, error) {
	rows, _ := q.Query(ctx, `SELECT `+dayColumns+` FROM reported_business_days
		WHERE organization_id = $1 AND id = $2`, orgID, id)
	return oneDay(rows)
}

func oneDay(rows pgx.Rows) (model.BusinessDaySummary, error) {
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.BusinessDaySummary])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.BusinessDaySummary{}, contracts.ErrNotFound
	}
	return d, err
}

func nullable(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: id != uuid.Nil} }
