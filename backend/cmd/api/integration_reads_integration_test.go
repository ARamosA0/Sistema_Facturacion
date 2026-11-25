//go:build integration

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	fiscalhandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/handler"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
)

func TestOwnerReadsTheIntegrationsWithoutTheirCredentials(t *testing.T) {
	w := newWorld(t)
	w.withPayments() // fakepay configured for the organization with a signing key
	owner := w.signIn("owner@sales.test")

	r := w.expect(w.do(owner, http.MethodGet, w.path("passenger-payment-providers"), nil), http.StatusOK)
	if !strings.Contains(r.body, `"available":["fakepay"]`) || !strings.Contains(r.body, `"provider":"fakepay"`) || strings.Contains(r.body, signingKey) {
		t.Fatalf("payment providers = %s", r.body)
	}
	w.setIssuance(owner, w.posA, true, http.StatusOK)
	if r := w.expect(w.do(owner, http.MethodGet, w.path("fiscal-settings"), nil), http.StatusOK); !strings.Contains(r.body, `"issue_enabled":true`) {
		t.Fatalf("fiscal settings = %s", r.body)
	}
	w.expect(w.do(w.signIn("a1@sales.test"), http.MethodGet, w.path("passenger-payment-providers"), nil), http.StatusForbidden)
}

func TestWorkerSeesWhetherItCanChargeAndFollowsItsOrder(t *testing.T) {
	w := newWorld(t)
	w.withPayments()
	a1, sale := w.pendingDigitalSale()

	can := func() string {
		return w.expect(w.do(a1, http.MethodGet, w.path("passenger-payment-providers/effective"), nil), http.StatusOK).body
	}
	if !strings.Contains(can(), `"available":true`) {
		t.Fatalf("effective = %s, want available", can())
	}
	w.expect(w.do(a1, http.MethodGet, w.path("sales/"+sale.ID+"/payment-order"), nil), http.StatusNotFound)
	o := w.startPayment(a1, sale.ID, http.StatusCreated)
	var got paymentOrder
	w.expect(w.do(a1, http.MethodGet, w.path("sales/"+sale.ID+"/payment-order"), nil), http.StatusOK).decode(t, &got)
	if got.ID != o.ID || got.Status != "pending" {
		t.Fatalf("order read back = %+v", got)
	}
	w.notify(o, signingKey, paid(o, "evt-1"))
	w.expect(w.do(a1, http.MethodGet, w.path("sales/"+sale.ID+"/payment-order"), nil), http.StatusOK).decode(t, &got)
	if got.Status != "paid" {
		t.Fatalf("after the callback the order is %s", got.Status)
	}
	w.exec(`UPDATE passenger_payment_providers SET enabled = false`)
	if !strings.Contains(can(), `"available":false`) {
		t.Fatalf("effective with the account off = %s", can())
	}
}

func TestTheSalesDocumentCanBeFollowed(t *testing.T) {
	w := newWorld(t)
	in := w.withIssuers(script{name: "sunat", submit: acceptAll, lookup: notThere}, script{name: "pse", submit: acceptAll, lookup: notThere})
	w.srv = newTestServer(t, w, in) // the fiscal routes on the world's server
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	var sale fiscalSale
	w.expect(w.sellWith(a1, "k1", s.ID, boleta("12345678")), http.StatusCreated).decode(t, &sale)

	w.expect(w.do(a1, http.MethodGet, w.path("sales/"+sale.ID+"/fiscal-document"), nil), http.StatusNotFound)
	if _, err := outbox.DispatchPending(context.Background(), w.pool, in.svc.Consume, 100); err != nil {
		t.Fatal(err)
	}
	doc := func() string {
		return w.expect(w.do(a1, http.MethodGet, w.path("sales/"+sale.ID+"/fiscal-document"), nil), http.StatusOK).body
	}
	if !strings.Contains(doc(), `"status":"pending_issue"`) || !strings.Contains(doc(), `"series":"B001"`) {
		t.Fatalf("document before issuing = %s", doc())
	}
	if _, err := in.svc.IssueDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc(), `"status":"accepted"`) {
		t.Fatalf("document after issuing = %s", doc())
	}
	w.expect(w.do(w.signIn("b1@sales.test"), http.MethodGet, w.path("sales/"+sale.ID+"/fiscal-document"), nil), http.StatusNotFound)
}

// newTestServer serves the world with the fiscal module's routes mounted.
func newTestServer(t *testing.T, w *world, in *issuance) *httptest.Server {
	srv := httptest.NewTLSServer(newAPI(w.pool, nil, fiscalhandler.New(in.svc).Routes))
	t.Cleanup(srv.Close)
	return srv
}
