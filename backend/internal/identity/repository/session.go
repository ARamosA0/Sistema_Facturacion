package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

func InsertSession(ctx context.Context, q querier, userID uuid.UUID, digest []byte, expiresAt time.Time) (uuid.UUID, error) {
	var id uuid.UUID
	err := q.QueryRow(ctx, `INSERT INTO sessions (user_id, token_digest, expires_at) VALUES ($1, $2, $3) RETURNING id`,
		userID, digest, expiresAt).Scan(&id)
	return id, err
}

func FindActiveSession(ctx context.Context, q querier, digest []byte) (model.Principal, error) {
	var p model.Principal
	err := q.QueryRow(ctx, `
		SELECT s.id, u.id, u.role, u.organization_id, u.point_of_sale_id
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_digest = $1 AND s.revoked_at IS NULL AND s.expires_at > now()`, digest).
		Scan(&p.SessionID, &p.UserID, &p.Role, &p.OrganizationID, &p.PointOfSaleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Principal{}, model.ErrUnauthenticated
	}
	return p, err
}

func RevokeSession(ctx context.Context, q querier, id uuid.UUID) error {
	_, err := q.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}
