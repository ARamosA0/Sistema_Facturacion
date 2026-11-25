package service

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/repository"
)

const maxIdempotencyKeyLen = 128

// RecordCashSale records a sale at the worker's open register in one
// transaction: session check, seat reservation, sale and audit. A cash sale
// (the default) is confirmed at once with its cash movement and sale_confirmed
// event; a Yape/Plin sale holds its seats for model.DigitalPaymentWindow,
// pending ConfirmPaidSale or ExpirePendingSales. A retry with the same
// idempotency key returns the original sale with created=false; the same key
// for a different request is a conflict.
func (s *Service) RecordCashSale(ctx context.Context, p contracts.Principal, orgID uuid.UUID, key string, in model.CreateSaleInput) (model.Sale, bool, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return model.Sale{}, false, err
	}
	if in.PaymentMethod == "" {
		in.PaymentMethod = model.PaymentMethodCash
	}
	switch {
	case in.PaymentMethod != model.PaymentMethodCash && in.PaymentMethod != model.PaymentMethodYapePlin:
		return model.Sale{}, false, contracts.ValidationError{Field: "payment_method"}
	case key == "" || len(key) > maxIdempotencyKeyLen:
		return model.Sale{}, false, contracts.ValidationError{Field: "idempotency_key"}
	case in.CashSessionID == uuid.Nil:
		return model.Sale{}, false, contracts.ValidationError{Field: "cash_session_id"}
	case in.DepartureID == uuid.Nil:
		return model.Sale{}, false, contracts.ValidationError{Field: "departure_id"}
	case in.PassengerCount <= 0:
		return model.Sale{}, false, contracts.ValidationError{Field: "passenger_count"}
	}
	if in.Fiscal != nil {
		if err := validateFiscalChoice(in.Fiscal); err != nil {
			return model.Sale{}, false, err
		}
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
				existing.DepartureID != in.DepartureID || existing.PassengerCount != in.PassengerCount ||
				existing.PaymentMethod != in.PaymentMethod || !sameChoice(existing, in.Fiscal) {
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
		// The owner decides whether this point's sales carry a fiscal choice; a forged request cannot skip it.
		issue, err := repository.IssueEnabled(ctx, tx, orgID, posID)
		if err != nil {
			return err
		}
		if issue != (in.Fiscal != nil) {
			return contracts.ValidationError{Field: "fiscal_issue_choice"}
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
		draft := model.Sale{
			ID: saleID, OrganizationID: orgID, CashSessionID: session.ID, PointOfSaleID: posID, SellerID: p.UserID,
			DepartureID: in.DepartureID, PassengerCount: in.PassengerCount, UnitFareAmount: r.UnitFareAmount,
			TotalAmount: r.UnitFareAmount * int64(in.PassengerCount), Currency: r.Currency, PaymentMethod: in.PaymentMethod,
			Status: model.SaleConfirmed,
		}
		if c := in.Fiscal; c != nil {
			draft.FiscalKind, draft.CustomerDocument = &c.Kind, &c.CustomerDocument
			if c.CustomerName != "" {
				draft.CustomerName = &c.CustomerName
			}
		}
		if in.PaymentMethod == model.PaymentMethodYapePlin {
			until := time.Now().Add(model.DigitalPaymentWindow)
			draft.Status, draft.PaymentExpiresAt = model.SalePendingPayment, &until
		}
		if sale, err = repository.InsertSale(ctx, tx, draft, key); err != nil {
			return err
		}
		created = true
		if sale.Status == model.SalePendingPayment {
			return a.Record(ctx, event(ctx, p, orgID, "sale.pending_payment", "sale", sale.ID, sale))
		}
		if err := repository.InsertSaleMovement(ctx, tx, sale); err != nil {
			return err
		}
		if err := publishConfirmed(ctx, tx, sale, *session.BusinessDayID, r); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "sale.confirmed", "sale", sale.ID, sale))
	})
	if err != nil {
		return model.Sale{}, false, err
	}
	return sale, created, nil
}

// publishConfirmed enqueues sale_confirmed, with the labels reports need.
func publishConfirmed(ctx context.Context, tx pgx.Tx, sale model.Sale, dayID uuid.UUID, r contracts.CapacityReservation) error {
	e, err := contracts.NewEvent(contracts.EventSaleConfirmed, sale.OrganizationID, sale.ID, audit.RequestMetaFrom(ctx).RequestID, contracts.SaleConfirmed{
		SaleID: sale.ID, CashSessionID: sale.CashSessionID, BusinessDayID: dayID,
		PointOfSaleID: sale.PointOfSaleID, SellerID: sale.SellerID,
		DepartureID: sale.DepartureID, RouteID: r.RouteID, RouteOrigin: r.RouteOrigin, RouteDestination: r.RouteDestination,
		DepartureAt: r.DepartureAt, PassengerCount: sale.PassengerCount, TotalAmount: sale.TotalAmount,
		Currency: sale.Currency, PaymentMethod: sale.PaymentMethod, FiscalIssueChoice: issueChoice(sale),
	})
	if err != nil {
		return err
	}
	return outbox.Enqueue(ctx, tx, e)
}

var (
	dniPattern = regexp.MustCompile(`^[0-9]{8}$`)
	rucPattern = regexp.MustCompile(`^[0-9]{11}$`)
)

// validateFiscalChoice trims the choice and checks it: a boleta needs the
// passenger's DNI; a factura, the customer's RUC and legal name. The exact
// SUNAT rules arrive with the selected issuer's specification.
func validateFiscalChoice(c *model.FiscalChoice) error {
	c.CustomerDocument, c.CustomerName = strings.TrimSpace(c.CustomerDocument), strings.TrimSpace(c.CustomerName)
	switch {
	case c.Kind != "boleta" && c.Kind != "factura":
		return contracts.ValidationError{Field: "fiscal_kind"}
	case c.Kind == "boleta" && !dniPattern.MatchString(c.CustomerDocument),
		c.Kind == "factura" && !rucPattern.MatchString(c.CustomerDocument):
		return contracts.ValidationError{Field: "customer_document"}
	case c.Kind == "factura" && c.CustomerName == "", len([]rune(c.CustomerName)) > 200:
		return contracts.ValidationError{Field: "customer_name"}
	}
	return nil
}

func sameChoice(s model.Sale, c *model.FiscalChoice) bool {
	if c == nil || s.FiscalKind == nil {
		return c == nil && s.FiscalKind == nil
	}
	name := ""
	if s.CustomerName != nil {
		name = *s.CustomerName
	}
	return *s.FiscalKind == c.Kind && *s.CustomerDocument == c.CustomerDocument && name == c.CustomerName
}

func issueChoice(s model.Sale) *contracts.FiscalIssueChoice {
	if s.FiscalKind == nil {
		return nil
	}
	c := &contracts.FiscalIssueChoice{Kind: *s.FiscalKind, CustomerDocument: *s.CustomerDocument}
	if s.CustomerName != nil {
		c.CustomerName = *s.CustomerName
	}
	return c
}

// systemEvent audits what the platform did on its own (a payment, an expiry): no user acted.
func systemEvent(origin, action string, sale model.Sale) audit.Event {
	after, _ := json.Marshal(sale)
	return audit.Event{
		OrganizationID: sale.OrganizationID, Action: action, ResourceType: "sale", ResourceID: sale.ID.String(),
		Origin: origin, After: after,
	}
}

// ConfirmPaidSale confirms a Yape/Plin sale its payment provider proved paid.
// It is idempotent: a sale already confirmed stays as it is. A payment of
// another amount or currency is contracts.ErrConflict; one after the window
// closed is contracts.ErrPaymentWindowClosed.
func (s *Service) ConfirmPaidSale(ctx context.Context, orgID, saleID uuid.UUID, amount int64, currency string) error {
	return s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		sale, err := repository.LockSale(ctx, tx, orgID, saleID)
		switch {
		case err != nil:
			return err
		case sale.PaymentMethod == model.PaymentMethodCash:
			return contracts.ErrConflict
		case sale.Status == model.SaleConfirmed:
			return nil
		case sale.Status == model.SaleExpired || !time.Now().Before(*sale.PaymentExpiresAt):
			return contracts.ErrPaymentWindowClosed
		case amount != sale.TotalAmount || currency != sale.Currency:
			return contracts.ErrConflict
		}
		// The register stays open while a payment is pending, so the sale counts in its X.
		session, err := repository.LockSession(ctx, tx, orgID, sale.CashSessionID)
		if err != nil {
			return err
		}
		r, err := s.capacity.Reserve(ctx, tx, orgID, sale.DepartureID, sale.ID, sale.PassengerCount) // returns the held seats
		if err != nil {
			return err
		}
		if err := repository.SetSaleStatus(ctx, tx, orgID, sale.ID, model.SaleConfirmed); err != nil {
			return err
		}
		sale.Status = model.SaleConfirmed
		if err := publishConfirmed(ctx, tx, sale, *session.BusinessDayID, r); err != nil {
			return err
		}
		return a.Record(ctx, systemEvent("passenger-payments", "sale.paid", sale))
	})
}

// ExpirePendingSales closes the window of every unpaid Yape/Plin sale past its
// end and releases its seats. The worker runs it periodically; it returns how many expired.
func (s *Service) ExpirePendingSales(ctx context.Context) (int, error) {
	var n int
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		overdue, err := repository.LockOverduePayments(ctx, tx)
		if err != nil {
			return err
		}
		for _, sale := range overdue {
			if err := s.capacity.Release(ctx, tx, sale.OrganizationID, sale.ID); err != nil {
				return err
			}
			if err := repository.SetSaleStatus(ctx, tx, sale.OrganizationID, sale.ID, model.SaleExpired); err != nil {
				return err
			}
			sale.Status = model.SaleExpired
			if err := a.Record(ctx, systemEvent("salescash-expiry", "sale.payment_expired", sale)); err != nil {
				return err
			}
		}
		n = len(overdue)
		return nil
	})
	return n, err
}

// PendingSale reads a Yape/Plin sale for the module that charges it (contracts.SalePayments).
func (s *Service) PendingSale(ctx context.Context, orgID, saleID uuid.UUID) (contracts.PendingSale, error) {
	var out contracts.PendingSale
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		sale, err := repository.LockSale(ctx, tx, orgID, saleID)
		if err != nil {
			return err
		}
		if sale.PaymentMethod == model.PaymentMethodCash {
			return contracts.ErrNotFound
		}
		out = contracts.PendingSale{
			ID: sale.ID, PointOfSaleID: sale.PointOfSaleID, TotalAmount: sale.TotalAmount, Currency: sale.Currency,
			Status: sale.Status, PaymentExpiresAt: *sale.PaymentExpiresAt,
		}
		return nil
	})
	return out, err
}
