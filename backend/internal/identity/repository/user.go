package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

const userColumns = `id, organization_id, email, role, point_of_sale_id, first_name, last_name, dni, phone, status,
	created_at, deactivated_at`

func scanUser(row pgx.Row) (model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.OrganizationID, &u.Email, &u.Role, &u.PointOfSaleID, &u.FirstName, &u.LastName, &u.DNI,
		&u.Phone, &u.Status, &u.CreatedAt, &u.DeactivatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrNotFound
	}
	return u, userError(err)
}

// userError maps constraint violations: a repeated DNI, any other repeated
// key (the email) and a point of sale of another organization.
func userError(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case !errors.As(err, &pgErr):
		return err
	case pgErr.ConstraintName == "users_dni_per_organization":
		return model.ErrDNITaken
	case pgErr.Code == pgUniqueViolation:
		return model.ErrConflict
	case pgErr.Code == pgForeignKeyViolation:
		return model.ValidationError{Field: "point_of_sale_id"}
	}
	return err
}

func InsertUser(ctx context.Context, q querier, u model.User, passwordHash string) (model.User, error) {
	return scanUser(q.QueryRow(ctx, `
		INSERT INTO users (organization_id, email, password_hash, role, point_of_sale_id, first_name, last_name, dni, phone)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING `+userColumns,
		u.OrganizationID, u.Email, passwordHash, u.Role, u.PointOfSaleID, u.FirstName, u.LastName, u.DNI, u.Phone))
}

type Credentials struct {
	Principal    model.Principal
	PasswordHash string
}

// FindCredentials finds active users only: an inactive one signs in like an unknown email.
func FindCredentials(ctx context.Context, q querier, email string) (Credentials, error) {
	var c Credentials
	err := q.QueryRow(ctx, `
		SELECT id, role, organization_id, point_of_sale_id, password_hash
		FROM users WHERE lower(email) = lower($1) AND status = 'active'`, email).
		Scan(&c.Principal.UserID, &c.Principal.Role, &c.Principal.OrganizationID, &c.Principal.PointOfSaleID, &c.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Credentials{}, model.ErrNotFound
	}
	return c, err
}

func FindPasswordHash(ctx context.Context, q querier, userID uuid.UUID) (string, error) {
	var hash string
	err := q.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", model.ErrNotFound
	}
	return hash, err
}

// FindUserForUpdate locks the user until the transaction ends.
func FindUserForUpdate(ctx context.Context, q querier, orgID, id uuid.UUID) (model.User, error) {
	return scanUser(q.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE organization_id = $1 AND id = $2 FOR UPDATE`, orgID, id))
}

func FindUser(ctx context.Context, q querier, orgID, id uuid.UUID) (model.User, error) {
	return scanUser(q.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE organization_id = $1 AND id = $2`, orgID, id))
}

// ListUsers returns the organization's users, or one point's when pointID is set.
func ListUsers(ctx context.Context, q querier, orgID, pointID uuid.UUID) ([]model.User, error) {
	rows, err := q.Query(ctx, `SELECT `+userColumns+` FROM users
		WHERE organization_id = $1 AND ($2::uuid IS NULL OR point_of_sale_id = $2)
		ORDER BY role, last_name NULLS LAST, first_name NULLS LAST, email`,
		orgID, uuid.NullUUID{UUID: pointID, Valid: pointID != uuid.Nil})
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.User, error) { return scanUser(r) })
}

func UpdateUser(ctx context.Context, q querier, u model.User) (model.User, error) {
	return scanUser(q.QueryRow(ctx, `
		UPDATE users SET first_name = $3, last_name = $4, dni = $5, phone = $6, point_of_sale_id = $7, updated_at = now()
		WHERE organization_id = $1 AND id = $2 RETURNING `+userColumns,
		u.OrganizationID, u.ID, u.FirstName, u.LastName, u.DNI, u.Phone, u.PointOfSaleID))
}

// SetUserStatus keeps the first deactivation date while the user stays inactive.
func SetUserStatus(ctx context.Context, q querier, orgID, id uuid.UUID, status string) (model.User, error) {
	return scanUser(q.QueryRow(ctx, `
		UPDATE users SET status = $3::text, updated_at = now(),
			deactivated_at = CASE WHEN $3::text = 'inactive' THEN coalesce(deactivated_at, now()) END
		WHERE organization_id = $1 AND id = $2 RETURNING `+userColumns, orgID, id, status))
}
