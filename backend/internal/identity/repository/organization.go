package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

const organizationColumns = `id, legal_name, tax_id`

func scanOrganization(row pgx.Row) (model.Organization, error) {
	var o model.Organization
	err := row.Scan(&o.ID, &o.LegalName, &o.TaxID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Organization{}, model.ErrNotFound
	}
	return o, err
}

func InsertOrganization(ctx context.Context, q querier, legalName string, taxID *string) (model.Organization, error) {
	o, err := scanOrganization(q.QueryRow(ctx,
		`INSERT INTO organizations (legal_name, tax_id) VALUES ($1, $2) RETURNING `+organizationColumns, legalName, taxID))
	if pgCode(err) == pgUniqueViolation {
		return model.Organization{}, model.ErrConflict
	}
	return o, err
}

func FindOrganization(ctx context.Context, q querier, id uuid.UUID) (model.Organization, error) {
	return scanOrganization(q.QueryRow(ctx, `SELECT `+organizationColumns+` FROM organizations WHERE id = $1`, id))
}

func ListOrganizations(ctx context.Context, q querier) ([]model.Organization, error) {
	rows, err := q.Query(ctx, `SELECT `+organizationColumns+` FROM organizations ORDER BY legal_name, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.Organization, error) { return scanOrganization(r) })
}
