//go:build integration

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	neturl "net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/handler"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db/dbtest"
)

const (
	adminEmail = "admin@platform.test"
	password   = "a-long-enough-password"
	cookieName = "sf_session"
)

type env struct {
	t    *testing.T
	pool *pgxpool.Pool
	srv  *httptest.Server
}

func newEnv(t *testing.T) *env {
	t.Helper()
	url := dbtest.EmptyDatabase(t)
	if err := db.Migrate(url); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := db.Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)

	svc := service.New(pool)
	if _, err := svc.CreateAdmin(context.Background(), adminEmail, password); err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Route("/v1", handler.New(svc).Routes)
	srv := httptest.NewTLSServer(r)
	t.Cleanup(srv.Close)
	return &env{t: t, pool: pool, srv: srv}
}

func (e *env) newClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Transport: e.srv.Client().Transport, Jar: jar}
}

type response struct {
	status int
	header http.Header
	body   string
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.body), v); err != nil {
		t.Fatalf("decode %q: %v", r.body, err)
	}
}

func (e *env) do(c *http.Client, method, path string, body any) response {
	e.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return response{status: resp.StatusCode, header: resp.Header, body: string(b)}
}

func (e *env) expect(r response, status int) response {
	e.t.Helper()
	if r.status != status {
		e.t.Fatalf("status = %d, want %d; body=%s", r.status, status, r.body)
	}
	return r
}

func (e *env) signIn(email string) *http.Client {
	e.t.Helper()
	c := e.newClient()
	e.expect(e.do(c, http.MethodPost, "/v1/auth/sign-in", map[string]string{"email": email, "password": password}), http.StatusOK)
	return c
}

type created struct {
	ID string `json:"id"`
}

type tenant struct {
	orgID, posID string
	owner        *http.Client
}

// seedTenant creates, through the API, an organization with an owner and one point of sale.
func (e *env) seedTenant(admin *http.Client, name string) tenant {
	e.t.Helper()
	var org struct {
		Organization created `json:"organization"`
	}
	e.expect(e.do(admin, http.MethodPost, "/v1/organizations", map[string]any{
		"legal_name": name,
		"owner":      map[string]string{"email": "owner@" + name + ".test", "password": password},
	}), http.StatusCreated).decode(e.t, &org)
	owner := e.signIn("owner@" + name + ".test")
	var pos created
	e.expect(e.do(owner, http.MethodPost, "/v1/organizations/"+org.Organization.ID+"/points-of-sale",
		map[string]string{"name": "Agencia " + name}), http.StatusCreated).decode(e.t, &pos)
	return tenant{orgID: org.Organization.ID, posID: pos.ID, owner: owner}
}

func (e *env) createWorker(c *http.Client, orgID, posID, email string) response {
	return e.do(c, http.MethodPost, "/v1/organizations/"+orgID+"/workers",
		map[string]string{"email": email, "password": password, "point_of_sale_id": posID})
}

func (e *env) count(sql string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("count: %v", err)
	}
	return n
}

func sessionCookie(t *testing.T, h http.Header) *http.Cookie {
	t.Helper()
	for _, c := range (&http.Response{Header: h}).Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	t.Fatalf("no %s cookie in response", cookieName)
	return nil
}

func TestSignInSetsHardenedCookieAndStoresOnlyDigest(t *testing.T) {
	e := newEnv(t)
	r := e.expect(e.do(e.newClient(), http.MethodPost, "/v1/auth/sign-in",
		map[string]string{"email": "ADMIN@platform.test", "password": password}), http.StatusOK)

	c := sessionCookie(t, r.header)
	if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || len(c.Value) < 40 {
		t.Fatalf("weak session cookie: %+v", c)
	}
	if e.count(`SELECT count(*) FROM sessions WHERE encode(token_digest, 'escape') LIKE '%' || $1 || '%'`, c.Value) != 0 {
		t.Fatal("raw session token stored in the database")
	}
	var me struct {
		Role           string  `json:"role"`
		OrganizationID *string `json:"organization_id"`
	}
	r.decode(t, &me)
	if me.Role != "admin" || me.OrganizationID != nil {
		t.Fatalf("unexpected principal: %s", r.body)
	}
	if strings.Contains(r.body, "password") {
		t.Fatalf("response leaks password data: %s", r.body)
	}
}

func TestSignInRejectsWrongPasswordAndUnknownEmailAlike(t *testing.T) {
	e := newEnv(t)
	wrong := e.expect(e.do(e.newClient(), http.MethodPost, "/v1/auth/sign-in",
		map[string]string{"email": adminEmail, "password": "wrong-password-123"}), http.StatusUnauthorized)
	unknown := e.expect(e.do(e.newClient(), http.MethodPost, "/v1/auth/sign-in",
		map[string]string{"email": "nobody@platform.test", "password": password}), http.StatusUnauthorized)
	if wrong.body != unknown.body {
		t.Fatalf("responses reveal whether the email exists: %q vs %q", wrong.body, unknown.body)
	}
	if n := e.count(`SELECT count(*) FROM sessions`); n != 0 {
		t.Fatalf("failed sign-in created %d sessions", n)
	}
}

func TestUnauthenticatedRequestReturns401(t *testing.T) {
	e := newEnv(t)
	e.expect(e.do(e.newClient(), http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
}

func TestRevokedSessionReturnsUnauthorized(t *testing.T) {
	e := newEnv(t)
	r := e.expect(e.do(e.newClient(), http.MethodPost, "/v1/auth/sign-in",
		map[string]string{"email": adminEmail, "password": password}), http.StatusOK)
	stolen := sessionCookie(t, r.header)

	c := e.newClient()
	c.Jar.SetCookies(mustURL(e.srv.URL), []*http.Cookie{stolen})
	e.expect(e.do(c, http.MethodGet, "/v1/me", nil), http.StatusOK)
	e.expect(e.do(c, http.MethodPost, "/v1/auth/sign-out", nil), http.StatusNoContent)

	replay := e.newClient()
	replay.Jar.SetCookies(mustURL(e.srv.URL), []*http.Cookie{stolen})
	r = e.expect(e.do(replay, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
	if cleared := sessionCookie(t, r.header); cleared.MaxAge >= 0 || cleared.Value != "" {
		t.Fatalf("401 must clear the session cookie, got %+v", cleared)
	}
}

func TestExpiredSessionReturnsUnauthorized(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(adminEmail)
	if _, err := e.pool.Exec(context.Background(),
		`UPDATE sessions SET created_at = now() - interval '2 hours', expires_at = now() - interval '1 hour'`); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do(c, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
}

func TestWorkerCannotReadAnotherPointOfSale(t *testing.T) {
	e := newEnv(t)
	a := e.seedTenant(e.signIn(adminEmail), "uno")
	var otherPos created
	e.expect(e.do(a.owner, http.MethodPost, "/v1/organizations/"+a.orgID+"/points-of-sale",
		map[string]string{"name": "Agencia Norte"}), http.StatusCreated).decode(t, &otherPos)
	e.expect(e.createWorker(a.owner, a.orgID, a.posID, "worker@uno.test"), http.StatusCreated)

	worker := e.signIn("worker@uno.test")
	e.expect(e.do(worker, http.MethodGet, "/v1/organizations/"+a.orgID+"/points-of-sale/"+a.posID, nil), http.StatusOK)
	e.expect(e.do(worker, http.MethodGet, "/v1/organizations/"+a.orgID+"/points-of-sale/"+otherPos.ID, nil), http.StatusForbidden)
}

func TestCreateWorkerRejectsSecondPointOfSaleAssignment(t *testing.T) {
	e := newEnv(t)
	a := e.seedTenant(e.signIn(adminEmail), "uno")
	var second created
	e.expect(e.do(a.owner, http.MethodPost, "/v1/organizations/"+a.orgID+"/points-of-sale",
		map[string]string{"name": "Agencia Norte"}), http.StatusCreated).decode(t, &second)

	e.expect(e.createWorker(a.owner, a.orgID, a.posID, "worker@uno.test"), http.StatusCreated)
	e.expect(e.createWorker(a.owner, a.orgID, second.ID, "Worker@uno.test"), http.StatusConflict)

	if n := e.count(`SELECT count(*) FROM users WHERE lower(email) = 'worker@uno.test' AND point_of_sale_id = $1`, a.posID); n != 1 {
		t.Fatalf("worker must keep exactly its original assignment, got %d", n)
	}
	if n := e.count(`SELECT count(*) FROM users WHERE point_of_sale_id = $1`, second.ID); n != 0 {
		t.Fatal("worker was assigned to a second point of sale")
	}
}

func TestCreateWorkerRejectsPointOfSaleFromAnotherOrganization(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)
	a, b := e.seedTenant(admin, "uno"), e.seedTenant(admin, "dos")
	e.expect(e.createWorker(admin, a.orgID, b.posID, "worker@uno.test"), http.StatusUnprocessableEntity)
	if n := e.count(`SELECT count(*) FROM users WHERE role = 'worker'`); n != 0 {
		t.Fatal("worker created with a foreign point of sale")
	}
}

func TestOwnerCannotAccessAnotherOrganization(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)
	a, b := e.seedTenant(admin, "uno"), e.seedTenant(admin, "dos")

	for _, r := range []response{
		e.do(a.owner, http.MethodGet, "/v1/organizations/"+b.orgID, nil),
		e.do(a.owner, http.MethodGet, "/v1/organizations/"+b.orgID+"/points-of-sale", nil),
		e.do(a.owner, http.MethodGet, "/v1/organizations/"+b.orgID+"/points-of-sale/"+b.posID, nil),
		e.createWorker(a.owner, b.orgID, b.posID, "intruder@uno.test"),
		e.do(a.owner, http.MethodGet, "/v1/organizations/00000000-0000-0000-0000-000000000000", nil),
	} {
		e.expect(r, http.StatusNotFound)
		if strings.Contains(r.body, "dos") {
			t.Fatalf("response reveals foreign data: %s", r.body)
		}
	}
	if n := e.count(`SELECT count(*) FROM users WHERE email = 'intruder@uno.test'`); n != 0 {
		t.Fatal("cross-tenant mutation changed state")
	}
}

func TestWorkerCannotUseOwnerRoutes(t *testing.T) {
	e := newEnv(t)
	a := e.seedTenant(e.signIn(adminEmail), "uno")
	e.expect(e.createWorker(a.owner, a.orgID, a.posID, "worker@uno.test"), http.StatusCreated)
	worker := e.signIn("worker@uno.test")

	e.expect(e.createWorker(worker, a.orgID, a.posID, "other@uno.test"), http.StatusForbidden)
	e.expect(e.do(worker, http.MethodPost, "/v1/organizations/"+a.orgID+"/points-of-sale", map[string]string{"name": "X"}), http.StatusForbidden)
	e.expect(e.do(worker, http.MethodGet, "/v1/organizations/"+a.orgID+"/points-of-sale", nil), http.StatusForbidden)
	e.expect(e.do(worker, http.MethodGet, "/v1/organizations", nil), http.StatusForbidden)
}

func TestRequestBodyCannotChooseOrganization(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)
	a, b := e.seedTenant(admin, "uno"), e.seedTenant(admin, "dos")
	e.expect(e.do(a.owner, http.MethodPost, "/v1/organizations/"+a.orgID+"/workers", map[string]string{
		"email": "worker@uno.test", "password": password, "point_of_sale_id": a.posID, "organization_id": b.orgID,
	}), http.StatusBadRequest)
	if n := e.count(`SELECT count(*) FROM users WHERE role = 'worker'`); n != 0 {
		t.Fatal("request with client-chosen organization changed state")
	}
}

func TestMutationsRequireJSON(t *testing.T) {
	e := newEnv(t)
	req, _ := http.NewRequest(http.MethodPost, e.srv.URL+"/v1/auth/sign-in",
		strings.NewReader("email="+adminEmail+"&password="+password))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := e.newClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415", resp.StatusCode)
	}
}

func TestOnlyAdminCanCreateAndListOrganizations(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)
	a, b := e.seedTenant(admin, "uno"), e.seedTenant(admin, "dos")

	e.expect(e.do(a.owner, http.MethodGet, "/v1/organizations", nil), http.StatusForbidden)
	e.expect(e.do(a.owner, http.MethodPost, "/v1/organizations", map[string]any{
		"legal_name": "tres", "owner": map[string]string{"email": "o@tres.test", "password": password},
	}), http.StatusForbidden)

	var orgs []created
	e.expect(e.do(admin, http.MethodGet, "/v1/organizations", nil), http.StatusOK).decode(t, &orgs)
	ids := map[string]bool{}
	for _, o := range orgs {
		ids[o.ID] = true
	}
	if len(orgs) != 2 || !ids[a.orgID] || !ids[b.orgID] {
		t.Fatalf("admin must list all organizations, got %+v", orgs)
	}
}

func TestAdminManagesAnyOrganizationAndEveryAccessIsAudited(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)
	a, b := e.seedTenant(admin, "uno"), e.seedTenant(admin, "dos")

	for _, tn := range []tenant{a, b} {
		e.expect(e.do(admin, http.MethodGet, "/v1/organizations/"+tn.orgID, nil), http.StatusOK)
		e.expect(e.createWorker(admin, tn.orgID, tn.posID, "worker-"+tn.orgID+"@x.test"), http.StatusCreated)
	}

	adminActor := `(SELECT id FROM users WHERE role = 'admin')`
	for _, tn := range []tenant{a, b} {
		if n := e.count(`SELECT count(*) FROM audit_events WHERE actor_user_id = `+adminActor+`
			AND organization_id = $1 AND action = 'admin.organization_accessed'`, tn.orgID); n == 0 {
			t.Fatalf("admin read of organization %s not audited", tn.orgID)
		}
		if n := e.count(`SELECT count(*) FROM audit_events WHERE actor_user_id = `+adminActor+`
			AND organization_id = $1 AND action = 'worker.created'`, tn.orgID); n != 1 {
			t.Fatalf("admin worker creation in %s not audited", tn.orgID)
		}
	}
}

func TestSensitiveActionsAreAuditedWithoutSecrets(t *testing.T) {
	e := newEnv(t)
	admin := e.signIn(adminEmail)
	a := e.seedTenant(admin, "uno")
	e.expect(e.createWorker(a.owner, a.orgID, a.posID, "worker@uno.test"), http.StatusCreated)
	e.expect(e.do(a.owner, http.MethodPost, "/v1/auth/sign-out", nil), http.StatusNoContent)

	for _, action := range []string{"admin.created", "session.signed_in", "organization.created",
		"point_of_sale.created", "worker.created", "session.signed_out"} {
		if n := e.count(`SELECT count(*) FROM audit_events WHERE action = $1 AND origin <> ''`, action); n == 0 {
			t.Fatalf("missing audit event %q", action)
		}
	}
	if n := e.count(`SELECT count(*) FROM audit_events WHERE coalesce(after::text, '') ~* 'password|argon2'
		OR coalesce(before::text, '') ~* 'password|argon2'`); n != 0 {
		t.Fatal("audit log contains password material")
	}
}

func mustURL(raw string) *neturl.URL {
	u, err := neturl.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}
