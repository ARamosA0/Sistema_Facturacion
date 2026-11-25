package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

// UpsertFiscalSetting sets the organization's issuance (pos nil) or a point's
// override; a point of another organization is ValidationError{point_of_sale_id}.
func UpsertFiscalSetting(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, pos *uuid.UUID, enabled bool) (model.FiscalSetting, error) {
	var s model.FiscalSetting
	err := tx.QueryRow(ctx, `
		INSERT INTO fiscal_settings (organization_id, point_of_sale_id, issue_enabled) VALUES ($1, $2, $3)
		ON CONFLICT (organization_id, point_of_sale_id) DO UPDATE SET issue_enabled = excluded.issue_enabled, updated_at = now()
		RETURNING point_of_sale_id, issue_enabled, updated_at`, orgID, pos, enabled).Scan(&s.PointOfSaleID, &s.IssueEnabled, &s.UpdatedAt)
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
		return s, contracts.ValidationError{Field: "point_of_sale_id"}
	}
	return s, err
}

// IssueEnabled is the point's override, else the organization's setting, else off.
func IssueEnabled(ctx context.Context, q querier, orgID, posID uuid.UUID) (bool, error) {
	var enabled bool
	err := q.QueryRow(ctx, `
		SELECT coalesce((SELECT issue_enabled FROM fiscal_settings
			WHERE organization_id = $1 AND (point_of_sale_id = $2 OR point_of_sale_id IS NULL)
			ORDER BY point_of_sale_id NULLS LAST LIMIT 1), false)`, orgID, posID).Scan(&enabled)
	return enabled, err
}

func ListFiscalSettings(ctx context.Context, q querier, orgID uuid.UUID) ([]model.FiscalSetting, error) {
	rows, err := q.Query(ctx, `SELECT point_of_sale_id, issue_enabled, updated_at FROM fiscal_settings
		WHERE organization_id = $1 ORDER BY point_of_sale_id NULLS FIRST`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.FiscalSetting])
}
