//go:build integration

package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/fake"
	subscriptionhandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/handler"
	subscriptionmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	subscriptionservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/service"
)

type subscriptionView struct {
	Status           string     `json:"status"`
	PaidThrough      time.Time  `json:"paid_through"`
	HasPaymentMethod bool       `json:"has_payment_method"`
	NextChargeAt     *time.Time `json:"next_charge_at"`
	Plan             *plan      `json:"plan"`
	Plans            []plan     `json:"plans"`
	Invoices         []struct {
		Amount   int64  `json:"amount"`
		Status   string `json:"status"`
		Attempts int    `json:"attempts"`
	} `json:"invoices"`
}

type plan struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	PriceAmount     int64  `json:"price_amount"`
	MaxPointsOfSale *int   `json:"max_points_of_sale"`
	Active          bool   `json:"active"`
}

// gateway is the simulated gateway with its charges scripted and counted.
type gateway struct {
	subscriptionmodel.Gateway
	mu      sync.Mutex
	keys    map[string]int // charges per idempotency key
	decline bool
	lose    int // answers lost before one gets through
}

func (g *gateway) Charge(ctx context.Context, in subscriptionmodel.Charge) (subscriptionmodel.ChargeResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.keys[in.IdempotencyKey]++
	if g.lose > 0 {
		g.lose--
		return subscriptionmodel.ChargeResult{}, errors.New("timeout")
	}
	if g.decline {
		return subscriptionmodel.ChargeResult{}, nil
	}
	return g.Gateway.Charge(ctx, in)
}

// withSubscriptions serves the world with the subscription module and its
// callbacks, the way cmd/api does, charged through g.
func (w *world) withSubscriptions(g *gateway) *subscriptionservice.Service {
	w.t.Helper()
	g.Gateway, g.keys = fake.New(), map[string]int{}
	svc := subscriptionservice.New(w.pool, g)
	w.srv = httptest.NewTLSServer(withWebhooks(newAPIWith(w.pool, nil, svc), subscriptionhandler.New(svc).Webhooks))
	w.t.Cleanup(w.srv.Close)
	return svc
}

func (w *world) subscription(c *http.Client) subscriptionView {
	w.t.Helper()
	var s subscriptionView
	w.expect(w.do(c, http.MethodGet, w.path("subscription"), nil), http.StatusOK).decode(w.t, &s)
	return s
}

func (w *world) createPlan(admin *http.Client, name string, price int64, maxPoints any) plan {
	w.t.Helper()
	var p plan
	w.expect(w.do(admin, http.MethodPost, "/v1/subscription-plans",
		map[string]any{"name": name, "price_amount": price, "max_points_of_sale": maxPoints}), http.StatusCreated).decode(w.t, &p)
	return p
}

// registerPaymentMethod chooses the plan, starts the checkout and delivers the
// gateway's signed callback its link carries.
func (w *world) registerPaymentMethod(owner *http.Client, p plan) string {
	w.t.Helper()
	w.expect(w.do(owner, http.MethodPut, w.path("subscription/plan"), map[string]string{"plan_id": p.ID}), http.StatusOK)
	var co struct {
		CheckoutURL string `json:"checkout_url"`
	}
	w.expect(w.do(owner, http.MethodPost, w.path("subscription/checkout"), nil), http.StatusCreated).decode(w.t, &co)
	w.expect(w.callback(co.CheckoutURL), http.StatusOK)
	return co.CheckoutURL
}

func (w *world) callback(checkoutURL string) response {
	w.t.Helper()
	u, err := url.Parse(checkoutURL)
	if err != nil {
		w.t.Fatal(err)
	}
	body, err := base64.RawURLEncoding.DecodeString(u.Query().Get("event"))
	if err != nil {
		w.t.Fatal(err)
	}
	return w.do(w.srv.Client(), http.MethodPost, "/v1/webhooks/subscription/fakebill", json.RawMessage(body), fake.SignatureHeader, u.Query().Get("sig"))
}

// endPaidPeriod moves the paid period's end, and its renewal, ago into the past.
func (w *world) endPaidPeriod(ago time.Duration, trial bool) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), `UPDATE subscriptions SET trial = $1,
		paid_through = now() - $2::interval, next_charge_at = CASE WHEN mandate_reference IS NULL THEN NULL ELSE now() - $2::interval END`,
		trial, ago.String()); err != nil {
		w.t.Fatal(err)
	}
}

func chargeDue(t *testing.T, svc *subscriptionservice.Service) {
	t.Helper()
	if _, err := svc.ChargeDue(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestWorkerCannotManageTheSubscriptionNorAnOwnerThePlans(t *testing.T) {
	w := newWorld(t)
	w.withSubscriptions(&gateway{})
	a1, owner := w.signIn("a1@sales.test"), w.signIn("owner@sales.test")
	w.expect(w.do(a1, http.MethodGet, w.path("subscription"), nil), http.StatusForbidden)
	w.expect(w.do(a1, http.MethodPut, w.path("subscription/plan"), map[string]string{"plan_id": w.org.String()}), http.StatusForbidden)
	w.expect(w.do(a1, http.MethodPost, w.path("subscription/checkout"), nil), http.StatusForbidden)
	w.expect(w.do(owner, http.MethodPost, "/v1/subscription-plans", map[string]any{"name": "Gratis", "price_amount": 100}), http.StatusForbidden)
	w.expect(w.do(owner, http.MethodGet, "/v1/subscription-plans", nil), http.StatusForbidden)
}

func TestANewOrganizationIsOnTrialUntilItsOwnerSubscribes(t *testing.T) {
	w := newWorld(t)
	svc := w.withSubscriptions(&gateway{})
	admin, owner := w.signIn("admin@sales.test"), w.signIn("owner@sales.test")

	s := w.subscription(owner)
	if s.Status != "trial" || s.HasPaymentMethod || time.Until(s.PaidThrough) < 13*24*time.Hour || time.Until(s.PaidThrough) > 14*24*time.Hour {
		t.Fatalf("a new organization = %+v, want a 14-day trial", s)
	}
	basic := w.createPlan(admin, "Básico", 9900, 2)
	if s := w.subscription(owner); len(s.Plans) != 1 || s.Plans[0].ID != basic.ID {
		t.Fatalf("plans the owner may choose = %+v", s.Plans)
	}
	w.registerPaymentMethod(owner, basic)
	s = w.subscription(owner)
	if s.Status != "trial" || !s.HasPaymentMethod || s.Plan == nil || s.Plan.ID != basic.ID || s.NextChargeAt == nil || !s.NextChargeAt.Equal(s.PaidThrough) {
		t.Fatalf("after the checkout = %+v, want the first charge when the trial ends", s)
	}

	w.endPaidPeriod(time.Minute, true)
	trialEnd := w.subscription(owner).PaidThrough
	chargeDue(t, svc)
	s = w.subscription(owner)
	if s.Status != "active" || len(s.Invoices) != 1 || s.Invoices[0].Status != "paid" || s.Invoices[0].Amount != 9900 {
		t.Fatalf("after the first charge = %+v", s)
	}
	if want := trialEnd.AddDate(0, 1, 0); !s.PaidThrough.Equal(want) {
		t.Fatalf("paid through %v, want a month after the trial: %v", s.PaidThrough, want)
	}
}

func TestADuplicateCallbackAndALostAnswerChargeOnce(t *testing.T) {
	w := newWorld(t)
	g := &gateway{lose: 1}
	svc := w.withSubscriptions(g)
	admin, owner := w.signIn("admin@sales.test"), w.signIn("owner@sales.test")
	link := w.registerPaymentMethod(owner, w.createPlan(admin, "Básico", 9900, nil))
	w.expect(w.callback(link), http.StatusOK)
	if n := w.count(`SELECT count(*) FROM subscription_webhooks`); n != 1 {
		t.Fatalf("%d callbacks stored, want 1", n)
	}

	w.endPaidPeriod(time.Minute, false)
	chargeDue(t, svc) // the gateway's answer is lost
	if s := w.subscription(owner); s.Status != "grace" || len(s.Invoices) != 1 || s.Invoices[0].Status != "open" || s.Invoices[0].Attempts != 0 {
		t.Fatalf("after a lost answer = %+v, want the invoice open and no decline counted", s)
	}
	chargeDue(t, svc) // asked again with the same key
	if s := w.subscription(owner); s.Status != "active" || len(s.Invoices) != 1 || s.Invoices[0].Status != "paid" {
		t.Fatalf("after the retry = %+v", s)
	}
	if len(g.keys) != 1 {
		t.Fatalf("idempotency keys = %v, want one charge", g.keys)
	}
	chargeDue(t, svc)
	if n := w.count(`SELECT count(*) FROM subscription_invoices`); n != 1 {
		t.Fatalf("%d invoices after the renewal, want 1", n)
	}
}

func TestADeclinedRenewalGivesGraceThenOnlyReadingAndPaying(t *testing.T) {
	w := newWorld(t)
	g := &gateway{decline: true}
	svc := w.withSubscriptions(g)
	admin, owner, a1 := w.signIn("admin@sales.test"), w.signIn("owner@sales.test"), w.signIn("a1@sales.test")
	w.registerPaymentMethod(owner, w.createPlan(admin, "Básico", 9900, nil))
	s1 := w.openSession(a1)

	w.endPaidPeriod(time.Minute, false)
	chargeDue(t, svc)
	s := w.subscription(owner)
	if s.Status != "grace" || len(s.Invoices) != 1 || s.Invoices[0].Attempts != 1 || s.NextChargeAt == nil ||
		!s.NextChargeAt.Equal(s.PaidThrough.Add(24*time.Hour)) {
		t.Fatalf("after a declined renewal = %+v, want grace and a retry on day 1", s)
	}
	w.expect(w.sell(a1, "in-grace", s1.ID, 1), http.StatusCreated)

	w.endPaidPeriod(8*24*time.Hour, false)
	if s := w.subscription(owner); s.Status != "suspended" {
		t.Fatalf("after the grace = %s, want suspended", s.Status)
	}
	if r := w.expect(w.sell(a1, "suspended", s1.ID, 1), http.StatusPaymentRequired); r.body != `{"error":"subscription_suspended"}`+"\n" {
		t.Fatalf("a sale while suspended = %s", r.body)
	}
	w.expect(w.do(owner, http.MethodPost, w.path("points-of-sale"), map[string]string{"name": "Agencia C"}), http.StatusPaymentRequired)
	w.expect(w.closeSession(a1, s1.ID, 0), http.StatusOK) // what is open can be closed
	w.expect(w.do(owner, http.MethodGet, w.path("reports/business-days"), nil), http.StatusOK)
	w.expect(w.do(owner, http.MethodPost, w.path("subscription/checkout"), nil), http.StatusCreated)
	w.expect(w.do(admin, http.MethodPatch, w.path(""), map[string]string{"trade_name": "Sur"}), http.StatusOK)

	g.mu.Lock()
	g.decline = false
	g.mu.Unlock()
	w.exec(`UPDATE subscriptions SET next_charge_at = now()`) // the owner paid with another card
	chargeDue(t, svc)
	if s := w.subscription(owner); s.Status != "active" || time.Until(s.PaidThrough) < 27*24*time.Hour {
		t.Fatalf("after paying = %+v, want a month from now", s)
	}
}

func TestThePlanLimitsThePointsOfSale(t *testing.T) {
	w := newWorld(t)
	w.withSubscriptions(&gateway{})
	admin, owner := w.signIn("admin@sales.test"), w.signIn("owner@sales.test")
	one, two, unlimited := w.createPlan(admin, "Uno", 5000, 1), w.createPlan(admin, "Dos", 9900, 2), w.createPlan(admin, "Libre", 19900, nil)
	choose := func(p plan) response {
		return w.do(owner, http.MethodPut, w.path("subscription/plan"), map[string]string{"plan_id": p.ID})
	}
	newPoint := func() response {
		return w.do(owner, http.MethodPost, w.path("points-of-sale"), map[string]string{"name": "Agencia " + time.Now().Format("150405.000")})
	}

	if r := w.expect(choose(one), http.StatusConflict); r.body != `{"error":"plan_limit"}`+"\n" {
		t.Fatalf("a plan below the organization's 2 points = %s", r.body)
	}
	w.expect(choose(two), http.StatusOK)
	w.expect(newPoint(), http.StatusConflict)
	w.expect(choose(unlimited), http.StatusOK)
	w.expect(newPoint(), http.StatusCreated)

	w.expect(w.do(admin, http.MethodPatch, "/v1/subscription-plans/"+two.ID, map[string]bool{"active": false}), http.StatusOK)
	w.expect(choose(two), http.StatusUnprocessableEntity)
	var all []plan
	w.expect(w.do(admin, http.MethodGet, "/v1/subscription-plans", nil), http.StatusOK).decode(t, &all)
	if len(all) != 3 {
		t.Fatalf("the admin sees %d plans, want all 3", len(all))
	}
	if s := w.subscription(owner); len(s.Plans) != 2 {
		t.Fatalf("the owner may choose %d plans, want the 2 active", len(s.Plans))
	}
}

func TestAForgedCallbackStoresNoPaymentMethod(t *testing.T) {
	w := newWorld(t)
	w.withSubscriptions(&gateway{})
	owner := w.signIn("owner@sales.test")
	var co struct {
		CheckoutURL string `json:"checkout_url"`
	}
	w.expect(w.do(owner, http.MethodPost, w.path("subscription/checkout"), nil), http.StatusCreated).decode(t, &co)
	u, _ := url.Parse(co.CheckoutURL)
	body, _ := base64.RawURLEncoding.DecodeString(u.Query().Get("event"))
	w.expect(w.do(w.srv.Client(), http.MethodPost, "/v1/webhooks/subscription/fakebill", json.RawMessage(body),
		fake.SignatureHeader, fake.Sign([]byte(`{"event_id":"other"}`))), http.StatusUnauthorized)
	if s := w.subscription(owner); s.HasPaymentMethod || w.count(`SELECT count(*) FROM subscription_webhooks`) != 0 {
		t.Fatalf("a forged callback stored a payment method: %+v", s)
	}
}
