//go:build integration

package handler_test

import (
	"net/http"
	"testing"
)

func TestReauthenticateStampsTheSessionAndAudits(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)

	e.expect(e.do(admin, http.MethodPost, "/v1/auth/reauthenticate", map[string]string{"password": password}), http.StatusNoContent)
	if n := e.count(`SELECT count(*) FROM sessions WHERE reauthenticated_at IS NOT NULL`); n != 1 {
		t.Fatalf("reauthenticated sessions = %d, want 1", n)
	}

	res := e.expect(e.do(admin, http.MethodPost, "/v1/auth/reauthenticate", map[string]string{"password": "not-the-password"}), http.StatusForbidden)
	if res.body != `{"error":"invalid_password"}`+"\n" {
		t.Fatalf("body = %q", res.body)
	}
	e.expect(e.do(admin, http.MethodGet, "/v1/me", nil), http.StatusOK) // a wrong password keeps the session
	for action, want := range map[string]int{"session.reauthenticated": 1, "session.reauthentication_failed": 1} {
		if n := e.count(`SELECT count(*) FROM audit_events WHERE action = $1 AND resource_type = 'session'`, action); n != want {
			t.Fatalf("%s audits = %d, want %d", action, n, want)
		}
	}
}

func TestFiveFailedReauthenticationsRevokeTheSession(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)
	for range 4 {
		e.expect(e.do(admin, http.MethodPost, "/v1/auth/reauthenticate", map[string]string{"password": "wrong-password"}), http.StatusForbidden)
	}
	e.expect(e.do(admin, http.MethodGet, "/v1/me", nil), http.StatusOK)
	e.expect(e.do(admin, http.MethodPost, "/v1/auth/reauthenticate", map[string]string{"password": "wrong-password"}), http.StatusForbidden)
	e.expect(e.do(admin, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
}
