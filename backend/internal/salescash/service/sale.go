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

const maxIdempotencyKeyLen = 128

// RecordCashSale confirms a cash sale in one transaction: cash session check,
// seat reservation, sale, cash movement, sale_confirmed event and audit. A
// retry with the same idempotency key returns the original sale with
// created=false; the same key for a different request is a conflict.
func (s *Service) RecordCashSale(ctx context.Context, p contracts.Principal, orgID uuid.UUID, key string, in model.CreateSaleInput) (model.Sale, bool, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return model.Sale{}, false, err
	}
	switch {
	case key == "" || len(key) > maxIdempotencyKeyLen:
		return model.Sale{}, false, contracts.ValidationError{Field: "idempotency_key"}
	case in.CashSessionID == uuid.Nil:
		return model.Sale{}, false, contracts.ValidationError{Field: "cash_session_id"}
	case in.DepartureID == uuid.Nil:
		return model.Sale{}, false, contracts.ValidationError{Field: "departure_id"}
	case in.PassengerCount <= 0:
		return model.Sale{}, false, contracts.ValidationError{Field: "passenger_count"}
	}

	var sale model.Sale
	created := false
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if err := repository.LockIdempotencyKey(ctx, tx, orgID, key); err != nil {
			return err
		}
		existing, found, err := repository.FindSaleByKey(ctx, tx, orgID, key)
		if err != nil {
			return err
		}
		if found {
			if existing.SellerID != p.UserID || existing.CashSessionID != in.CashSessionID ||
				existing.DepartureID != in.DepartureID || existing.PassengerCount != in.PassengerCount {
				return contracts.ErrConflict
			}
			sale = existing
			return nil
		}

		session, err := repository.LockSession(ctx, tx, orgID, in.CashSessionID)
		switch {
		case errors.Is(err, contracts.ErrNotFound):
			return contracts.ValidationError{Field: "cash_session_id"}
		case err != nil:
			return err
		case session.PointOfSaleID != posID || session.OpenedBy != p.UserID:
			return contracts.ErrForbidden
		case session.Status != model.SessionOpen:
			return model.ErrCashSessionClosed
		case session.BusinessDayID == nil: // opened before business days: the sale would count in no day
			return model.ErrBusinessDayNotOpen
		}

		saleID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		r, err := s.capacity.Reserve(ctx, tx, orgID, in.DepartureID, saleID, in.PassengerCount)
		if errors.Is(err, contracts.ErrNotFound) {
			return contracts.ValidationError{Field: "departure_id"}
		}
		if err != nil {
			return err
		}
		sale, err = repository.InsertSale(ctx, tx, model.Sale{
			ID: saleID, OrganizationID: orgID, CashSessionID: session.ID, PointOfSaleID: posID, SellerID: p.UserID,
			DepartureID: in.DepartureID, PassengerCount: in.PassengerCount, UnitFareAmount: r.UnitFareAmount,
			TotalAmount: r.UnitFareAmount * int64(in.PassengerCount), Currency: r.Currency, PaymentMethod: model.PaymentMethodCash,
		}, key)
		if err != nil {
			return err
		}
		if err := repository.InsertSaleMovement(ctx, tx, sale); err != nil {
			return err
		}
		e, err := contracts.NewEvent(contracts.EventSaleConfirmed, orgID, sale.ID, audit.RequestMetaFrom(ctx).RequestID, contracts.SaleConfirmed{
			SaleID: sale.ID, CashSessionID: sale.CashSessionID, BusinessDayID: *session.BusinessDayID,
			PointOfSaleID: sale.PointOfSaleID, SellerID: sale.SellerID,
			DepartureID: sale.DepartureID, RouteID: r.RouteID, RouteOrigin: r.RouteOrigin, RouteDestination: r.RouteDestination,
			DepartureAt: r.DepartureAt, PassengerCount: sale.PassengerCount, TotalAmount: sale.TotalAmount,
			Currency: sale.Currency, PaymentMethod: sale.PaymentMethod,
		})
		if err != nil {
			return err
		}
		if err := outbox.Enqueue(ctx, tx, e); err != nil {
			return err
		}
		created = true
		return a.Record(ctx, event(ctx, p, orgID, "sale.confirmed", "sale", sale.ID, sale))
	})
	if err != nil {
		return model.Sale{}, false, err
	}
	return sale, created, nil
}
