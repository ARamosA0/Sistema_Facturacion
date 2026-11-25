//go:build integration

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	fiscalhandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/handler"
	fiscalmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
	fiscalservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/service"
	paymentshandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/handler"
	paymentsmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
	paymentsservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
)

// fakeAdapter stands for a provider adapter: it needs an api_key and keeps it,
// so a test can tell which credentials built it.
type fakeAdapter struct{ name, key string }

func (f fakeAdapter) Name() string { return f.name }

// These tests only configure credentials: they never charge.
func (fakeAdapter) CreateOrder(context.Context, paymentsmodel.CreateOrderInput) (paymentsmodel.Checkout, error) {
	return paymentsmodel.Checkout{}, errors.New("not used")
}

func (fakeAdapter) VerifyWebhook(context.Context, http.Header, []byte) (paymentsmodel.ProviderEvent, error) {
	return paymentsmodel.ProviderEvent{}, errors.New("not used")
}

func (fakeAdapter) Submit(context.Context, fiscalmodel.Submission) (fiscalmodel.Result, error) {
	return fiscalmodel.Result{}, errors.New("not used")
}

func (fakeAdapter) FindByIdempotencyKey(context.Context, string) (fiscalmodel.Lookup, error) {
	return fiscalmodel.Lookup{}, errors.New("not used")
}

func build(name string, raw json.RawMessage) (fakeAdapter, error) {
	var c struct {
		APIKey string `json:"api_key"`
	}
	if err := json.Unmarshal(raw, &c); err != nil || c.APIKey == "" {
		return fakeAdapter{}, errors.New("api_key is required")
	}
	return fakeAdapter{name: name, key: c.APIKey}, nil
}

func paymentAdapters(names ...string) map[string]paymentsmodel.Adapter {
	m := map[string]paymentsmodel.Adapter{}
	for _, n := range names {
		m[n] = func(raw json.RawMessage) (paymentsmodel.Provider, error) { return build(n, raw) }
	}
	return m
}

func issuerAdapters(names ...string) map[string]fiscalmodel.Adapter {
	m := map[string]fiscalmodel.Adapter{}
	for _, n := range names {
		m[n] = func(raw json.RawMessage) (fiscalmodel.Issuer, error) { return build(n, raw) }
	}
	return m
}

type integrations struct {
	env      *secrets.Envelope
	payments *paymentsservice.Service
	fiscal   *fiscalservice.Service
}

// withIntegrations serves the world again with the payment and fiscal modules
// mounted the way cmd/api mounts them, with fake adapters registered.
func (w *world) withIntegrations() integrations {
	w.t.Helper()
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	env, err := secrets.NewEnvelope(key)
	if err != nil {
		w.t.Fatal(err)
	}
	in := integrations{
		env:      env,
		payments: paymentsservice.New(w.pool, env, paymentAdapters("fakepay")),
		fiscal:   fiscalservice.New(w.pool, env, issuerAdapters("sunat", "pse", "ose")),
	}
	w.srv = httptest.NewTLSServer(newAPI(w.pool, nil, paymentshandler.New(in.payments).Routes, fiscalhandler.New(in.fiscal).Routes))
	w.t.Cleanup(w.srv.Close)
	return in
}

func (w *world) pointOfSale(name string) uuid.UUID {
	w.t.Helper()
	var id uuid.UUID
	if err := w.pool.QueryRow(context.Background(), `SELECT id FROM points_of_sale WHERE name = $1`, name).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return id
}

// keyOf(t)(svc.ProviderFor(...)) is the api_key the returned adapter was built with.
func keyOf(t *testing.T) func(interface{ Name() string }, error) string {
	return func(p interface{ Name() string }, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("adapter: %v", err)
		}
		return p.(fakeAdapter).key
	}
}

func TestOwnerStoresPaymentCredentialsThatNoResponseOrAuditReveals(t *testing.T) {
	w := newWorld(t)
	in := w.withIntegrations()
	owner := w.signIn("owner@sales.test")

	r := w.expect(w.do(owner, http.MethodPut, w.path("passenger-payment-providers/fakepay"),
		map[string]any{"enabled": true, "credentials": map[string]string{"api_key": "sk_test_SECRET"}}), http.StatusOK)
	var cfg struct {
		Provider string `json:"provider"`
		Enabled  bool   `json:"enabled"`
	}
	r.decode(t, &cfg)
	if cfg.Provider != "fakepay" || !cfg.Enabled || strings.Contains(r.body, "sk_test") {
		t.Fatalf("response = %s", r.body)
	}
	if n := w.count(`SELECT count(*) FROM audit_events WHERE action = 'passenger_payment_provider.configured'`); n != 1 {
		t.Fatalf("audit events = %d, want 1", n)
	}
	if n := w.count(`SELECT count(*) FROM audit_events WHERE concat(before::text, after::text) LIKE '%sk_test%'`); n != 0 {
		t.Fatal("the audit trail holds the credential")
	}
	if got := keyOf(t)(in.payments.ProviderFor(context.Background(), w.org, w.posA)); got != "sk_test_SECRET" {
		t.Fatalf("adapter built with %q", got)
	}
}

func TestPointOfSaleCredentialsOverrideTheOrganizations(t *testing.T) {
	w := newWorld(t)
	in := w.withIntegrations()
	owner := w.signIn("owner@sales.test")
	ctx, posB := context.Background(), w.pointOfSale("Agencia B")

	w.expect(w.do(owner, http.MethodPut, w.path("passenger-payment-providers/fakepay"),
		map[string]any{"enabled": true, "credentials": map[string]string{"api_key": "org-key"}}), http.StatusOK)
	w.expect(w.do(owner, http.MethodPut, w.path("passenger-payment-providers/fakepay"),
		map[string]any{"point_of_sale_id": w.posA, "enabled": true, "credentials": map[string]string{"api_key": "agency-a-key"}}), http.StatusOK)

	if got := keyOf(t)(in.payments.ProviderFor(ctx, w.org, w.posA)); got != "agency-a-key" {
		t.Fatalf("agency A uses %q, want its own key", got)
	}
	if got := keyOf(t)(in.payments.ProviderFor(ctx, w.org, posB)); got != "org-key" {
		t.Fatalf("agency B uses %q, want the organization's key", got)
	}

	// Turning the organization's provider off keeps its secret and needs no credentials again.
	w.expect(w.do(owner, http.MethodPut, w.path("passenger-payment-providers/fakepay"), map[string]any{"enabled": false}), http.StatusOK)
	if _, err := in.payments.ProviderFor(ctx, w.org, posB); !errors.Is(err, paymentsmodel.ErrNoProvider) {
		t.Fatalf("agency B with the organization's provider off: err = %v, want ErrNoProvider", err)
	}
	if got := keyOf(t)(in.payments.ProviderFor(ctx, w.org, w.posA)); got != "agency-a-key" {
		t.Fatalf("agency A uses %q after the organization's provider was turned off", got)
	}
	if n := w.count(`SELECT count(*) FROM integration_secrets`); n != 2 {
		t.Fatalf("secrets = %d, want the organization's and agency A's", n)
	}
}

func TestOnlyTheOwnerConfiguresIntegrationCredentials(t *testing.T) {
	w := newWorld(t)
	w.withIntegrations()
	body := map[string]any{"enabled": true, "priority": 1, "credentials": map[string]string{"api_key": "k"}}

	for who, status := range map[string]int{"a1@sales.test": http.StatusForbidden, "admin@sales.test": http.StatusForbidden} {
		c := w.signIn(who)
		w.expect(w.do(c, http.MethodPut, w.path("fiscal-issuers/sunat"), body), status)
		w.expect(w.do(c, http.MethodPut, w.path("passenger-payment-providers/fakepay"), map[string]any{"enabled": true, "credentials": body["credentials"]}), status)
	}
	owner := w.signIn("owner@sales.test")
	other := "/v1/organizations/" + uuid.NewString() + "/fiscal-issuers/sunat"
	w.expect(w.do(owner, http.MethodPut, other, body), http.StatusNotFound)
	if n := w.count(`SELECT count(*) FROM integration_secrets`); n != 0 {
		t.Fatalf("secrets = %d, want none", n)
	}
}

func TestUnknownProvidersAndMalformedCredentialsAreRejected(t *testing.T) {
	w := newWorld(t)
	w.withIntegrations()
	owner := w.signIn("owner@sales.test")
	put := func(provider string, body map[string]any) response {
		return w.do(owner, http.MethodPut, w.path("passenger-payment-providers/"+provider), body)
	}

	for name, c := range map[string]struct {
		provider, field string
		body            map[string]any
	}{
		"unknown provider":     {"nopay", "provider", map[string]any{"enabled": true, "credentials": map[string]string{"api_key": "k"}}},
		"no credentials yet":   {"fakepay", "credentials", map[string]any{"enabled": true}},
		"rejected by adapter":  {"fakepay", "credentials", map[string]any{"enabled": true, "credentials": map[string]string{"wrong": "k"}}},
		"not an object":        {"fakepay", "credentials", map[string]any{"enabled": true, "credentials": "k"}},
		"another organization": {"fakepay", "point_of_sale_id", map[string]any{"point_of_sale_id": uuid.New(), "enabled": true, "credentials": map[string]string{"api_key": "k"}}},
	} {
		r := w.expect(put(c.provider, c.body), http.StatusUnprocessableEntity)
		if !strings.Contains(r.body, `"field":"`+c.field+`"`) {
			t.Errorf("%s: body = %s, want field %s", name, r.body, c.field)
		}
	}
	if n := w.count(`SELECT count(*) FROM integration_secrets`); n != 0 {
		t.Fatalf("secrets = %d, want none", n)
	}
}

func TestAnAdapterNoLongerRegisteredIsNotSilentlyReplaced(t *testing.T) {
	w := newWorld(t)
	in := w.withIntegrations()
	owner := w.signIn("owner@sales.test")
	w.expect(w.do(owner, http.MethodPut, w.path("passenger-payment-providers/fakepay"),
		map[string]any{"enabled": true, "credentials": map[string]string{"api_key": "k"}}), http.StatusOK)

	without := paymentsservice.New(w.pool, in.env, paymentAdapters("otherpay"))
	p, err := without.ProviderFor(context.Background(), w.org, w.posA)
	if err == nil || p != nil || errors.Is(err, paymentsmodel.ErrNoProvider) {
		t.Fatalf("ProviderFor with fakepay unregistered = %v, %v; want an error naming the missing adapter", p, err)
	}
}

func TestIssuersFollowTheOwnersOrderAndSkipDisabledOnes(t *testing.T) {
	w := newWorld(t)
	in := w.withIntegrations()
	owner := w.signIn("owner@sales.test")
	ctx := context.Background()
	put := func(provider string, body map[string]any) response {
		return w.do(owner, http.MethodPut, w.path("fiscal-issuers/"+provider), body)
	}
	creds := func(k string) map[string]string { return map[string]string{"api_key": k} }

	w.expect(put("sunat", map[string]any{"enabled": true, "priority": 2, "credentials": creds("sunat-key")}), http.StatusOK)
	w.expect(put("pse", map[string]any{"enabled": true, "priority": 1, "credentials": creds("pse-key")}), http.StatusOK)
	r := w.expect(put("ose", map[string]any{"enabled": false, "priority": 3, "credentials": creds("ose-key")}), http.StatusOK)
	if strings.Contains(r.body, "ose-key") {
		t.Fatalf("response = %s", r.body)
	}
	names := func() []string {
		issuers, err := in.fiscal.IssuersFor(ctx, w.org)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, i := range issuers {
			out = append(out, i.Name()+"="+i.(fakeAdapter).key)
		}
		return out
	}
	if got := strings.Join(names(), ","); got != "pse=pse-key,sunat=sunat-key" {
		t.Fatalf("issuers = %s", got)
	}

	// Reordering keeps the stored credentials.
	w.expect(put("sunat", map[string]any{"enabled": true, "priority": 1}), http.StatusOK)
	w.expect(put("pse", map[string]any{"enabled": true, "priority": 2}), http.StatusOK)
	if got := strings.Join(names(), ","); got != "sunat=sunat-key,pse=pse-key" {
		t.Fatalf("issuers after reordering = %s", got)
	}
	if !strings.Contains(w.expect(put("sunat", map[string]any{"enabled": true, "priority": 0}), http.StatusUnprocessableEntity).body, `"field":"priority"`) {
		t.Fatal("priority 0 was not rejected on its field")
	}
	if n := w.count(`SELECT count(*) FROM audit_events WHERE action = 'fiscal_issuer.configured'`); n != 5 {
		t.Fatalf("audit events = %d, want 5", n)
	}
}
