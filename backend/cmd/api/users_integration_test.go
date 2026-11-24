//go:build integration

package main

import (
	"context"
	"net/http"
	"testing"
)

type userDetail struct {
	ID                 string  `json:"id"`
	Role               string  `json:"role"`
	PointOfSaleID      *string `json:"point_of_sale_id"`
	FirstName          *string `json:"first_name"`
	LastName           *string `json:"last_name"`
	DNI                *string `json:"dni"`
	Phone              *string `json:"phone"`
	Status             string  `json:"status"`
	DeactivatedAt      *string `json:"deactivated_at"`
	HasOpenCashSession bool    `json:"has_open_cash_session"`
}

func (w *world) userID(email string) string {
	w.t.Helper()
	var id string
	if err := w.pool.QueryRow(context.Background(), `SELECT id::text FROM users WHERE email = $1`, email).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return id
}

func (w *world) user(c *http.Client, id string) userDetail {
	w.t.Helper()
	var u userDetail
	w.expect(w.do(c, http.MethodGet, w.path("users/"+id), nil), http.StatusOK).decode(w.t, &u)
	return u
}

func profile(first, last, dni, phone string) map[string]any {
	return map[string]any{"first_name": first, "last_name": last, "dni": dni, "phone": phone}
}

func TestOwnerEditsAndDeactivatesAWorker(t *testing.T) {
	w := newWorld(t)
	owner, admin, b1 := w.signIn("owner@sales.test"), w.signIn("admin@sales.test"), w.signIn("b1@sales.test")
	a1 := w.signIn("a1@sales.test")
	a1ID, a2ID := w.userID("a1@sales.test"), w.userID("a2@sales.test")

	w.expect(w.do(owner, http.MethodPatch, w.path("users/"+a1ID), profile("Ana", "Quispe", "12345678", "987654321")), http.StatusOK)
	if u := w.user(owner, a1ID); u.FirstName == nil || *u.FirstName != "Ana" || *u.LastName != "Quispe" || *u.DNI != "12345678" ||
		*u.Phone != "987654321" || u.Status != "active" || u.HasOpenCashSession {
		t.Fatalf("edited worker: %+v", u)
	}
	expectError(t, w.expect(w.do(owner, http.MethodPatch, w.path("users/"+a2ID), profile("Luis", "Rojas", "12345678", "987654322")),
		http.StatusConflict), "dni_taken")
	expectError(t, w.expect(w.do(owner, http.MethodPatch, w.path("users/"+a2ID), profile("Luis", "Rojas", "1234567", "987654322")),
		http.StatusUnprocessableEntity), "dni")
	var atA []userDetail
	w.expect(w.do(owner, http.MethodGet, w.path("users?point_of_sale_id="+w.posA.String()), nil), http.StatusOK).decode(t, &atA)
	if len(atA) != 2 {
		t.Fatalf("workers of point A: %+v", atA)
	}

	var off userDetail
	w.expect(w.do(owner, http.MethodPost, w.path("users/"+a1ID+"/deactivate"), nil), http.StatusOK).decode(t, &off)
	if off.Status != "inactive" || off.DeactivatedAt == nil {
		t.Fatalf("deactivated worker: %+v", off)
	}
	if n := w.count(`SELECT count(*) FROM sessions WHERE user_id = $1 AND revoked_at IS NULL`, a1ID); n != 0 {
		t.Fatalf("a deactivated worker kept %d sessions", n) // revoked, not just suspended while inactive
	}
	w.expect(w.do(a1, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
	expectError(t, w.expect(w.do(w.srv.Client(), http.MethodPost, "/v1/auth/sign-in",
		map[string]string{"email": "a1@sales.test", "password": password}), http.StatusUnauthorized), "invalid_credentials")
	w.expect(w.do(owner, http.MethodPost, w.path("users/"+a1ID+"/reactivate"), nil), http.StatusOK)
	w.signIn("a1@sales.test")

	w.expect(w.do(admin, http.MethodPost, w.path("owners"), map[string]any{"email": "owner2@sales.test", "password": password}), http.StatusCreated)
	owner2ID := w.userID("owner2@sales.test")
	w.expect(w.do(owner, http.MethodPatch, w.path("users/"+owner2ID), profile("Eva", "Paz", "87654321", "987654323")), http.StatusForbidden)
	w.expect(w.do(owner, http.MethodPost, w.path("users/"+owner2ID+"/deactivate"), nil), http.StatusForbidden)
	w.expect(w.do(admin, http.MethodPost, w.path("users/"+owner2ID+"/deactivate"), nil), http.StatusOK)
	w.expect(w.do(b1, http.MethodGet, w.path("users"), nil), http.StatusForbidden)
	w.expect(w.do(b1, http.MethodGet, w.path("users/"+a1ID), nil), http.StatusForbidden)

	for action, want := range map[string]int{"user.updated": 1, "user.deactivated": 2, "user.reactivated": 1} {
		if n := w.count(`SELECT count(*) FROM audit_events WHERE action = $1`, action); n != want {
			t.Fatalf("%s audits = %d, want %d", action, n, want)
		}
	}
}

func TestWorkerKeepsItsPointWhileItHasAnOpenRegister(t *testing.T) {
	w := newWorld(t)
	owner, a1 := w.signIn("owner@sales.test"), w.signIn("a1@sales.test")
	a1ID, posB := w.userID("a1@sales.test"), w.pointB()
	w.openDay(a1)
	var s session
	w.expect(w.openRegister(a1, 0), http.StatusCreated).decode(t, &s)
	toB := map[string]any{"point_of_sale_id": posB}

	expectError(t, w.expect(w.do(owner, http.MethodPatch, w.path("users/"+a1ID), toB), http.StatusConflict), "cash_session_open")
	if u := w.user(owner, a1ID); !u.HasOpenCashSession || u.PointOfSaleID == nil || *u.PointOfSaleID != w.posA.String() {
		t.Fatalf("worker with an open register: %+v", u)
	}
	w.expect(w.closeSession(a1, s.ID, 0), http.StatusOK)
	w.expect(w.do(owner, http.MethodPatch, w.path("users/"+a1ID), toB), http.StatusOK)
	if u := w.user(owner, a1ID); u.HasOpenCashSession || u.PointOfSaleID == nil || *u.PointOfSaleID != posB {
		t.Fatalf("worker moved to point B: %+v", u)
	}
	expectError(t, w.expect(w.do(owner, http.MethodPatch, w.path("users/"+w.userID("owner@sales.test")), toB),
		http.StatusForbidden), "forbidden") // owners act on workers only
}

func TestOnlyTheAdminChangesLegalNameAndTaxID(t *testing.T) {
	w := newWorld(t)
	owner, admin := w.signIn("owner@sales.test"), w.signIn("admin@sales.test")
	org := "/v1/organizations/" + w.org.String()
	var got struct {
		LegalName     string  `json:"legal_name"`
		TaxID         *string `json:"tax_id"`
		FiscalAddress *string `json:"fiscal_address"`
		Ubigeo        *string `json:"ubigeo"`
	}

	w.expect(w.do(owner, http.MethodPatch, org, map[string]any{
		"trade_name": "Sur Express", "fiscal_address": "Av. Grau 123", "department": "Lima", "province": "Lima",
		"district": "Lima", "ubigeo": "150101", "phone": "014567890", "contact_email": "contacto@sur.pe",
	}), http.StatusOK).decode(t, &got)
	if got.FiscalAddress == nil || *got.FiscalAddress != "Av. Grau 123" || got.Ubigeo == nil || *got.Ubigeo != "150101" {
		t.Fatalf("owner's profile edit: %+v", got)
	}
	w.expect(w.do(owner, http.MethodPatch, org, map[string]any{"legal_name": "Expreso Sur"}), http.StatusOK) // unchanged
	w.expect(w.do(owner, http.MethodPatch, org, map[string]any{"legal_name": "Otra Empresa"}), http.StatusForbidden)
	w.expect(w.do(owner, http.MethodPatch, org, map[string]any{"tax_id": "20123456789"}), http.StatusForbidden)
	expectError(t, w.expect(w.do(owner, http.MethodPatch, org, map[string]any{"ubigeo": "15010"}), http.StatusUnprocessableEntity), "ubigeo")

	w.expect(w.do(admin, http.MethodPatch, org, map[string]any{"legal_name": "Expreso Sur SAC", "tax_id": "20123456789"}),
		http.StatusOK).decode(t, &got)
	if got.LegalName != "Expreso Sur SAC" || got.TaxID == nil || *got.TaxID != "20123456789" {
		t.Fatalf("admin's edit: %+v", got)
	}
	if n := w.count(`SELECT count(*) FROM audit_events WHERE action = 'organization.updated'
		AND before->>'legal_name' = 'Expreso Sur' AND after->>'legal_name' = 'Expreso Sur SAC'`); n != 1 {
		t.Fatalf("legal name change audited %d times with before and after, want 1", n)
	}
}

func TestAdminCreatesAnOwner(t *testing.T) {
	w := newWorld(t)
	owner, admin := w.signIn("owner@sales.test"), w.signIn("admin@sales.test")
	body := map[string]any{"email": "owner2@sales.test", "password": password,
		"first_name": "Eva", "last_name": "Paz", "dni": "87654321", "phone": "987654323"}

	w.expect(w.do(owner, http.MethodPost, w.path("owners"), body), http.StatusForbidden)
	var u userDetail
	w.expect(w.do(admin, http.MethodPost, w.path("owners"), body), http.StatusCreated).decode(t, &u)
	if u.Role != "owner" || u.PointOfSaleID != nil || u.DNI == nil || *u.DNI != "87654321" || u.Status != "active" {
		t.Fatalf("new owner: %+v", u)
	}
	w.signIn("owner2@sales.test")
}
