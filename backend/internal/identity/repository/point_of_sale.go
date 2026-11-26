package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

func InsertPointOfSale(ctx context.Context, q querier, orgID uuid.UUID, name string) (model.PointOfSale, error) {
	pos := model.PointOfSale{OrganizationID: orgID, Name: name}
	err := q.QueryRow(ctx, `INSERT INTO points_of_sale (organization_id, name) VALUES ($1, $2) RETURNING id`,
		orgID, name).Scan(&pos.ID)
	if pgCode(err) == pgUniqueViolation {
		return model.PointOfSale{}, model.ErrConflict
	}
	return pos, err
}

func FindPointOfSale(ctx context.Context, q querier, orgID, id uuid.UUID) (model.PointOfSale, error) {
	var pos model.PointOfSale
	err := q.QueryRow(ctx, `SELECT id, organization_id, name FROM points_of_sale WHERE organization_id = $1 AND id = $2`,
		orgID, id).Scan(&pos.ID, &pos.OrganizationID, &pos.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.PointOfSale{}, model.ErrNotFound
	}
	return pos, err
}

func ListPointsOfSale(ctx context.Context, q querier, orgID uuid.UUID) ([]model.PointOfSale, error) {
	rows, err := q.Query(ctx, `SELECT id, organization_id, name FROM points_of_sale WHERE organization_id = $1 ORDER BY name, id`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.PointOfSale])
}

// LockAndCountPointsOfSale locks the organization's row and counts its points of sale.
func LockAndCountPointsOfSale(ctx context.Context, q querier, orgID uuid.UUID) (int, error) {
	if _, err := q.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, orgID); err != nil {
		return 0, err
	}
	var n int
	err := q.QueryRow(ctx, `SELECT count(*) FROM points_of_sale WHERE organization_id = $1`, orgID).Scan(&n)
	return n, err
}
