//go:build integration

package main

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestClosingRequiresThePassword(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	day := w.openDay(a1)
	var s session
	w.expect(w.openRegister(a1, 0), http.StatusCreated).decode(t, &s)
	closeX := func(body map[string]any) response {
		return w.do(a1, http.MethodPost, w.path("cash-sessions/"+s.ID+"/close"), body)
	}

	expectError(t, w.expect(closeX(map[string]any{"declared_amount": 0, "password": "wrong-password"}), http.StatusForbidden), "invalid_password")
	expectError(t, w.expect(closeX(map[string]any{"declared_amount": 0}), http.StatusUnprocessableEntity), "password")
	if n := w.count(`SELECT count(*) FROM cash_sessions WHERE status = 'open'`); n != 1 {
		t.Fatalf("open registers = %d, want 1", n)
	}
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed'`); n != 0 {
		t.Fatalf("a refused X published %d closes", n)
	}
	w.expect(w.do(a1, http.MethodGet, "/v1/me", nil), http.StatusOK) // the session survives
	w.expect(w.closeSession(a1, s.ID, 0), http.StatusOK)

	expectError(t, w.expect(w.do(a1, http.MethodPost, w.path("business-days/"+day.ID+"/close"),
		map[string]any{"password": "wrong-password"}), http.StatusForbidden), "invalid_password")
	expectError(t, w.expect(w.do(a1, http.MethodPost, w.path("business-days/"+day.ID+"/close"), map[string]any{}),
		http.StatusUnprocessableEntity), "password")
	w.expect(w.do(a1, http.MethodGet, w.path("business-days/current"), nil), http.StatusOK) // still open
}

func TestOwnerClosesAnAbandonedRegister(t *testing.T) {
	w := newWorld(t)
	a1, a2, owner, admin := w.signIn("a1@sales.test"), w.signIn("a2@sales.test"), w.signIn("owner@sales.test"), w.signIn("admin@sales.test")
	day := w.openDay(a1)
	var s session
	w.expect(w.openRegister(a1, 0), http.StatusCreated).decode(t, &s)
	w.expect(w.sell(a1, uuid.NewString(), s.ID, 3), http.StatusCreated)

	w.expect(w.closeSession(admin, s.ID, 13500), http.StatusForbidden)
	w.expect(w.closeSession(owner, s.ID, 13500), http.StatusOK)
	byOwner := map[string]string{
		"register": `SELECT count(*) FROM cash_sessions s JOIN users u ON u.id = s.closed_by WHERE s.id = $1 AND u.email = 'owner@sales.test'`,
		"event": `SELECT count(*) FROM outbox_events e JOIN users u ON u.id::text = e.payload->>'closed_by'
			WHERE e.name = 'cash_session_closed' AND e.aggregate_id = $1 AND u.email = 'owner@sales.test'`,
		"audit": `SELECT count(*) FROM audit_events a JOIN users u ON u.id = a.actor_user_id
			WHERE a.action = 'cash_session.closed' AND a.resource_id = $1::text AND u.email = 'owner@sales.test'`,
	}
	for what, sql := range byOwner {
		if n := w.count(sql, s.ID); n != 1 {
			t.Fatalf("%s closed by the owner = %d, want 1", what, n)
		}
	}
	expectError(t, w.expect(w.closeSession(a1, s.ID, 13500), http.StatusConflict), "cash_session_closed")
	w.expect(w.closeDay(owner, day.ID), http.StatusForbidden) // the Z stays with the point's workers
	w.expect(w.closeDay(a2, day.ID), http.StatusOK)
}

func TestOpeningARegisterPublishesItsOpening(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	day := w.openDay(a1)
	var s session
	w.expect(w.openRegister(a1, 5000), http.StatusCreated).decode(t, &s)
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_opened' AND aggregate_id = $1
		AND payload->>'business_day_id' = $2 AND (payload->>'opening_amount')::bigint = 5000`, s.ID, day.ID); n != 1 {
		t.Fatalf("cash_session_opened events = %d, want 1", n)
	}
}
