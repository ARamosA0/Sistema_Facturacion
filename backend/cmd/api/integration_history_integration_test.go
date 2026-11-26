//go:build integration

package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// peruDay is the calendar day in Peru the histories are listed by.
func peruDay(t time.Time) string {
	return t.In(time.FixedZone("America/Lima", -5*60*60)).Format(time.DateOnly)
}

func TestOwnerListsTheDaysDocuments(t *testing.T) {
	w := newWorld(t)
	in := w.withIssuers(script{name: "sunat", submit: acceptAll, lookup: notThere}, script{name: "pse", submit: acceptAll, lookup: notThere})
	w.srv = newTestServer(t, w, in)
	a1, owner := w.signIn("a1@sales.test"), w.signIn("owner@sales.test")
	in.sellBoleta(a1, w.openSession(a1).ID, "k1")
	day := func(d string) string { return w.path("fiscal-documents?date=" + d) }

	r := w.expect(w.do(owner, http.MethodGet, day(peruDay(time.Now())), nil), http.StatusOK)
	for _, want := range []string{`"series":"B001"`, `"number":1`, `"customer_document":"12345678"`, `"status":"pending_issue"`} {
		if !strings.Contains(r.body, want) {
			t.Errorf("today's documents lack %s: %s", want, r.body)
		}
	}
	if r := w.expect(w.do(owner, http.MethodGet, day(peruDay(time.Now().AddDate(0, 0, -1))), nil), http.StatusOK); strings.TrimSpace(r.body) != "[]" {
		t.Fatalf("yesterday's documents = %s, want []", r.body)
	}
	w.expect(w.do(owner, http.MethodGet, day("26-11-2026"), nil), http.StatusUnprocessableEntity)
	w.expect(w.do(owner, http.MethodGet, w.path("fiscal-documents"), nil), http.StatusUnprocessableEntity)
	w.expect(w.do(a1, http.MethodGet, day(peruDay(time.Now())), nil), http.StatusForbidden)
}

func TestOwnerListsTheDaysYapePlinCharges(t *testing.T) {
	w := newWorld(t)
	w.withPayments()
	a1, sale := w.pendingDigitalSale()
	o := w.startPayment(a1, sale.ID, http.StatusCreated)
	w.notify(o, signingKey, paid(o, "evt-1"))
	owner := w.signIn("owner@sales.test")
	day := func(d string) string { return w.path("passenger-payment-orders?date=" + d) }

	r := w.expect(w.do(owner, http.MethodGet, day(peruDay(time.Now())), nil), http.StatusOK)
	for _, want := range []string{`"id":"` + o.ID, `"sale_id":"` + sale.ID, `"provider_reference":"` + o.ProviderRef, `"status":"paid"`, `"paid_at":"`} {
		if !strings.Contains(r.body, want) {
			t.Errorf("today's charges lack %s: %s", want, r.body)
		}
	}
	if r := w.expect(w.do(owner, http.MethodGet, day(peruDay(time.Now().AddDate(0, 0, 1))), nil), http.StatusOK); strings.TrimSpace(r.body) != "[]" {
		t.Fatalf("tomorrow's charges = %s, want []", r.body)
	}
	w.expect(w.do(owner, http.MethodGet, day("hoy"), nil), http.StatusUnprocessableEntity)
	w.expect(w.do(a1, http.MethodGet, day(peruDay(time.Now())), nil), http.StatusForbidden)
}
