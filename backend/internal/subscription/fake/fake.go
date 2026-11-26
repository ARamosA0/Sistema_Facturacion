// Package fake is a simulated subscription gateway, "fakebill": its checkout
// link carries the signed callback that stores the payment method, and every
// charge is paid. Tests and development (INTEGRATIONS_FAKE) use it; a real
// gateway replaces it once one is selected. Never register it in production.
package fake

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
)

// SignatureHeader carries the hex HMAC-SHA256 of the callback body.
const SignatureHeader = "X-Fake-Signature"

// key signs the simulated callbacks: a development constant, not a secret.
var key = []byte("fakebill-development-signing-key")

// DevConfirmPath is where a simulated checkout link leads (under /v1/webhooks).
const DevConfirmPath = "/v1/webhooks/dev/fakebill/confirm"

type gateway struct {
	mu      sync.Mutex
	charges map[string]model.ChargeResult // by idempotency key
}

func New() model.Gateway { return &gateway{charges: map[string]model.ChargeResult{}} }

func (*gateway) Name() string { return "fakebill" }

func Sign(body []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func (*gateway) CreateMandate(_ context.Context, checkoutID uuid.UUID) (string, error) {
	body, _ := json.Marshal(map[string]string{
		"event_id": "evt-" + checkoutID.String(), "checkout_id": checkoutID.String(), "mandate": "mandate-" + checkoutID.String(),
	})
	return DevConfirmPath + "?" + url.Values{"event": {base64.RawURLEncoding.EncodeToString(body)}, "sig": {Sign(body)}}.Encode(), nil
}

func (g *gateway) Charge(_ context.Context, in model.Charge) (model.ChargeResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if r, ok := g.charges[in.IdempotencyKey]; ok {
		return r, nil
	}
	r := model.ChargeResult{Paid: true, Reference: "charge-" + uuid.NewString()}
	g.charges[in.IdempotencyKey] = r
	return r, nil
}

func (*gateway) VerifyWebhook(h http.Header, body []byte) (model.MandateEvent, error) {
	got, err := hex.DecodeString(h.Get(SignatureHeader))
	want, _ := hex.DecodeString(Sign(body))
	if err != nil || !hmac.Equal(got, want) {
		return model.MandateEvent{}, model.ErrUnverified
	}
	var e struct {
		EventID    string    `json:"event_id"`
		CheckoutID uuid.UUID `json:"checkout_id"`
		Mandate    string    `json:"mandate"`
	}
	if err := json.Unmarshal(body, &e); err != nil || e.EventID == "" || e.Mandate == "" {
		return model.MandateEvent{}, model.ErrUnverified
	}
	return model.MandateEvent{EventID: e.EventID, CheckoutID: e.CheckoutID, MandateReference: e.Mandate}, nil
}

// DevRoutes serves the simulated checkout link in development: it hands the
// signed callback to handle, as the gateway would, and returns the owner to
// its subscription page. Never mount it in production.
func DevRoutes(handle func(ctx context.Context, gateway string, h http.Header, body []byte) error) func(chi.Router) {
	return func(r chi.Router) {
		r.Get("/dev/fakebill/confirm", func(w http.ResponseWriter, r *http.Request) {
			body, err := base64.RawURLEncoding.DecodeString(r.URL.Query().Get("event"))
			if err != nil {
				http.Error(w, "enlace de pago inválido", http.StatusBadRequest)
				return
			}
			h := http.Header{}
			h.Set(SignatureHeader, r.URL.Query().Get("sig"))
			if err := handle(r.Context(), "fakebill", h, body); err != nil {
				http.Error(w, "el medio de pago simulado no se registró", http.StatusBadGateway)
				return
			}
			http.Redirect(w, r, "/subscription", http.StatusSeeOther)
		})
	}
}
