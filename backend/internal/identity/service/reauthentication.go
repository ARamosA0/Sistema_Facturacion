package service

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

// MaxFailedReauthentications wrong confirmations in a session revoke it.
const MaxFailedReauthentications = 5

// Reauthenticate confirms the password of the session's user. It commits on
// its own, so a failure is counted even when the caller's action is not done.
func (s *Service) Reauthenticate(ctx context.Context, p model.Principal, password string) error {
	hash, err := repository.FindPasswordHash(ctx, s.pool, p.UserID)
	if err != nil {
		return err
	}
	ok := verifyPassword(hash, password)
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if ok {
			if err := repository.MarkReauthenticated(ctx, tx, p.SessionID); err != nil {
				return err
			}
			return a.Record(ctx, event(ctx, p, p.OrganizationID, "session.reauthenticated", "session", p.SessionID, nil))
		}
		if err := repository.CountFailedReauthentication(ctx, tx, p.SessionID, MaxFailedReauthentications); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, p.OrganizationID, "session.reauthentication_failed", "session", p.SessionID, nil))
	})
	if err == nil && !ok {
		return contracts.ErrInvalidPassword
	}
	return err
}
