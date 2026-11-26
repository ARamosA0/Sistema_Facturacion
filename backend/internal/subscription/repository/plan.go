package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
)

const planColumns = `id, name, price_amount, currency, max_points_of_sale, active, created_at`

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return contracts.ErrNotFound
	}
	return err
}

// InsertPlan returns contracts.ErrConflict when the name is taken.
func InsertPlan(ctx context.Context, q querier, id uuid.UUID, in model.PlanInput) (model.Plan, error) {
	rows, _ := q.Query(ctx, `INSERT INTO subscription_plans (id, name, price_amount, max_points_of_sale)
		VALUES ($1, $2, $3, $4) RETURNING `+planColumns, id, in.Name, in.PriceAmount, in.MaxPointsOfSale)
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Plan])
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return p, contracts.ErrConflict
	}
	return p, err
}

func SetPlanActive(ctx context.Context, q querier, id uuid.UUID, active bool) (model.Plan, error) {
	rows, _ := q.Query(ctx, `UPDATE subscription_plans SET active = $2 WHERE id = $1 RETURNING `+planColumns, id, active)
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Plan])
	return p, notFound(err)
}

func GetPlan(ctx context.Context, q querier, id uuid.UUID) (model.Plan, error) {
	rows, _ := q.Query(ctx, `SELECT `+planColumns+` FROM subscription_plans WHERE id = $1`, id)
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Plan])
	return p, notFound(err)
}

// ListPlans lists the plans by price; activeOnly leaves out the retired ones.
func ListPlans(ctx context.Context, q querier, activeOnly bool) ([]model.Plan, error) {
	rows, _ := q.Query(ctx, `SELECT `+planColumns+` FROM subscription_plans WHERE active OR NOT $1 ORDER BY price_amount, name`, activeOnly)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Plan])
}
