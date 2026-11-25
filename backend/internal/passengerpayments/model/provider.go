// Package model holds the passenger-payment types: merchant adapters and the
// accounts each point of sale charges Yape/Plin through.
package model

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Provider is a payment adapter built with one merchant account's credentials.
// Orders, webhooks and status checks arrive with the first adapter (wave 2, task 2).
type Provider interface {
	Name() string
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

var ErrNoProvider = errors.New("no enabled passenger payment provider")
