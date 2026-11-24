//go:build integration

package main

import (
	"net/http"
	"sync"
	"testing"

	"github.com/google/uuid"
)

type closedSession struct {
	ID               string `json:"id"`
	Status           string `json:"status"`
	OpeningAmount    int64  `json:"opening_amount"`
	ExpectedAmount   *int64 `json:"expected_amount"`
	DeclaredAmount   *int64 `json:"declared_amount"`
	DifferenceAmount *int64 `json:"difference_amount"`
}

func (w *world) closeSession(c *http.Client, sessionID string, declared int64) response {
	w.t.Helper()
	return w.do(c, http.MethodPost, w.path("cash-sessions/"+sessionID+"/close"), map[string]any{"declared_amount": declared, "password": password})
}

func TestCloseSessionPersistsExpectedDeclaredAndDifference(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1) // opening S/ 50.00
	w.expect(w.sell(a1, uuid.NewString(), s.ID, 2), http.StatusCreated)

	var closed closedSession
	w.expect(w.closeSession(a1, s.ID, 13500), http.StatusOK).decode(t, &closed)
	if closed.Status != "closed" || *closed.ExpectedAmount != 14000 || *closed.DeclaredAmount != 13500 || *closed.DifferenceAmount != -500 {
		t.Fatalf("unexpected close: %+v (expected=%v declared=%v difference=%v)", closed,
			*closed.ExpectedAmount, *closed.DeclaredAmount, *closed.DifferenceAmount)
	}
	checks := map[string]int{
		`SELECT count(*) FROM cash_sessions WHERE status = 'closed' AND expected_amount = 14000 AND difference_amount = -500`: 1,
		`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed' AND payload->>'difference_amount' = '-500'`:    1,
		`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed' AND payload->>'sales_count' = '1'`:             1,
		`SELECT count(*) FROM audit_events WHERE action = 'cash_session.closed'`:                                              1,
		`SELECT count(*) FROM sales WHERE total_amount = 9000`:                                                                1, // sales untouched
	}
	for sql, want := range checks {
		if got := w.count(sql); got != want {
			t.Fatalf("%s = %d, want %d", sql, got, want)
		}
	}
}

func TestClosedSessionRejectsNewSaleAndSecondClose(t *testing.T) {
	w := newWorld(t)
	a1, a2 := w.signIn("a1@sales.test"), w.signIn("a2@sales.test")
	s := w.openSession(a1)

	w.expect(w.closeSession(a2, s.ID, 5000), http.StatusForbidden) // only its opener closes it
	w.expect(w.closeSession(a1, s.ID, -1), http.StatusUnprocessableEntity)
	w.expect(w.closeSession(a1, s.ID, 5000), http.StatusOK)

	expectError(t, w.expect(w.sell(a1, uuid.NewString(), s.ID, 1), http.StatusConflict), "cash_session_closed")
	expectError(t, w.expect(w.closeSession(a1, s.ID, 5000), http.StatusConflict), "cash_session_closed")
	w.expect(w.do(a1, http.MethodGet, w.path("cash-sessions/current"), nil), http.StatusNotFound)
	w.openSession(a1) // the register can be opened again
	if n := w.count(`SELECT count(*) FROM sales`) + w.count(`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed'`); n != 1 {
		t.Fatalf("want no sale and one close event, got %d rows", n)
	}
}

// A sale racing the close either lands before it (and is counted) or is
// rejected: expected cash always equals opening plus the session's movements.
func TestCloseWaitsForInFlightSales(t *testing.T) {
	w := newWorld(t)
	w.exec(`UPDATE departures SET capacity = 100`)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)

	var wg sync.WaitGroup
	for i := range 30 {
		if i == 15 {
			wg.Go(func() { w.expect(w.closeSession(a1, s.ID, 0), http.StatusOK) })
		}
		wg.Go(func() { w.sell(a1, uuid.NewString(), s.ID, 1) })
	}
	wg.Wait()

	if n := w.count(`SELECT count(*) FROM cash_sessions s WHERE expected_amount =
		opening_amount + (SELECT coalesce(sum(amount), 0) FROM cash_movements m WHERE m.cash_session_id = s.id)`); n != 1 {
		t.Fatalf("expected cash does not match the session's movements")
	}
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed'
		AND (payload->>'sales_count')::int = (SELECT count(*) FROM sales)`); n != 1 {
		t.Fatalf("closing snapshot does not count every sale of the session")
	}
}
