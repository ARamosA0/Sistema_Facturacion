// Package model holds the fiscal types: CPE issuer adapters (SUNAT, PSE, OSE)
// and the order an organization tries them in.
package model

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Issuer is a CPE issuer adapter built with one organization's credentials.
type Issuer interface {
	Name() string
	// Submit sends the document. ErrUnavailable: it was not sent; any other
	// error (ErrIndeterminate first) means it may have arrived.
	Submit(ctx context.Context, sub Submission) (Result, error)
	// FindByIdempotencyKey tells whether the issuer has the document;
	// Found=false proves it never got it.
	FindByIdempotencyKey(ctx context.Context, key string) (Lookup, error)
}

// Submission is the document every issuer receives, identical on a failover.
type Submission struct {
	IdempotencyKey   string
	Kind             string // boleta or factura
	Series           string
	Number           int64
	CustomerDocument string
	CustomerName     string
	TotalAmount      int64 // céntimos
	Currency         string
	IssuedAt         time.Time
}

// Result is an issuer's final answer: accepted with its XML and CDR, or rejected for good.
type Result struct {
	Accepted bool
	Reason   string
	XML      []byte
	CDR      []byte
}

type Lookup struct {
	Found  bool
	Result Result
}

var (
	ErrUnavailable   = errors.New("issuer unavailable: the document was not sent")
	ErrIndeterminate = errors.New("issuer did not answer: the document may have arrived")
)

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
