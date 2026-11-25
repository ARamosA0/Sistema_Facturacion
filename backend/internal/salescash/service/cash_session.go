package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/repository"
)

// OpenSession opens the register of the worker's point of sale with the cash
// counted at opening, inside the point's open business day. A point with an
// open session is a conflict.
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
		day, err := repository.LockOpenDay(ctx, tx, orgID, posID)
		if errors.Is(err, contracts.ErrNotFound) {
			return model.ErrBusinessDayNotOpen
		}
		if err != nil {
			return err
		}
		if cs, err = repository.InsertSession(ctx, tx, orgID, posID, day.ID, p.UserID, in.OpeningAmount); err != nil {
			return err
		}
		if err := enqueue(ctx, tx, contracts.EventCashSessionOpened, orgID, cs.ID, contracts.CashSessionOpened{
			CashSessionID: cs.ID, BusinessDayID: day.ID, PointOfSaleID: cs.PointOfSaleID, OpenedBy: cs.OpenedBy,
			OpenedAt: cs.OpenedAt, OpeningAmount: cs.OpeningAmount, Currency: cs.Currency,
		}); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "cash_session.opened", "cash_session", cs.ID, cs))
	})
	return cs, err
}

// CloseSession is the X close, by the worker who opened the register or, for
// an abandoned one, an owner; both confirm their password. Expected cash comes
// only from the opening amount and the session's persisted movements. Closing
// blocks later sales in the same transaction and publishes the snapshot for
// the closing document.
func (s *Service) CloseSession(ctx context.Context, p contracts.Principal, orgID, sessionID uuid.UUID, declared int64, password string) (model.CashSession, error) {
	if p.Role == contracts.RoleOwner {
		if err := p.AuthorizeOrganization(orgID); err != nil {
			return model.CashSession{}, err
		}
	} else if _, err := sellerPoint(p, orgID); err != nil {
		return model.CashSession{}, err
	}
	if declared < 0 {
		return model.CashSession{}, contracts.ValidationError{Field: "declared_amount"}
	}
	if err := confirmPassword(ctx, password); err != nil {
		return model.CashSession{}, err
	}
	var closed model.CashSession
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		open, err := repository.LockSessionForClose(ctx, tx, orgID, sessionID)
		switch {
		case err != nil:
			return err
		case p.Role == contracts.RoleWorker && open.OpenedBy != p.UserID:
			return contracts.ErrForbidden
		case open.Status != model.SessionOpen:
			return model.ErrCashSessionClosed
		}
		pending, err := repository.PendingPayments(ctx, tx, orgID, sessionID)
		if err != nil {
			return err
		}
		if pending > 0 { // money in flight: wait for the payment or for its window to close
			return model.ErrPaymentsPending
		}
		totals, err := repository.Totals(ctx, tx, orgID, sessionID)
		if err != nil {
			return err
		}
		expected := open.OpeningAmount + totals.CashSalesAmount
		if closed, err = repository.CloseSession(ctx, tx, orgID, sessionID, p.UserID, expected, declared, totals.DigitalSalesAmount); err != nil {
			return err
		}
		e, err := contracts.NewEvent(contracts.EventCashSessionClosed, orgID, sessionID, audit.RequestMetaFrom(ctx).RequestID, contracts.CashSessionClosed{
			CashSessionID: closed.ID, BusinessDayID: nullable(closed.BusinessDayID), PointOfSaleID: closed.PointOfSaleID, OpenedBy: closed.OpenedBy,
			OpenedAt: closed.OpenedAt, ClosedAt: *closed.ClosedAt, ClosedBy: p.UserID, OpeningAmount: closed.OpeningAmount,
			CashSalesAmount: totals.CashSalesAmount, DigitalSalesAmount: totals.DigitalSalesAmount, ExpectedAmount: expected, DeclaredAmount: declared,
			DifferenceAmount: *closed.DifferenceAmount, SalesCount: totals.SalesCount, PassengerCount: totals.PassengerCount,
			Currency: closed.Currency,
		})
		if err != nil {
			return err
		}
		if err := outbox.Enqueue(ctx, tx, e); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "cash_session.closed", "cash_session", closed.ID, closed))
	})
	return closed, err
}

// CurrentSession returns the open session of the worker's point of sale.
func (s *Service) CurrentSession(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (model.CashSession, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return model.CashSession{}, err
	}
	return repository.FindOpenSession(ctx, s.pool, orgID, posID)
}

// confirmPassword asks identity, through the request context, to confirm the
// password of the session's user.
func confirmPassword(ctx context.Context, password string) error {
	if password == "" {
		return contracts.ValidationError{Field: "password"}
	}
	return contracts.CheckPassword(ctx, password)
}

func nullable(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}
