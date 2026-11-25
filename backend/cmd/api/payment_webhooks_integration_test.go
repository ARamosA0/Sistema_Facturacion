//go:build integration

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/fake"
	paymentshandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/handler"
	paymentsmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
	paymentsservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
)

const signingKey = "whsec_test_key"

type paymentOrder struct {
	ID          string `json:"id"`
	SaleID      string `json:"sale_id"`
	Status      string `json:"status"`
	Amount      int64  `json:"amount"`
	PaymentURL  string `json:"payment_url"`
	ProviderRef string `json:"provider_reference"`
}

// withPayments serves the world with the payment module and its webhooks the
// way cmd/api does, with the simulated provider registered and configured.
func (w *world) withPayments() {
	w.t.Helper()
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	env, _ := secrets.NewEnvelope(key)
	svc := paymentsservice.New(w.pool, env, map[string]paymentsmodel.Adapter{"fakepay": fake.New})
	svc.Sales = w.salescash()
	h := paymentshandler.New(svc)
	w.srv = httptest.NewTLSServer(withWebhooks(newAPI(w.pool, nil, h.Routes), h.Webhooks))
	w.t.Cleanup(w.srv.Close)
	owner := w.signIn("owner@sales.test")
	w.expect(w.do(owner, http.MethodPut, w.path("passenger-payment-providers/fakepay"),
		map[string]any{"enabled": true, "credentials": map[string]string{"signing_key": signingKey}}), http.StatusOK)
}

func (w *world) startPayment(c *http.Client, saleID string, status int) paymentOrder {
	w.t.Helper()
	var o paymentOrder
	r := w.expect(w.do(c, http.MethodPost, w.path("sales/"+saleID+"/payment-order"), nil), status)
	if status < 300 {
		r.decode(w.t, &o)
	}
	return o
}

// notify posts a provider callback for the order, signed with key.
func (w *world) notify(o paymentOrder, key string, event map[string]any) int {
	w.t.Helper()
	body, _ := json.Marshal(event)
	req, _ := http.NewRequest(http.MethodPost, w.srv.URL+"/v1/webhooks/passenger-payments/fakepay/"+o.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(fake.SignatureHeader, fake.Sign([]byte(key), body))
	resp, err := w.srv.Client().Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func paid(o paymentOrder, eventID string) map[string]any {
	return map[string]any{"event_id": eventID, "reference": o.ProviderRef, "status": "paid", "amount": o.Amount, "currency": "PEN"}
}

// pendingDigitalSale opens a1's register and starts a two-seat Yape/Plin sale.
func (w *world) pendingDigitalSale() (*http.Client, digitalSale) {
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	return a1, w.sellDigital(a1, "digital-1", s.ID, 2)
}

func TestValidWebhookConfirmsExactlyOnePendingDigitalSale(t *testing.T) {
	w := newWorld(t)
	w.withPayments()
	a1, sale := w.pendingDigitalSale()

	o := w.startPayment(a1, sale.ID, http.StatusCreated)
	if o.SaleID != sale.ID || o.Status != "pending" || o.Amount != 9000 || o.PaymentURL == "" {
		t.Fatalf("order = %+v", o)
	}
	if again := w.startPayment(a1, sale.ID, http.StatusOK); again.ID != o.ID {
		t.Fatalf("asking again made order %s, want the same %s", again.ID, o.ID)
	}
	for range 2 { // the provider retries its callback
		if status := w.notify(o, signingKey, paid(o, "evt-1")); status != http.StatusOK {
			t.Fatalf("webhook status = %d", status)
		}
	}
	if got := w.saleStatus(sale.ID); got != "confirmed" {
		t.Fatalf("sale is %s, want confirmed", got)
	}
	if n := w.count(confirmedEvents); n != 1 {
		t.Fatalf("sale_confirmed events = %d, want exactly one", n)
	}
	if n := w.count(`SELECT count(*) FROM passenger_payment_webhooks`); n != 1 {
		t.Fatalf("stored callbacks = %d, want the one event once", n)
	}
	if n := w.count(`SELECT count(*) FROM passenger_payment_orders WHERE status = 'paid' AND paid_at IS NOT NULL`); n != 1 {
		t.Fatal("the order is not paid")
	}
}

func TestForgedOrMismatchedWebhookDoesNotConfirmTheSale(t *testing.T) {
	w := newWorld(t)
	w.withPayments()
	a1, sale := w.pendingDigitalSale()
	o := w.startPayment(a1, sale.ID, http.StatusCreated)

	if status := w.notify(o, "not-the-merchant-key", paid(o, "evt-forged")); status != http.StatusUnauthorized {
		t.Fatalf("forged callback status = %d, want 401", status)
	}
	for name, event := range map[string]map[string]any{
		"another amount":    {"event_id": "evt-a", "reference": o.ProviderRef, "status": "paid", "amount": 1, "currency": "PEN"},
		"another currency":  {"event_id": "evt-c", "reference": o.ProviderRef, "status": "paid", "amount": o.Amount, "currency": "USD"},
		"another reference": {"event_id": "evt-r", "reference": "fake-other", "status": "paid", "amount": o.Amount, "currency": "PEN"},
		"not paid":          {"event_id": "evt-f", "reference": o.ProviderRef, "status": "failed", "amount": o.Amount, "currency": "PEN"},
	} {
		if status := w.notify(o, signingKey, event); status != http.StatusOK {
			t.Errorf("%s: status = %d, want 200 (authentic, recorded, not applied)", name, status)
		}
	}
	if got := w.saleStatus(sale.ID); got != "pending_payment" {
		t.Fatalf("sale is %s, want still pending", got)
	}
	if n := w.count(`SELECT count(*) FROM passenger_payment_orders WHERE status = 'pending'`); n != 1 {
		t.Fatal("the order left pending")
	}
	if n := w.count(`SELECT count(*) FROM passenger_payment_webhooks WHERE outcome = 'rejected'`); n != 4 {
		t.Fatalf("rejected callbacks kept = %d, want the 4 authentic ones (not the forged one)", n)
	}
	if n := w.count(`SELECT count(*) FROM cash_movements`) + w.count(confirmedEvents); n != 0 {
		t.Fatal("a rejected callback moved cash or confirmed a sale")
	}
}

func TestPaymentAfterTheWindowIsKeptForRefundAndNotConfirmed(t *testing.T) {
	w := newWorld(t)
	w.withPayments()
	a1, sale := w.pendingDigitalSale()
	o := w.startPayment(a1, sale.ID, http.StatusCreated)
	w.exec(`UPDATE sales SET payment_expires_at = now() - interval '1 second'`)

	if status := w.notify(o, signingKey, paid(o, "evt-late")); status != http.StatusOK {
		t.Fatalf("late callback status = %d", status)
	}
	if got := w.saleStatus(sale.ID); got == "confirmed" {
		t.Fatal("a payment after the window confirmed the sale")
	}
	if n := w.count(`SELECT count(*) FROM passenger_payment_orders WHERE status = 'paid_after_expiry'`); n != 1 {
		t.Fatal("the late payment is not marked for a refund")
	}
	if n := w.count(`SELECT count(*) FROM audit_events WHERE action = 'passenger_payment.paid_after_expiry'`); n != 1 {
		t.Fatal("the late payment is not audited")
	}
}

func TestOnlyTheSellersPointStartsAPaymentAndOnlyWithAProvider(t *testing.T) {
	w := newWorld(t)
	w.withPayments()
	a1, sale := w.pendingDigitalSale()

	w.startPayment(w.signIn("b1@sales.test"), sale.ID, http.StatusNotFound) // another point's worker
	w.startPayment(w.signIn("owner@sales.test"), sale.ID, http.StatusForbidden)
	w.exec(`UPDATE passenger_payment_providers SET enabled = false`)
	expectError(t, w.expect(w.do(a1, http.MethodPost, w.path("sales/"+sale.ID+"/payment-order"), nil), http.StatusConflict), "no_payment_provider")
	if n := w.count(`SELECT count(*) FROM passenger_payment_orders`); n != 0 {
		t.Fatalf("orders = %d, want none", n)
	}
	if status := w.notify(paymentOrder{ID: sale.ID}, signingKey, map[string]any{"event_id": "x"}); status != http.StatusNotFound {
		t.Fatalf("callback for an unknown order: status = %d, want 404", status)
	}
}
