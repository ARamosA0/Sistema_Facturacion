package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

const organizationColumns = `id, legal_name, tax_id, trade_name, fiscal_address, department, province, district, ubigeo,
	phone, contact_email`

func scanOrganization(row pgx.Row) (model.Organization, error) {
	var o model.Organization
	err := row.Scan(&o.ID, &o.LegalName, &o.TaxID, &o.TradeName, &o.FiscalAddress, &o.Department, &o.Province, &o.District,
		&o.Ubigeo, &o.Phone, &o.ContactEmail)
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

func FindOrganizationForUpdate(ctx context.Context, q querier, id uuid.UUID) (model.Organization, error) {
	return scanOrganization(q.QueryRow(ctx, `SELECT `+organizationColumns+` FROM organizations WHERE id = $1 FOR UPDATE`, id))
}

// UpdateOrganization reports a RUC used by another organization as a conflict.
func UpdateOrganization(ctx context.Context, q querier, o model.Organization) (model.Organization, error) {
	o, err := scanOrganization(q.QueryRow(ctx, `
		UPDATE organizations SET legal_name = $2, tax_id = $3, trade_name = $4, fiscal_address = $5, department = $6,
			province = $7, district = $8, ubigeo = $9, phone = $10, contact_email = $11, updated_at = now()
		WHERE id = $1 RETURNING `+organizationColumns,
		o.ID, o.LegalName, o.TaxID, o.TradeName, o.FiscalAddress, o.Department, o.Province, o.District, o.Ubigeo,
		o.Phone, o.ContactEmail))
	if pgCode(err) == pgUniqueViolation {
		return model.Organization{}, model.ErrConflict
	}
	return o, err
}

func ListOrganizations(ctx context.Context, q querier) ([]model.Organization, error) {
	rows, err := q.Query(ctx, `SELECT `+organizationColumns+` FROM organizations ORDER BY legal_name, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.Organization, error) { return scanOrganization(r) })
}
