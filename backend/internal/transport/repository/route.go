package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
)

const routeColumns = `id, organization_id, origin, destination`

func InsertRoute(ctx context.Context, q querier, orgID uuid.UUID, origin, destination string) (model.Route, error) {
	rows, _ := q.Query(ctx, `INSERT INTO routes (organization_id, origin, destination) VALUES ($1, $2, $3) RETURNING `+routeColumns,
		orgID, origin, destination)
	r, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Route])
	if pgCode(err) == pgUniqueViolation {
		return model.Route{}, contracts.ErrConflict
	}
	return r, err
}

func ListRoutes(ctx context.Context, q querier, orgID uuid.UUID) ([]model.Route, error) {
	rows, _ := q.Query(ctx, `SELECT `+routeColumns+` FROM routes WHERE organization_id = $1 ORDER BY origin, destination, id`, orgID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Route])
}
