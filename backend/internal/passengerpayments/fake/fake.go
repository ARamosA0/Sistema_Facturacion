// Package fake is a simulated Yape/Plin provider: it builds checkouts locally
// and signs callbacks with HMAC-SHA256. Tests and, later, development use it;
// a real adapter replaces it only after its provider is selected (docs/adr).
package fake

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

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

// CreateOrder's link carries the paid callback already signed: following it
// (DevRoutes) is the provider telling the platform the order was paid.
func (p provider) CreateOrder(_ context.Context, in model.CreateOrderInput) (model.Checkout, error) {
	ref := "fake-" + in.Reference
	body, _ := json.Marshal(map[string]any{
		"event_id": "evt-" + in.Reference, "reference": ref, "status": "paid", "amount": in.Amount, "currency": in.Currency,
	})
	link := DevPayPath + "?" + url.Values{
		"order": {in.Reference}, "event": {base64.RawURLEncoding.EncodeToString(body)}, "sig": {Sign(p.key, body)},
	}.Encode()
	return model.Checkout{ProviderReference: ref, PaymentURL: link, QRData: link}, nil
}

// DevPayPath is where a simulated payment link leads (under /v1/webhooks).
const DevPayPath = "/v1/webhooks/dev/fakepay/pay"

// DevRoutes serves the simulated payment link in development: it hands the
// signed callback to handle, as the provider would. Never mount it in production.
func DevRoutes(handle func(ctx context.Context, provider string, orderID uuid.UUID, h http.Header, body []byte) error) func(chi.Router) {
	return func(r chi.Router) {
		r.Get("/dev/fakepay/pay", func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			order, err := uuid.Parse(q.Get("order"))
			body, err2 := base64.RawURLEncoding.DecodeString(q.Get("event"))
			if err != nil || err2 != nil {
				http.Error(w, "enlace de pago inválido", http.StatusBadRequest)
				return
			}
			h := http.Header{}
			h.Set(SignatureHeader, q.Get("sig"))
			if err := handle(r.Context(), "fakepay", order, h, body); err != nil {
				http.Error(w, "el pago simulado no se aplicó", http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!doctype html><title>Pago simulado</title><p>Pago simulado aceptado. Puedes cerrar esta pestaña.</p>"))
		})
	}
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
