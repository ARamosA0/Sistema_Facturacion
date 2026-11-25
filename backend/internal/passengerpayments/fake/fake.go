// Package fake is a simulated Yape/Plin provider: it builds checkouts locally
// and signs callbacks with HMAC-SHA256. Tests and, later, development use it;
// a real adapter replaces it only after its provider is selected (docs/adr).
package fake

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
)

// SignatureHeader carries the hex HMAC-SHA256 of the callback body.
const SignatureHeader = "X-Fake-Signature"

type provider struct{ key []byte }

// New builds the provider from {"signing_key": "..."}.
func New(credentials json.RawMessage) (model.Provider, error) {
	var c struct {
		SigningKey string `json:"signing_key"`
	}
	if err := json.Unmarshal(credentials, &c); err != nil || len(c.SigningKey) < 8 {
		return nil, errors.New("fake: signing_key of 8 or more characters is required")
	}
	return provider{key: []byte(c.SigningKey)}, nil
}

func (provider) Name() string { return "fakepay" }

func (provider) CreateOrder(_ context.Context, in model.CreateOrderInput) (model.Checkout, error) {
	ref := "fake-" + in.Reference
	return model.Checkout{ProviderReference: ref, PaymentURL: "https://pay.example.test/" + ref, QRData: "fakepay:" + ref}, nil
}

func (p provider) VerifyWebhook(_ context.Context, h http.Header, body []byte) (model.ProviderEvent, error) {
	got, err := hex.DecodeString(h.Get(SignatureHeader))
	if err != nil || !hmac.Equal(got, sign(p.key, body)) {
		return model.ProviderEvent{}, model.ErrUnverified
	}
	var e struct {
		EventID   string `json:"event_id"`
		Reference string `json:"reference"`
		Status    string `json:"status"`
		Amount    int64  `json:"amount"`
		Currency  string `json:"currency"`
	}
	if err := json.Unmarshal(body, &e); err != nil || e.EventID == "" {
		return model.ProviderEvent{}, model.ErrUnverified
	}
	return model.ProviderEvent{EventID: e.EventID, ProviderReference: e.Reference, Paid: e.Status == "paid", Amount: e.Amount, Currency: e.Currency}, nil
}

// Sign is the signature the simulated provider sends with body.
func Sign(key, body []byte) string { return hex.EncodeToString(sign(key, body)) }

func sign(key, body []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(body)
	return m.Sum(nil)
}
