// Package fake is a simulated CPE issuer for development: it accepts every
// document. A real issuer replaces it only once certified (docs/adr).
package fake

import (
	"context"
	"encoding/json"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
)

type issuer struct{}

// New ignores the credentials: the simulated issuer has none to check.
func New(json.RawMessage) (model.Issuer, error) { return issuer{}, nil }

func (issuer) Name() string { return "fakesunat" }

func (issuer) Submit(_ context.Context, sub model.Submission) (model.Result, error) {
	return model.Result{Accepted: true, XML: []byte("<simulado>" + sub.Series + "</simulado>"), CDR: []byte("<cdr-simulado/>")}, nil
}

// FindByIdempotencyKey: an issuer that always answers never leaves a document in doubt.
func (issuer) FindByIdempotencyKey(context.Context, string) (model.Lookup, error) {
	return model.Lookup{}, nil
}
