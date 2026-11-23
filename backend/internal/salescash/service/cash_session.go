package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/repository"
)

// OpenSession opens the register of the worker's point of sale with the cash
// counted at opening. A point with an open session is a conflict.
func (s *Service) OpenSession(ctx context.Context, p contracts.Principal, orgID uuid.UUID, in model.OpenSessionInput) (model.CashSession, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return model.CashSession{}, err
	}
	if in.OpeningAmount < 0 {
		return model.CashSession{}, contracts.ValidationError{Field: "opening_amount"}
	}
	var cs model.CashSession
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if cs, err = repository.InsertSession(ctx, tx, orgID, posID, p.UserID, in.OpeningAmount); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "cash_session.opened", "cash_session", cs.ID, cs))
	})
	return cs, err
}

// CurrentSession returns the open session of the worker's point of sale.
func (s *Service) CurrentSession(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (model.CashSession, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return model.CashSession{}, err
	}
	return repository.FindOpenSession(ctx, s.pool, orgID, posID)
}
