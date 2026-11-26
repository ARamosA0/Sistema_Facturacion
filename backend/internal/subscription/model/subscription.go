package model

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Plan is what the platform offers: a monthly price and a limit of points of sale.
type Plan struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	PriceAmount     int64     `json:"price_amount"` // céntimos per month
	Currency        string    `json:"currency"`
	MaxPointsOfSale *int      `json:"max_points_of_sale"` // nil: no limit
	Active          bool      `json:"active"`
	CreatedAt       time.Time `json:"created_at"`
}

type PlanInput struct {
	Name            string `json:"name"`
	PriceAmount     int64  `json:"price_amount"`
	MaxPointsOfSale *int   `json:"max_points_of_sale"`
}

type Invoice struct {
	ID          uuid.UUID  `json:"id"`
	PlanName    string     `json:"plan_name"`
	Amount      int64      `json:"amount"`
	Currency    string     `json:"currency"`
	Status      string     `json:"status"`   // open (being charged) or paid
	Attempts    int        `json:"attempts"` // declined charges
	PeriodStart *time.Time `json:"period_start"`
	PeriodEnd   *time.Time `json:"period_end"`
	PaidAt      *time.Time `json:"paid_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Subscription is what the owner sees of its organization's subscription.
type Subscription struct {
	Status           Status     `json:"status"`
	PaidThrough      time.Time  `json:"paid_through"`  // end of the trial or of the paid month
	GraceEndsAt      time.Time  `json:"grace_ends_at"` // when a declined renewal suspends
	Plan             *Plan      `json:"plan"`
	HasPaymentMethod bool       `json:"has_payment_method"`
	NextChargeAt     *time.Time `json:"next_charge_at"`
	Plans            []Plan     `json:"plans"` // the ones the owner may choose
	Invoices         []Invoice  `json:"invoices"`
}

// Gateway is the platform's recurring-payment provider, configured with the
// platform's own merchant credentials, never an organization's.
type Gateway interface {
	Name() string
	// CreateMandate starts the owner's checkout. The gateway keeps the payment
	// method and confirms it with a signed callback that names checkoutID.
	CreateMandate(ctx context.Context, checkoutID uuid.UUID) (checkoutURL string, err error)
	// Charge charges the mandate once per idempotency key: a repeated key gets
	// the first answer. An error means the answer is unknown.
	Charge(ctx context.Context, in Charge) (ChargeResult, error)
	// VerifyWebhook authenticates a callback; ErrUnverified otherwise.
	VerifyWebhook(h http.Header, body []byte) (MandateEvent, error)
}

type Charge struct {
	MandateReference string
	IdempotencyKey   string
	Amount           int64
	Currency         string
}

// ChargeResult is the gateway's answer: paid, or declined when not Paid.
type ChargeResult struct {
	Paid      bool
	Reference string
}

// MandateEvent is a payment method the gateway stored for a checkout.
type MandateEvent struct {
	EventID          string
	CheckoutID       uuid.UUID
	MandateReference string
}

var (
	ErrUnverified = errors.New("subscription callback not verified")
	ErrNoGateway  = errors.New("no subscription gateway configured")
)
