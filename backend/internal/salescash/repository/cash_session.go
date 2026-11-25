package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

const sessionColumns = `id, organization_id, point_of_sale_id, opened_by, opening_amount, currency, status, opened_at, closed_at,
	expected_amount, declared_amount, difference_amount, business_day_id, closed_by, digital_sales_amount`

// InsertSession reports a point of sale that already has an open session as a conflict.
func InsertSession(ctx context.Context, q querier, orgID, posID, dayID, openedBy uuid.UUID, openingAmount int64) (model.CashSession, error) {
	rows, _ := q.Query(ctx, `
		INSERT INTO cash_sessions (organization_id, point_of_sale_id, business_day_id, opened_by, opening_amount)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+sessionColumns, orgID, posID, dayID, openedBy, openingAmount)
	s, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.CashSession])
	if pgCode(err) == pgUniqueViolation {
		return model.CashSession{}, contracts.ErrConflict
	}
	return s, err
}

func FindOpenSession(ctx context.Context, q querier, orgID, posID uuid.UUID) (model.CashSession, error) {
	rows, _ := q.Query(ctx, `SELECT `+sessionColumns+` FROM cash_sessions
		WHERE organization_id = $1 AND point_of_sale_id = $2 AND status = 'open'`, orgID, posID)
	return oneSession(rows)
}

// LockSession share-locks the session until commit, so closing it waits for
// in-flight sales and a sale never lands in a session closed meanwhile.
func LockSession(ctx context.Context, tx pgx.Tx, orgID, id uuid.UUID) (model.CashSession, error) {
	rows, _ := tx.Query(ctx, `SELECT `+sessionColumns+` FROM cash_sessions
		WHERE organization_id = $1 AND id = $2 FOR SHARE`, orgID, id)
	return oneSession(rows)
}

// LockSessionForClose takes the exclusive lock: it waits for in-flight sales
// (which hold share locks) and makes later sales wait and see it closed.
func LockSessionForClose(ctx context.Context, tx pgx.Tx, orgID, id uuid.UUID) (model.CashSession, error) {
	rows, _ := tx.Query(ctx, `SELECT `+sessionColumns+` FROM cash_sessions
		WHERE organization_id = $1 AND id = $2 FOR UPDATE`, orgID, id)
	return oneSession(rows)
}

// SessionTotals are the persisted cash movements and sales of a session.
type SessionTotals struct {
	CashSalesAmount int64
	SalesCount      int
	PassengerCount  int
	// DigitalSalesAmount is the confirmed Yape/Plin sales: no cash comes with them.
	DigitalSalesAmount int64
}

func Totals(ctx context.Context, tx pgx.Tx, orgID, id uuid.UUID) (SessionTotals, error) {
	var t SessionTotals
	err := tx.QueryRow(ctx, `
		SELECT (SELECT coalesce(sum(amount), 0) FROM cash_movements WHERE organization_id = $1 AND cash_session_id = $2),
		       count(*), coalesce(sum(passenger_count), 0),
		       coalesce(sum(total_amount) FILTER (WHERE payment_method <> 'cash'), 0)
		FROM sales WHERE organization_id = $1 AND cash_session_id = $2 AND status = 'confirmed'`, orgID, id).
		Scan(&t.CashSalesAmount, &t.SalesCount, &t.PassengerCount, &t.DigitalSalesAmount)
	return t, err
}

func CloseSession(ctx context.Context, tx pgx.Tx, orgID, id, closedBy uuid.UUID, expected, declared, digital int64) (model.CashSession, error) {
	rows, _ := tx.Query(ctx, `
		UPDATE cash_sessions SET status = 'closed', closed_at = now(), closed_by = $5,
			expected_amount = $3::bigint, declared_amount = $4::bigint, difference_amount = $4::bigint - $3::bigint,
			digital_sales_amount = $6
		WHERE organization_id = $1 AND id = $2 RETURNING `+sessionColumns, orgID, id, expected, declared, closedBy, digital)
	return oneSession(rows)
}

func oneSession(rows pgx.Rows) (model.CashSession, error) {
	s, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.CashSession])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.CashSession{}, contracts.ErrNotFound
	}
	return s, err
}

func HasOpenSessionOpenedBy(ctx context.Context, q querier, orgID, userID uuid.UUID) (bool, error) {
	rows, _ := q.Query(ctx, `SELECT EXISTS (SELECT 1 FROM cash_sessions
		WHERE organization_id = $1 AND opened_by = $2 AND status = 'open')`, orgID, userID)
	return pgx.CollectExactlyOneRow(rows, pgx.RowTo[bool])
}
