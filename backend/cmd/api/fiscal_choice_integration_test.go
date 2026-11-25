//go:build integration

package main

import (
	"context"
	"net/http"
	"testing"
)

type fiscalSale struct {
	ID               string  `json:"id"`
	FiscalKind       *string `json:"fiscal_kind"`
	CustomerDocument *string `json:"customer_document"`
	CustomerName     *string `json:"customer_name"`
}

// sellWith records a one-seat cash sale carrying the given fiscal choice (nil: none).
func (w *world) sellWith(c *http.Client, key, sessionID string, choice map[string]any) response {
	w.t.Helper()
	body := map[string]any{"cash_session_id": sessionID, "departure_id": w.departure, "passenger_count": 1}
	if choice != nil {
		body["fiscal_issue_choice"] = choice
	}
	return w.do(c, http.MethodPost, w.path("sales"), body, "Idempotency-Key", key)
}

func (w *world) setIssuance(c *http.Client, pointOfSaleID any, enabled bool, status int) {
	w.t.Helper()
	w.expect(w.do(c, http.MethodPut, w.path("fiscal-settings"), map[string]any{"point_of_sale_id": pointOfSaleID, "issue_enabled": enabled}), status)
}

func boleta(dni string) map[string]any {
	return map[string]any{"kind": "boleta", "customer_document": dni}
}

func factura(ruc, name string) map[string]any {
	return map[string]any{"kind": "factura", "customer_document": ruc, "customer_name": name}
}

func TestSalesCarryAFiscalChoiceOnlyWhenTheOwnerEnablesIssuance(t *testing.T) {
	w := newWorld(t)
	owner, a1 := w.signIn("owner@sales.test"), w.signIn("a1@sales.test")
	s := w.openSession(a1)

	expectError(t, w.expect(w.sellWith(a1, "k1", s.ID, boleta("12345678")), http.StatusUnprocessableEntity), "fiscal_issue_choice")
	w.expect(w.sellWith(a1, "k2", s.ID, nil), http.StatusCreated) // issuance off: no choice

	w.setIssuance(owner, nil, true, http.StatusOK)
	expectError(t, w.expect(w.sellWith(a1, "k3", s.ID, nil), http.StatusUnprocessableEntity), "fiscal_issue_choice")
	var sale fiscalSale
	w.expect(w.sellWith(a1, "k4", s.ID, boleta("12345678")), http.StatusCreated).decode(t, &sale)
	if sale.FiscalKind == nil || *sale.FiscalKind != "boleta" || sale.CustomerDocument == nil || *sale.CustomerDocument != "12345678" {
		t.Fatalf("sale = %+v", sale)
	}
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'sale_confirmed'
		AND payload->'fiscal_issue_choice'->>'kind' = 'boleta' AND payload->'fiscal_issue_choice'->>'customer_document' = '12345678'`); n != 1 {
		t.Fatal("sale_confirmed does not carry the fiscal choice")
	}
	if n := w.count(`SELECT count(*) FROM audit_events WHERE action = 'fiscal_settings.updated'`); n != 1 {
		t.Fatal("changing the setting is not audited")
	}
}

func TestBoletaNeedsADNIAndFacturaARUCAndALegalName(t *testing.T) {
	w := newWorld(t)
	owner, a1 := w.signIn("owner@sales.test"), w.signIn("a1@sales.test")
	w.setIssuance(owner, nil, true, http.StatusOK)
	s := w.openSession(a1)

	for name, c := range map[string]struct {
		choice map[string]any
		field  string
	}{
		"boleta without DNI":    {map[string]any{"kind": "boleta"}, "customer_document"},
		"boleta, short DNI":     {boleta("1234567"), "customer_document"},
		"factura, short RUC":    {factura("2012345678", "Expreso Sur SAC"), "customer_document"},
		"factura without name":  {factura("20123456789", "  "), "customer_name"},
		"another document kind": {map[string]any{"kind": "ticket", "customer_document": "12345678"}, "fiscal_kind"},
	} {
		r := w.expect(w.sellWith(a1, "k-"+name, s.ID, c.choice), http.StatusUnprocessableEntity)
		expectError(t, r, c.field)
	}
	var sale fiscalSale
	w.expect(w.sellWith(a1, "k-ok", s.ID, factura("20123456789", " Expreso Sur SAC ")), http.StatusCreated).decode(t, &sale)
	if *sale.FiscalKind != "factura" || *sale.CustomerName != "Expreso Sur SAC" {
		t.Fatalf("factura sale = %+v", sale)
	}
	// The choice is a snapshot of the sale: the database refuses to change it.
	if _, err := w.pool.Exec(context.Background(), `UPDATE sales SET customer_document = '20999999999' WHERE id = $1`, sale.ID); err == nil {
		t.Fatal("the sale's fiscal choice changed after the sale")
	}
}

func TestAPointOfSaleOverridesTheOrganizationsIssuance(t *testing.T) {
	w := newWorld(t)
	owner, a1, b1 := w.signIn("owner@sales.test"), w.signIn("a1@sales.test"), w.signIn("b1@sales.test")
	w.setIssuance(owner, nil, true, http.StatusOK)
	w.setIssuance(owner, w.posA, false, http.StatusOK) // agency A does not issue

	effective := func(c *http.Client) bool {
		var e struct {
			IssueEnabled bool `json:"issue_enabled"`
		}
		w.expect(w.do(c, http.MethodGet, w.path("fiscal-settings/effective"), nil), http.StatusOK).decode(t, &e)
		return e.IssueEnabled
	}
	if effective(a1) || !effective(b1) {
		t.Fatalf("effective issuance: agency A %v, agency B %v; want false, true", effective(a1), effective(b1))
	}
	w.expect(w.sellWith(a1, "k-a", w.openSession(a1).ID, nil), http.StatusCreated)
	expectError(t, w.expect(w.sellWith(b1, "k-b", w.openSession(b1).ID, nil), http.StatusUnprocessableEntity), "fiscal_issue_choice")
}

func TestOnlyTheOwnerChangesIssuance(t *testing.T) {
	w := newWorld(t)
	w.setIssuance(w.signIn("a1@sales.test"), nil, true, http.StatusForbidden)
	w.setIssuance(w.signIn("admin@sales.test"), nil, true, http.StatusForbidden)
	if n := w.count(`SELECT count(*) FROM fiscal_settings`); n != 0 {
		t.Fatalf("settings = %d, want none", n)
	}
}
