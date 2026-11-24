package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

func InsertUser(ctx context.Context, q querier, u model.User, passwordHash string) (model.User, error) {
	err := q.QueryRow(ctx, `
		INSERT INTO users (organization_id, email, password_hash, role, point_of_sale_id)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		u.OrganizationID, u.Email, passwordHash, u.Role, u.PointOfSaleID).Scan(&u.ID)
	switch pgCode(err) {
	case "":
	case pgUniqueViolation:
		return model.User{}, model.ErrConflict
	case pgForeignKeyViolation:
		return model.User{}, model.ValidationError{Field: "point_of_sale_id"}
	default:
		return model.User{}, err
	}
	return u, err
}

type Credentials struct {
	Principal    model.Principal
	PasswordHash string
}

func FindCredentials(ctx context.Context, q querier, email string) (Credentials, error) {
	var c Credentials
	err := q.QueryRow(ctx, `
		SELECT id, role, organization_id, point_of_sale_id, password_hash
		FROM users WHERE lower(email) = lower($1)`, email).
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
