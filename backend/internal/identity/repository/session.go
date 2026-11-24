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
	var reauthenticatedAt *time.Time
	err := q.QueryRow(ctx, `
		SELECT s.id, u.id, u.role, u.organization_id, u.point_of_sale_id, s.reauthenticated_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_digest = $1 AND s.revoked_at IS NULL AND s.expires_at > now() AND u.status = 'active'`, digest).
		Scan(&p.SessionID, &p.UserID, &p.Role, &p.OrganizationID, &p.PointOfSaleID, &reauthenticatedAt)
	if reauthenticatedAt != nil {
		p.ReauthenticatedAt = *reauthenticatedAt
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Principal{}, model.ErrUnauthenticated
	}
	return p, err
}

func RevokeSession(ctx context.Context, q querier, id uuid.UUID) error {
	_, err := q.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}

// RevokeUserSessions ends every open session of the user.
func RevokeUserSessions(ctx context.Context, q querier, userID uuid.UUID) error {
	_, err := q.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

// MarkReauthenticated stamps a confirmed password and forgets earlier failures.
func MarkReauthenticated(ctx context.Context, q querier, id uuid.UUID) error {
	_, err := q.Exec(ctx, `UPDATE sessions SET reauthenticated_at = now(), failed_reauthentications = 0
		WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}

// CountFailedReauthentication adds a failure and revokes the session when it reaches limit.
func CountFailedReauthentication(ctx context.Context, q querier, id uuid.UUID, limit int) error {
	_, err := q.Exec(ctx, `UPDATE sessions SET failed_reauthentications = failed_reauthentications + 1,
		revoked_at = CASE WHEN failed_reauthentications + 1 >= $2 THEN now() ELSE revoked_at END
		WHERE id = $1 AND revoked_at IS NULL`, id, limit)
	return err
}
