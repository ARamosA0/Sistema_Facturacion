//go:build integration

package main

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

type businessDay struct {
	ID            string `json:"id"`
	PointOfSaleID string `json:"point_of_sale_id"`
	Status        string `json:"status"`
}

type shiftClose struct {
	CashSessionID    string `json:"cash_session_id"`
	ExpectedAmount   int64  `json:"expected_amount"`
	DifferenceAmount int64  `json:"difference_amount"`
}

type dayClose struct {
	BusinessDayID    string       `json:"business_day_id"`
	Shifts           []shiftClose `json:"shifts"`
	CashSalesAmount  int64        `json:"cash_sales_amount"`
	ExpectedAmount   int64        `json:"expected_amount"`
	DeclaredAmount   int64        `json:"declared_amount"`
	DifferenceAmount int64        `json:"difference_amount"`
	SalesCount       int          `json:"sales_count"`
	PassengerCount   int          `json:"passenger_count"`
}

func (w *world) openDay(c *http.Client) businessDay {
	w.t.Helper()
	var d businessDay
	w.expect(w.do(c, http.MethodPost, w.path("business-days"), nil), http.StatusCreated).decode(w.t, &d)
	return d
}

func (w *world) closeDay(c *http.Client, dayID string) response {
	w.t.Helper()
	return w.do(c, http.MethodPost, w.path("business-days/"+dayID+"/close"), map[string]any{"password": password})
}

func (w *world) openRegister(c *http.Client, amount int64) response {
	w.t.Helper()
	return w.do(c, http.MethodPost, w.path("cash-sessions"), map[string]any{"opening_amount": amount})
}

func TestBusinessDayGatesRegistersAndClosesWithZ(t *testing.T) {
	w := newWorld(t)
	a1, a2, b1, owner := w.signIn("a1@sales.test"), w.signIn("a2@sales.test"), w.signIn("b1@sales.test"), w.signIn("owner@sales.test")

	expectError(t, w.expect(w.openRegister(a1, 5000), http.StatusConflict), "business_day_not_open")
	day := w.openDay(a1)
	expectError(t, w.expect(w.do(a2, http.MethodPost, w.path("business-days"), nil), http.StatusConflict), "business_day_open")
	w.expect(w.do(owner, http.MethodPost, w.path("business-days"), nil), http.StatusForbidden)
	var current businessDay
	w.expect(w.do(a2, http.MethodGet, w.path("business-days/current"), nil), http.StatusOK).decode(t, &current)
	if current.ID != day.ID || current.Status != "open" || current.PointOfSaleID != w.posA.String() {
		t.Fatalf("current day = %+v, want %s open at point A", current, day.ID)
	}

	// Shift 1 sells two seats and counts S/ 5.00 short.
	var s1, s2 session
	w.expect(w.openRegister(a1, 5000), http.StatusCreated).decode(t, &s1)
	w.expect(w.sell(a1, uuid.NewString(), s1.ID, 2), http.StatusCreated)
	expectError(t, w.expect(w.closeDay(a1, day.ID), http.StatusConflict), "cash_session_open")
	w.expect(w.closeDay(b1, day.ID), http.StatusForbidden) // another agency's day
	w.expect(w.closeSession(a1, s1.ID, 13500), http.StatusOK)
	// Shift 2 opens a new register in the same day and squares.
	w.expect(w.openRegister(a2, 0), http.StatusCreated).decode(t, &s2)
	w.expect(w.sell(a2, uuid.NewString(), s2.ID, 1), http.StatusCreated)
	w.expect(w.closeSession(a2, s2.ID, 4500), http.StatusOK)

	var z dayClose
	w.expect(w.closeDay(a2, day.ID), http.StatusOK).decode(t, &z)
	if z.BusinessDayID != day.ID || len(z.Shifts) != 2 || z.Shifts[0].CashSessionID != s1.ID || z.Shifts[1].CashSessionID != s2.ID ||
		z.Shifts[0].DifferenceAmount != -500 || z.Shifts[1].ExpectedAmount != 4500 ||
		z.CashSalesAmount != 13500 || z.ExpectedAmount != 18500 || z.DeclaredAmount != 18000 || z.DifferenceAmount != -500 ||
		z.SalesCount != 2 || z.PassengerCount != 3 {
		t.Fatalf("unexpected Z: %+v", z)
	}
	expectError(t, w.expect(w.closeDay(a2, day.ID), http.StatusConflict), "business_day_closed")
	expectError(t, w.expect(w.openRegister(a1, 0), http.StatusConflict), "business_day_not_open")
	w.expect(w.do(a1, http.MethodGet, w.path("business-days/current"), nil), http.StatusNotFound)

	checks := map[string]int{
		`SELECT count(*) FROM outbox_events WHERE name = 'business_day_closed' AND json_array_length(payload->'shifts') = 2`:       1,
		`SELECT count(*) FROM outbox_events WHERE name = 'sale_confirmed' AND payload->>'business_day_id' = '` + day.ID + `'`:      2,
		`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed' AND payload->>'business_day_id' = '` + day.ID + `'`: 2,
		`SELECT count(*) FROM cash_sessions WHERE business_day_id = '` + day.ID + `'`:                                              2,
		`SELECT count(*) FROM audit_events WHERE action = 'business_day.opened'`:                                                   1,
		`SELECT count(*) FROM audit_events WHERE action = 'business_day.closed'`:                                                   1,
	}
	for sql, want := range checks {
		if got := w.count(sql); got != want {
			t.Fatalf("%s = %d, want %d", sql, got, want)
		}
	}

	// A day without shifts is valid: its Z is all zeros.
	empty := w.openDay(a1)
	res := w.expect(w.closeDay(a1, empty.ID), http.StatusOK)
	var zero dayClose
	res.decode(t, &zero)
	if !strings.Contains(res.body, `"shifts":[]`) || zero.ExpectedAmount != 0 || zero.SalesCount != 0 {
		t.Fatalf("empty Z: %s", res.body)
	}
}

// The Z waits for a register opening in flight (and finds it open), or the
// opening waits for the Z (and finds the day closed): never both succeed.
func TestZRacingARegisterOpeningNeverLeavesARegisterInAClosedDay(t *testing.T) {
	w := newWorld(t)
	a1, a2 := w.signIn("a1@sales.test"), w.signIn("a2@sales.test")
	for range 20 {
		day := w.openDay(a1)
		var opened, z response
		var wg sync.WaitGroup
		wg.Go(func() { opened = w.openRegister(a1, 0) })
		wg.Go(func() { z = w.closeDay(a2, day.ID) })
		wg.Wait()
		switch {
		case opened.status == http.StatusCreated && z.status == http.StatusConflict:
			expectError(t, z, "cash_session_open")
			var s session
			opened.decode(t, &s)
			w.expect(w.closeSession(a1, s.ID, 0), http.StatusOK)
			w.expect(w.closeDay(a2, day.ID), http.StatusOK)
		case z.status == http.StatusOK && opened.status == http.StatusConflict:
			expectError(t, opened, "business_day_not_open")
		default:
			t.Fatalf("register %d %s; Z %d %s", opened.status, opened.body, z.status, z.body)
		}
	}
	if n := w.count(`SELECT count(*) FROM cash_sessions s JOIN business_days d ON d.id = s.business_day_id
		WHERE s.status = 'open' AND d.status = 'closed'`); n != 0 {
		t.Fatalf("%d registers open in a closed day", n)
	}
}

// Registers opened before business days existed belong to no day: they may
// still be counted and closed, but a sale there would count in no day.
func TestRegisterWithoutBusinessDayClosesButCannotSell(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	var id string
	if err := w.pool.QueryRow(context.Background(), `
		INSERT INTO cash_sessions (organization_id, point_of_sale_id, opened_by, opening_amount)
		SELECT $1, $2, id, 0 FROM users WHERE email = 'a1@sales.test' RETURNING id::text`, w.org, w.posA).Scan(&id); err != nil {
		t.Fatal(err)
	}

	expectError(t, w.expect(w.sell(a1, uuid.NewString(), id, 1), http.StatusConflict), "business_day_not_open")
	if n := w.count(`SELECT (SELECT count(*) FROM sales) + (SELECT count(*) FROM capacity_reservations)`); n != 0 || w.soldCount() != 0 {
		t.Fatalf("a rejected sale left %d rows and sold_count=%d", n, w.soldCount())
	}
	w.expect(w.closeSession(a1, id, 0), http.StatusOK)
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed' AND payload::jsonb->'business_day_id' = 'null'::jsonb`); n != 1 {
		t.Fatalf("the close event of a register without day must carry business_day_id null")
	}
}
