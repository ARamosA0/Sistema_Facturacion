package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

const SessionTTL = 12 * time.Hour

// SignIn verifies credentials and opens a session. Unknown emails and wrong
// passwords are indistinguishable to the caller.
func (s *Service) SignIn(ctx context.Context, email, password string) (model.Session, error) {
	email = normalizeEmail(email)
	c, err := repository.FindCredentials(ctx, s.pool, email)
	if err == model.ErrNotFound {
		verifyPassword(dummyHash, password)
		return model.Session{}, model.ErrInvalidCredentials
	}
	if err != nil {
		return model.Session{}, err
	}
	if !verifyPassword(c.PasswordHash, password) {
		return model.Session{}, model.ErrInvalidCredentials
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return model.Session{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expiresAt := time.Now().Add(SessionTTL)
	p := c.Principal
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if p.SessionID, err = repository.InsertSession(ctx, tx, p.UserID, digest(token), expiresAt); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, p.OrganizationID, "session.signed_in", "session", p.SessionID, nil))
	})
	if err != nil {
		return model.Session{}, err
	}
	return model.Session{Token: token, ExpiresAt: expiresAt, Principal: p}, nil
}

// Authenticate resolves an opaque session token into its principal.
func (s *Service) Authenticate(ctx context.Context, token string) (model.Principal, error) {
	if token == "" || len(token) > 128 {
		return model.Principal{}, model.ErrUnauthenticated
	}
	return repository.FindActiveSession(ctx, s.pool, digest(token))
}

func (s *Service) SignOut(ctx context.Context, p model.Principal) error {
	return s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if err := repository.RevokeSession(ctx, tx, p.SessionID); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, p.OrganizationID, "session.signed_out", "session", p.SessionID, nil))
	})
}

func digest(token string) []byte {
	d := sha256.Sum256([]byte(token))
	return d[:]
}
