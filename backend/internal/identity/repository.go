package identity

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// querier is satisfied by *pgxpool.Pool and pgx.Tx. Every tenant-owned query
// filters by organization_id in addition to the policy checks in Service.
type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func insertUser(ctx context.Context, q querier, u User, passwordHash string) (User, error) {
	err := q.QueryRow(ctx, `
		INSERT INTO users (organization_id, email, password_hash, role, point_of_sale_id)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		u.OrganizationID, u.Email, passwordHash, u.Role, u.PointOfSaleID).Scan(&u.ID)
	switch pgCode(err) {
	case "":
	case pgUniqueViolation:
		return User{}, ErrConflict
	case pgForeignKeyViolation:
		return User{}, ValidationError{Field: "point_of_sale_id"}
	default:
		return User{}, err
	}
	return u, err
}

type credentials struct {
	principal    Principal
	passwordHash string
}

func findCredentials(ctx context.Context, q querier, email string) (credentials, error) {
	var c credentials
	err := q.QueryRow(ctx, `
		SELECT id, role, organization_id, point_of_sale_id, password_hash
		FROM users WHERE lower(email) = lower($1)`, email).
		Scan(&c.principal.UserID, &c.principal.Role, &c.principal.OrganizationID, &c.principal.PointOfSaleID, &c.passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return credentials{}, ErrNotFound
	}
	return c, err
}

func insertSession(ctx context.Context, q querier, userID uuid.UUID, digest []byte, expiresAt time.Time) (uuid.UUID, error) {
	var id uuid.UUID
	err := q.QueryRow(ctx, `INSERT INTO sessions (user_id, token_digest, expires_at) VALUES ($1, $2, $3) RETURNING id`,
		userID, digest, expiresAt).Scan(&id)
	return id, err
}

func findActiveSession(ctx context.Context, q querier, digest []byte) (Principal, error) {
	var p Principal
	err := q.QueryRow(ctx, `
		SELECT s.id, u.id, u.role, u.organization_id, u.point_of_sale_id
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_digest = $1 AND s.revoked_at IS NULL AND s.expires_at > now()`, digest).
		Scan(&p.SessionID, &p.UserID, &p.Role, &p.OrganizationID, &p.PointOfSaleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthenticated
	}
	return p, err
}

func revokeSession(ctx context.Context, q querier, id uuid.UUID) error {
	_, err := q.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}

const organizationColumns = `id, legal_name, tax_id`

func scanOrganization(row pgx.Row) (Organization, error) {
	var o Organization
	err := row.Scan(&o.ID, &o.LegalName, &o.TaxID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Organization{}, ErrNotFound
	}
	return o, err
}

func insertOrganization(ctx context.Context, q querier, legalName string, taxID *string) (Organization, error) {
	o, err := scanOrganization(q.QueryRow(ctx,
		`INSERT INTO organizations (legal_name, tax_id) VALUES ($1, $2) RETURNING `+organizationColumns, legalName, taxID))
	if pgCode(err) == pgUniqueViolation {
		return Organization{}, ErrConflict
	}
	return o, err
}

func findOrganization(ctx context.Context, q querier, id uuid.UUID) (Organization, error) {
	return scanOrganization(q.QueryRow(ctx, `SELECT `+organizationColumns+` FROM organizations WHERE id = $1`, id))
}

func listOrganizations(ctx context.Context, q querier) ([]Organization, error) {
	rows, err := q.Query(ctx, `SELECT `+organizationColumns+` FROM organizations ORDER BY legal_name, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Organization, error) { return scanOrganization(r) })
}

func insertPointOfSale(ctx context.Context, q querier, orgID uuid.UUID, name string) (PointOfSale, error) {
	pos := PointOfSale{OrganizationID: orgID, Name: name}
	err := q.QueryRow(ctx, `INSERT INTO points_of_sale (organization_id, name) VALUES ($1, $2) RETURNING id`,
		orgID, name).Scan(&pos.ID)
	if pgCode(err) == pgUniqueViolation {
		return PointOfSale{}, ErrConflict
	}
	return pos, err
}

func findPointOfSale(ctx context.Context, q querier, orgID, id uuid.UUID) (PointOfSale, error) {
	var pos PointOfSale
	err := q.QueryRow(ctx, `SELECT id, organization_id, name FROM points_of_sale WHERE organization_id = $1 AND id = $2`,
		orgID, id).Scan(&pos.ID, &pos.OrganizationID, &pos.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return PointOfSale{}, ErrNotFound
	}
	return pos, err
}

func listPointsOfSale(ctx context.Context, q querier, orgID uuid.UUID) ([]PointOfSale, error) {
	rows, err := q.Query(ctx, `SELECT id, organization_id, name FROM points_of_sale WHERE organization_id = $1 ORDER BY name, id`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[PointOfSale])
}
