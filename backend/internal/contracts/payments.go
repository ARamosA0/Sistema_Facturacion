package contracts

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrPaymentWindowClosed: a digital sale was paid after its window closed and
// its seats were released. The money must be returned; the sale is not confirmed.
var ErrPaymentWindowClosed = errors.New("payment window closed")

// PendingSale is what the payment module needs to charge a digital sale.
type PendingSale struct {
	ID               uuid.UUID
	PointOfSaleID    uuid.UUID
	TotalAmount      int64 // céntimos
	Currency         string
	Status           string // pending_payment, confirmed or expired
	PaymentExpiresAt time.Time
}

// SalePayments lets the module that collects a Yape/Plin payment read the
// sale it charges and settle it. salescash implements it.
type SalePayments interface {
	// PendingSale is ErrNotFound for a missing sale or one paid in cash.
	PendingSale(ctx context.Context, orgID, saleID uuid.UUID) (PendingSale, error)
	// ConfirmPaidSale is idempotent; see salescash.Service.ConfirmPaidSale.
	ConfirmPaidSale(ctx context.Context, orgID, saleID uuid.UUID, amount int64, currency string) error
}
