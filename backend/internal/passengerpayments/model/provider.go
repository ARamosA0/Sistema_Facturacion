// Package model holds the passenger-payment types: merchant adapters and the
// accounts each point of sale charges Yape/Plin through.
package model

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Provider is a payment adapter built with one merchant account's credentials.
// Status queries for reconciliation arrive when a real provider is selected.
type Provider interface {
	Name() string
	// CreateOrder asks for a QR/link charging exactly in.Amount; the provider calls in.NotifyURL.
	CreateOrder(ctx context.Context, in CreateOrderInput) (Checkout, error)
	// VerifyWebhook authenticates a callback with the account's credentials and
	// reads it; ErrUnverified for anything it cannot authenticate.
	VerifyWebhook(ctx context.Context, h http.Header, body []byte) (ProviderEvent, error)
}

type CreateOrderInput struct {
	Reference string // our order ID
	Amount    int64  // céntimos
	Currency  string
	ExpiresAt time.Time
	NotifyURL string
}

type Checkout struct {
	ProviderReference string
	PaymentURL        string
	QRData            string
}

// ProviderEvent is an authenticated callback. It confirms an order only if
// it is paid and names the order's reference, amount and currency.
type ProviderEvent struct {
	EventID           string
	ProviderReference string
	Paid              bool
	Amount            int64
	Currency          string
}

// Order is a sale's payment order as the worker sees it.
type Order struct {
	ID                uuid.UUID `json:"id"`
	SaleID            uuid.UUID `json:"sale_id"`
	Provider          string    `json:"provider"`
	ProviderReference string    `json:"provider_reference"`
	Amount            int64     `json:"amount"`
	Currency          string    `json:"currency"`
	Status            string    `json:"status"` // pending, paid or paid_after_expiry (to refund)
	ExpiresAt         time.Time `json:"expires_at"`
	PaymentURL        string    `json:"payment_url"`
	QRData            string    `json:"qr_data"`
}

// Adapter builds a Provider from the credentials an owner stored and rejects
// malformed ones. Its errors must not quote the credentials.
type Adapter func(credentials json.RawMessage) (Provider, error)

// Config is a configured provider as clients see it: never its credentials.
type Config struct {
	Provider      string        `json:"provider"`
	PointOfSaleID uuid.NullUUID `json:"point_of_sale_id"` // null: the organization's account
	Enabled       bool          `json:"enabled"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type ConfigureInput struct {
	PointOfSaleID uuid.NullUUID
	Enabled       bool
	Credentials   json.RawMessage // nil keeps the stored ones
}

var (
	ErrNoProvider = errors.New("no enabled passenger payment provider")
	ErrUnverified = errors.New("callback not authenticated")
)
