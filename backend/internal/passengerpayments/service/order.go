package service

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

const (
	orderPending         = "pending"
	orderPaid            = "paid"
	orderPaidAfterExpiry = "paid_after_expiry" // the money must be returned
)

// StartSalePayment creates the payment order of a pending Yape/Plin sale
// through its point's merchant account, or returns the order the sale already
// has (created=false). Only a worker of the sale's point of sale asks for it.
func (s *Service) StartSalePayment(ctx context.Context, p contracts.Principal, orgID, saleID uuid.UUID) (model.Order, bool, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleWorker); err != nil {
		return model.Order{}, false, err
	}
	sale, err := s.Sales.PendingSale(ctx, orgID, saleID)
	if err != nil {
		return model.Order{}, false, err
	}
	if !p.PointOfSaleID.Valid || p.PointOfSaleID.UUID != sale.PointOfSaleID {
		return model.Order{}, false, contracts.ErrNotFound
	}
	existing, err := repository.OrderOfSale(ctx, s.pool, orgID, saleID)
	if err == nil {
		return existing.Order, false, nil
	}
	if !errors.Is(err, contracts.ErrNotFound) {
		return model.Order{}, false, err
	}
	switch {
	case sale.Status != "pending_payment":
		return model.Order{}, false, contracts.ErrConflict
	case !time.Now().Before(sale.PaymentExpiresAt):
		return model.Order{}, false, contracts.ErrPaymentWindowClosed
	}

	name, secretName, err := repository.EnabledProvider(ctx, s.pool, orgID, sale.PointOfSaleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, false, model.ErrNoProvider
	}
	if err != nil {
		return model.Order{}, false, err
	}
	provider, err := s.build(ctx, orgID, name, secretName)
	if err != nil {
		return model.Order{}, false, err
	}
	orderID, err := uuid.NewV7()
	if err != nil {
		return model.Order{}, false, err
	}
	checkout, err := provider.CreateOrder(ctx, model.CreateOrderInput{
		Reference: orderID.String(), Amount: sale.TotalAmount, Currency: sale.Currency, ExpiresAt: sale.PaymentExpiresAt,
		NotifyURL: "/v1/webhooks/passenger-payments/" + name + "/" + orderID.String(), // the adapter adds the public host
	})
	if err != nil {
		return model.Order{}, false, fmt.Errorf("passenger payment provider %q: creating an order: %w", name, err)
	}
	order, err := repository.InsertOrder(ctx, s.pool, repository.StoredOrder{
		Order: model.Order{
			ID: orderID, SaleID: sale.ID, Provider: name, ProviderReference: checkout.ProviderReference,
			Amount: sale.TotalAmount, Currency: sale.Currency, ExpiresAt: sale.PaymentExpiresAt,
			PaymentURL: checkout.PaymentURL, QRData: checkout.QRData,
		},
		OrganizationID: orgID, SecretName: secretName,
	}, sale.PointOfSaleID)
	if errors.Is(err, contracts.ErrConflict) { // a concurrent request created the sale's order first
		existing, err := repository.OrderOfSale(ctx, s.pool, orgID, saleID)
		return existing.Order, false, err
	}
	return order, err == nil, err
}

// HandleWebhook applies a provider's callback about one order. It is verified
// with the credentials of the account that created the order (else
// model.ErrUnverified, and nothing is kept); every verified event is kept once
// as evidence. Only a paid event naming the order's reference, amount and
// currency confirms the sale, once. A payment after the sale's window closed
// leaves the order paid_after_expiry, audited, for the money to be returned.
func (s *Service) HandleWebhook(ctx context.Context, provider string, orderID uuid.UUID, h http.Header, body []byte) error {
	order, err := repository.LockOrder(ctx, s.pool, orderID)
	if err != nil {
		return err
	}
	if order.Provider != provider {
		return contracts.ErrNotFound
	}
	adapter, err := s.build(ctx, order.OrganizationID, order.Provider, order.SecretName)
	if err != nil {
		return err
	}
	ev, err := adapter.VerifyWebhook(ctx, h, body)
	if err != nil {
		return model.ErrUnverified
	}
	matches := ev.Paid && ev.ProviderReference == order.ProviderReference && ev.Amount == order.Amount && ev.Currency == order.Currency
	outcome := "rejected"
	if matches {
		outcome = "accepted"
	}

	settle := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		locked, err := repository.LockOrder(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if err := repository.RecordCallback(ctx, tx, order.Provider, ev.EventID, orderID, outcome, body); err != nil {
			return err
		}
		if !matches || locked.Status == orderPaidAfterExpiry {
			return nil
		}
		if locked.Status == orderPending {
			if err := repository.SetOrderStatus(ctx, tx, orderID, orderPaid); err != nil {
				return err
			}
		}
		settle = true // paid: confirm the sale, again if a retry finds it paid (confirming is idempotent)
		return nil
	})
	if err != nil || !settle {
		return err
	}

	err = s.Sales.ConfirmPaidSale(ctx, order.OrganizationID, order.SaleID, order.Amount, order.Currency)
	if !errors.Is(err, contracts.ErrPaymentWindowClosed) {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.SetOrderStatus(ctx, tx, orderID, orderPaidAfterExpiry); err != nil {
			return err
		}
		after, _ := json.Marshal(map[string]any{
			"order_id": orderID, "sale_id": order.SaleID, "amount": order.Amount, "provider": order.Provider,
			"provider_reference": order.ProviderReference,
		})
		return audit.NewService(tx).Record(ctx, audit.Event{
			OrganizationID: order.OrganizationID, Action: "passenger_payment.paid_after_expiry",
			ResourceType: "passenger_payment_order", ResourceID: orderID.String(), Origin: "passenger-payments", After: after,
		})
	})
}

// OrderOfSale is the payment order of a sale of the worker's point.
func (s *Service) OrderOfSale(ctx context.Context, p contracts.Principal, orgID, saleID uuid.UUID) (model.Order, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleWorker); err != nil || !p.PointOfSaleID.Valid {
		return model.Order{}, cmp.Or(err, contracts.ErrForbidden)
	}
	o, err := repository.OrderOfPointSale(ctx, s.pool, orgID, p.PointOfSaleID.UUID, saleID)
	return o.Order, err
}

// Orders is the owner's history: the Yape/Plin orders created on day (YYYY-MM-DD, Peru), newest first.
func (s *Service) Orders(ctx context.Context, p contracts.Principal, orgID uuid.UUID, day string) ([]repository.OrderRow, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner); err != nil {
		return nil, err
	}
	from, err := time.ParseInLocation(time.DateOnly, day, time.FixedZone("America/Lima", -5*60*60))
	if err != nil {
		return nil, contracts.ValidationError{Field: "date"}
	}
	return repository.ListOrders(ctx, s.pool, orgID, from, from.AddDate(0, 0, 1))
}
