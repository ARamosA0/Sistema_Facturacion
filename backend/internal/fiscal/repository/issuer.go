// Package repository holds the fiscal SQL. Only the service package calls it:
// authorization happens there.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
)

// querier is satisfied by *pgxpool.Pool and pgx.Tx. Every query filters by organization_id.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// UpsertIssuer records the issuer under secretName, which must already be
// stored: contracts.ValidationError{credentials} otherwise.
func UpsertIssuer(ctx context.Context, q querier, orgID uuid.UUID, provider string, in model.ConfigureInput, secretName string) (model.Config, error) {
	var c model.Config
	err := q.QueryRow(ctx, `
		INSERT INTO fiscal_issuers (organization_id, provider, enabled, priority, secret_name)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (organization_id, provider)
		DO UPDATE SET enabled = excluded.enabled, priority = excluded.priority, updated_at = now()
		RETURNING provider, enabled, priority, updated_at`,
		orgID, provider, in.Enabled, in.Priority, secretName).Scan(&c.Provider, &c.Enabled, &c.Priority, &c.UpdatedAt)
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return c, contracts.ValidationError{Field: "credentials"}
	}
	return c, err
}

// EnabledIssuer is one enabled issuer and the name of its stored credentials.
type EnabledIssuer struct{ Provider, SecretName string }

// EnabledIssuers lists the enabled issuers in the order they are tried.
func EnabledIssuers(ctx context.Context, q querier, orgID uuid.UUID) ([]EnabledIssuer, error) {
	rows, err := q.Query(ctx, `
		SELECT provider, secret_name FROM fiscal_issuers
		WHERE organization_id = $1 AND enabled
		ORDER BY priority, provider`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[EnabledIssuer])
}

func ListIssuers(ctx context.Context, q querier, orgID uuid.UUID) ([]model.Config, error) {
	rows, err := q.Query(ctx, `SELECT provider, enabled, priority, updated_at FROM fiscal_issuers
		WHERE organization_id = $1 ORDER BY priority, provider`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Config])
}
