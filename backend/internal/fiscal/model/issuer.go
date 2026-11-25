// Package model holds the fiscal types: CPE issuer adapters (SUNAT, PSE, OSE)
// and the order an organization tries them in.
package model

import (
	"encoding/json"
	"time"
)

// Issuer is a CPE issuer adapter built with one organization's credentials.
// Submission and status lookup arrive with the document lifecycle (wave 2, task 4).
type Issuer interface {
	Name() string
}

// Adapter builds an Issuer from the credentials an owner stored and rejects
// malformed ones. Its errors must not quote the credentials.
type Adapter func(credentials json.RawMessage) (Issuer, error)

// Config is a configured issuer as clients see it: never its credentials.
type Config struct {
	Provider  string    `json:"provider"`
	Enabled   bool      `json:"enabled"`
	Priority  int       `json:"priority"` // 1 is tried first
	UpdatedAt time.Time `json:"updated_at"`
}

type ConfigureInput struct {
	Enabled     bool
	Priority    int
	Credentials json.RawMessage // nil keeps the stored ones
}
