package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Sale field order matches the repository's column order. Amounts are in
// céntimos; the server takes the fare from the departure, never from the client.
type Sale struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	CashSessionID  uuid.UUID `json:"cash_session_id"`
	PointOfSaleID  uuid.UUID `json:"point_of_sale_id"`
	SellerID       uuid.UUID `json:"seller_id"`
	DepartureID    uuid.UUID `json:"departure_id"`
	PassengerCount int       `json:"passenger_count"`
	UnitFareAmount int64     `json:"unit_fare_amount"`
	TotalAmount    int64     `json:"total_amount"`
	Currency       string    `json:"currency"`
	PaymentMethod  string    `json:"payment_method"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	// PaymentExpiresAt ends a Yape/Plin sale's window to be paid; null for cash.
	PaymentExpiresAt *time.Time `json:"payment_expires_at"`
	// The fiscal choice, fixed at the sale; null when its point does not issue.
	FiscalKind       *string `json:"fiscal_kind"`
	CustomerDocument *string `json:"customer_document"`
	CustomerName     *string `json:"customer_name"`
}

// FiscalChoice is the document a worker asks for: a boleta with the
// passenger's DNI, or a factura with the customer's RUC and legal name.
type FiscalChoice struct {
	Kind             string
	CustomerDocument string
	CustomerName     string
}

// FiscalSetting is whether a point's sales carry a fiscal choice (point nil: the organization's).
type FiscalSetting struct {
	PointOfSaleID *uuid.UUID `json:"point_of_sale_id"`
	IssueEnabled  bool       `json:"issue_enabled"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

const (
	PaymentMethodCash     = "cash"
	PaymentMethodYapePlin = "yape_plin"

	SaleConfirmed      = "confirmed"
	SalePendingPayment = "pending_payment"
	SaleExpired        = "expired"

	// DigitalPaymentWindow is how long a Yape/Plin sale holds its seats unpaid.
	DigitalPaymentWindow = 10 * time.Minute
)

// ErrPaymentsPending: a register cannot close while a sale's payment is in flight.
var ErrPaymentsPending = errors.New("payments pending")

type CreateSaleInput struct {
	CashSessionID  uuid.UUID
	DepartureID    uuid.UUID
	PassengerCount int
	PaymentMethod  string // "" is cash
	Fiscal         *FiscalChoice
}
