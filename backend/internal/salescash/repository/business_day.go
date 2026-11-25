package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

const dayColumns = `id, organization_id, point_of_sale_id, status, opened_by, opened_at, closed_by, closed_at`

// InsertDay reports a point of sale whose previous day has no Z yet as ErrBusinessDayOpen.
func InsertDay(ctx context.Context, q querier, orgID, posID, openedBy uuid.UUID) (model.BusinessDay, error) {
	rows, _ := q.Query(ctx, `
		INSERT INTO business_days (organization_id, point_of_sale_id, opened_by)
		VALUES ($1, $2, $3) RETURNING `+dayColumns, orgID, posID, openedBy)
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.BusinessDay])
	if pgCode(err) == pgUniqueViolation {
		return model.BusinessDay{}, model.ErrBusinessDayOpen
	}
	return d, err
}

func FindOpenDay(ctx context.Context, q querier, orgID, posID uuid.UUID) (model.BusinessDay, error) {
	rows, _ := q.Query(ctx, `SELECT `+dayColumns+` FROM business_days
		WHERE organization_id = $1 AND point_of_sale_id = $2 AND status = 'open'`, orgID, posID)
	return oneDay(rows)
}

// LockOpenDay share-locks the point's open day until commit, so a Z waits for
// a register opening in flight; an opening that waited on a Z finds no open day.
func LockOpenDay(ctx context.Context, tx pgx.Tx, orgID, posID uuid.UUID) (model.BusinessDay, error) {
	rows, _ := tx.Query(ctx, `SELECT `+dayColumns+` FROM business_days
		WHERE organization_id = $1 AND point_of_sale_id = $2 AND status = 'open' FOR SHARE`, orgID, posID)
	return oneDay(rows)
}

// LockDayForClose takes the exclusive lock the Z needs: it waits for register
// openings in flight (which hold share locks).
func LockDayForClose(ctx context.Context, tx pgx.Tx, orgID, id uuid.UUID) (model.BusinessDay, error) {
	rows, _ := tx.Query(ctx, `SELECT `+dayColumns+` FROM business_days
		WHERE organization_id = $1 AND id = $2 FOR UPDATE`, orgID, id)
	return oneDay(rows)
}

func CountOpenSessions(ctx context.Context, tx pgx.Tx, orgID, dayID uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM cash_sessions
		WHERE organization_id = $1 AND business_day_id = $2 AND status = 'open'`, orgID, dayID).Scan(&n)
	return n, err
}

// DayShifts returns the X close of every register of a day whose registers are
// all closed, in opening order. Expected cash is opening plus cash sales.
func DayShifts(ctx context.Context, tx pgx.Tx, orgID, dayID uuid.UUID) ([]contracts.CashSessionClosed, error) {
	rows, _ := tx.Query(ctx, `
		SELECT s.id, s.business_day_id, s.point_of_sale_id, s.opened_by, s.opened_at, s.closed_at, s.closed_by, s.opening_amount,
		       s.expected_amount - s.opening_amount, coalesce(s.digital_sales_amount, 0),
		       s.expected_amount, s.declared_amount, s.difference_amount,
		       count(sa.id)::int, coalesce(sum(sa.passenger_count), 0)::int, s.currency
		FROM cash_sessions s
		LEFT JOIN sales sa ON sa.organization_id = s.organization_id AND sa.cash_session_id = s.id AND sa.status = 'confirmed'
		WHERE s.organization_id = $1 AND s.business_day_id = $2
		GROUP BY s.id ORDER BY s.opened_at, s.id`, orgID, dayID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[contracts.CashSessionClosed])
}

func CloseDay(ctx context.Context, tx pgx.Tx, orgID, id, closedBy uuid.UUID) (model.BusinessDay, error) {
	rows, _ := tx.Query(ctx, `
		UPDATE business_days SET status = 'closed', closed_by = $3, closed_at = now()
		WHERE organization_id = $1 AND id = $2 RETURNING `+dayColumns, orgID, id, closedBy)
	return oneDay(rows)
}

func oneDay(rows pgx.Rows) (model.BusinessDay, error) {
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.BusinessDay])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.BusinessDay{}, contracts.ErrNotFound
	}
	return d, err
}
