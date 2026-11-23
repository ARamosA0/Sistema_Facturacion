package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

const sessionColumns = `id, organization_id, point_of_sale_id, opened_by, opening_amount, currency, status, opened_at, closed_at`

// InsertSession reports a point of sale that already has an open session as a conflict.
func InsertSession(ctx context.Context, q querier, orgID, posID, openedBy uuid.UUID, openingAmount int64) (model.CashSession, error) {
	rows, _ := q.Query(ctx, `
		INSERT INTO cash_sessions (organization_id, point_of_sale_id, opened_by, opening_amount)
		VALUES ($1, $2, $3, $4) RETURNING `+sessionColumns, orgID, posID, openedBy, openingAmount)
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

func oneSession(rows pgx.Rows) (model.CashSession, error) {
	s, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.CashSession])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.CashSession{}, contracts.ErrNotFound
	}
	return s, err
}
