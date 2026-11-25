// Package repository holds the passenger-payment SQL. Only the service package
// calls it: authorization happens there.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
)

// querier is satisfied by *pgxpool.Pool and pgx.Tx. Every query filters by organization_id.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func PointOfSaleExists(ctx context.Context, q querier, orgID, posID uuid.UUID) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM points_of_sale WHERE organization_id = $1 AND id = $2)`, orgID, posID).Scan(&ok)
	return ok, err
}

// UpsertProvider records the account under secretName, which must already be
// stored: contracts.ValidationError{credentials} otherwise, and
// contracts.ErrConflict if another provider is already enabled for that scope.
func UpsertProvider(ctx context.Context, q querier, orgID uuid.UUID, provider string, in model.ConfigureInput, secretName string) (model.Config, error) {
	var c model.Config
	err := q.QueryRow(ctx, `
		INSERT INTO passenger_payment_providers (organization_id, point_of_sale_id, provider, enabled, secret_name)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (organization_id, point_of_sale_id, provider)
		DO UPDATE SET enabled = excluded.enabled, updated_at = now()
		RETURNING provider, point_of_sale_id, enabled, updated_at`,
		orgID, in.PointOfSaleID, provider, in.Enabled, secretName).Scan(&c.Provider, &c.PointOfSaleID, &c.Enabled, &c.UpdatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503": // the point is checked first, so the missing row is the secret
			return c, contracts.ValidationError{Field: "credentials"}
		case "23505":
			return c, contracts.ErrConflict
		}
	}
	return c, err
}

// EnabledProvider is the point's own enabled account, else the organization's.
func EnabledProvider(ctx context.Context, q querier, orgID, posID uuid.UUID) (provider, secretName string, err error) {
	err = q.QueryRow(ctx, `
		SELECT provider, secret_name FROM passenger_payment_providers
		WHERE organization_id = $1 AND enabled AND (point_of_sale_id = $2 OR point_of_sale_id IS NULL)
		ORDER BY point_of_sale_id NULLS LAST
		LIMIT 1`, orgID, posID).Scan(&provider, &secretName)
	return provider, secretName, err
}

// ListProviders is every configured account of the organization.
func ListProviders(ctx context.Context, q querier, orgID uuid.UUID) ([]model.Config, error) {
	rows, err := q.Query(ctx, `SELECT provider, point_of_sale_id, enabled, updated_at FROM passenger_payment_providers
		WHERE organization_id = $1 ORDER BY point_of_sale_id NULLS FIRST, provider`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Config])
}
