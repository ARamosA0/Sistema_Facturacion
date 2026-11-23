//go:build integration

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db/dbtest"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/handler"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/service"
)

var (
	orgA = uuid.New()
	orgB = uuid.New()

	principals = map[string]contracts.Principal{
		"ownerA":  {UserID: uuid.New(), Role: contracts.RoleOwner, OrganizationID: some(orgA)},
		"ownerB":  {UserID: uuid.New(), Role: contracts.RoleOwner, OrganizationID: some(orgB)},
		"workerA": {UserID: uuid.New(), Role: contracts.RoleWorker, OrganizationID: some(orgA), PointOfSaleID: some(uuid.New())},
		"admin":   {UserID: uuid.New(), Role: contracts.RoleAdmin},
	}
)

func some(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: true} }

type env struct {
	t    *testing.T
	pool *pgxpool.Pool
	srv  *httptest.Server
}

// newEnv serves the transport routes the way cmd/api does, except that the
// principal comes from a test header instead of identity's session cookie.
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
	seedIdentity(t, pool)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Route("/v1/organizations/{orgID}", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p, ok := principals[r.Header.Get("X-Test-Principal")]
				if !ok {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				next.ServeHTTP(w, r.WithContext(contracts.WithPrincipal(r.Context(), p)))
			})
		})
		handler.New(service.New(pool)).Routes(r)
	})
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return &env{t: t, pool: pool, srv: srv}
}

// seedIdentity inserts the organizations and users the principals refer to:
// audit_events references both.
func seedIdentity(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO organizations (id, legal_name) VALUES ($1, 'Org A'), ($2, 'Org B')`, orgA, orgB)
	exec(`INSERT INTO points_of_sale (id, organization_id, name) VALUES ($1, $2, 'Agencia')`,
		principals["workerA"].PointOfSaleID, orgA)
	for name, p := range principals {
		exec(`INSERT INTO users (id, organization_id, email, password_hash, role, point_of_sale_id)
			VALUES ($1, $2, $3, 'unused', $4, $5)`, p.UserID, p.OrganizationID, name+"@test.local", string(p.Role), p.PointOfSaleID)
	}
}

type response struct {
	status int
	body   string
}

func (e *env) do(who, method, path string, body any) response {
	e.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, rdr)
	req.Header.Set("X-Test-Principal", who)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return response{status: resp.StatusCode, body: string(b)}
}

func (e *env) expect(r response, status int) response {
	e.t.Helper()
	if r.status != status {
		e.t.Fatalf("status = %d, want %d; body=%s", r.status, status, r.body)
	}
	return r
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.body), v); err != nil {
		t.Fatalf("decode %q: %v", r.body, err)
	}
}

func (e *env) count(sql string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("count: %v", err)
	}
	return n
}

func path(org uuid.UUID, resource string) string {
	return "/v1/organizations/" + org.String() + "/" + resource
}

type route struct {
	ID          string `json:"id"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
}

type departure struct {
	ID          string    `json:"id"`
	RouteID     string    `json:"route_id"`
	DepartureAt time.Time `json:"departure_at"`
	FareAmount  int64     `json:"fare_amount"`
	Currency    string    `json:"currency"`
	Capacity    int       `json:"capacity"`
	SoldCount   int       `json:"sold_count"`
	Status      string    `json:"status"`
}

func (e *env) createRoute(who string, org uuid.UUID, origin, destination string) route {
	e.t.Helper()
	var r route
	e.expect(e.do(who, http.MethodPost, path(org, "routes"), map[string]string{"origin": origin, "destination": destination}),
		http.StatusCreated).decode(e.t, &r)
	return r
}

func departureBody(routeID string, at time.Time, capacity int) map[string]any {
	return map[string]any{"route_id": routeID, "departure_at": at, "fare_amount": 4500, "capacity": capacity}
}

func TestOwnerCreatesRouteAndDepartureWithFullAvailability(t *testing.T) {
	e := newEnv(t)
	r := e.createRoute("ownerA", orgA, " Lima ", "Huancayo")
	if r.Origin != "Lima" || r.Destination != "Huancayo" {
		t.Fatalf("route not normalized: %+v", r)
	}
	at := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	e.expect(e.do("ownerA", http.MethodPost, path(orgA, "departures"), departureBody(r.ID, at, 40)), http.StatusCreated)

	var list []departure
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "departures"), nil), http.StatusOK).decode(t, &list)
	if len(list) != 1 {
		t.Fatalf("departures = %+v", list)
	}
	d := list[0]
	if d.RouteID != r.ID || !d.DepartureAt.Equal(at) || d.FareAmount != 4500 || d.Currency != "PEN" ||
		d.Capacity != 40 || d.SoldCount != 0 || d.Status != "scheduled" {
		t.Fatalf("unexpected departure: %+v", d)
	}
	var routes []route
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "routes"), nil), http.StatusOK).decode(t, &routes)
	if len(routes) != 1 || routes[0].ID != r.ID {
		t.Fatalf("routes = %+v", routes)
	}
	for _, action := range []string{"route.created", "departure.created"} {
		if n := e.count(`SELECT count(*) FROM audit_events WHERE action = $1 AND organization_id = $2 AND actor_user_id = $3`,
			action, orgA, principals["ownerA"].UserID); n != 1 {
			t.Fatalf("audit %q count = %d, want 1", action, n)
		}
	}
}

func TestWorkerCannotCreateRoute(t *testing.T) {
	e := newEnv(t)
	r := e.createRoute("ownerA", orgA, "Lima", "Ica")

	e.expect(e.do("workerA", http.MethodPost, path(orgA, "routes"), map[string]string{"origin": "Lima", "destination": "Nazca"}), http.StatusForbidden)
	e.expect(e.do("workerA", http.MethodPost, path(orgA, "departures"), departureBody(r.ID, time.Now().Add(time.Hour), 10)), http.StatusForbidden)
	e.expect(e.do("workerA", http.MethodGet, path(orgA, "departures"), nil), http.StatusForbidden)
	if n := e.count(`SELECT count(*) FROM routes`) + e.count(`SELECT count(*) FROM departures`); n != 1 {
		t.Fatalf("worker changed transport data: %d rows", n)
	}
}

func TestOwnerCannotReachAnotherOrganization(t *testing.T) {
	e := newEnv(t)
	foreign := e.createRoute("ownerA", orgA, "Lima", "Cusco")

	e.expect(e.do("ownerB", http.MethodGet, path(orgA, "departures"), nil), http.StatusNotFound)
	e.expect(e.do("ownerB", http.MethodGet, path(orgA, "routes"), nil), http.StatusNotFound)
	e.expect(e.do("ownerB", http.MethodPost, path(orgA, "routes"), map[string]string{"origin": "A", "destination": "B"}), http.StatusNotFound)
	// A route of another organization is indistinguishable from a missing one.
	r := e.do("ownerB", http.MethodPost, path(orgB, "departures"), departureBody(foreign.ID, time.Now().Add(time.Hour), 10))
	e.expect(r, http.StatusUnprocessableEntity)
	if !strings.Contains(r.body, `"route_id"`) {
		t.Fatalf("want route_id validation error, got %s", r.body)
	}
	if n := e.count(`SELECT count(*) FROM departures`); n != 0 {
		t.Fatalf("cross-organization departure created")
	}

	own := e.createRoute("ownerB", orgB, "Trujillo", "Chiclayo")
	e.expect(e.do("ownerB", http.MethodPost, path(orgB, "departures"), departureBody(own.ID, time.Now().Add(time.Hour), 10)), http.StatusCreated)
	var routes []route
	var departures []departure
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "routes"), nil), http.StatusOK).decode(t, &routes)
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "departures"), nil), http.StatusOK).decode(t, &departures)
	if len(routes) != 1 || routes[0].ID != foreign.ID || len(departures) != 0 {
		t.Fatalf("organization A sees foreign data: routes=%+v departures=%+v", routes, departures)
	}
}

func TestAPIRejectsPastOrEmptyDepartures(t *testing.T) {
	e := newEnv(t)
	r := e.createRoute("ownerA", orgA, "Lima", "Ica")

	for field, body := range map[string]map[string]any{
		"departure_at": departureBody(r.ID, time.Now().Add(-time.Hour), 10),
		"capacity":     departureBody(r.ID, time.Now().Add(time.Hour), 0),
	} {
		res := e.expect(e.do("ownerA", http.MethodPost, path(orgA, "departures"), body), http.StatusUnprocessableEntity)
		if !strings.Contains(res.body, `"`+field+`"`) {
			t.Fatalf("want %s validation error, got %s", field, res.body)
		}
	}
	if n := e.count(`SELECT count(*) FROM departures`); n != 0 {
		t.Fatalf("invalid departure persisted")
	}
}

func TestRouteRulesAndClientCannotChooseOrganization(t *testing.T) {
	e := newEnv(t)
	e.createRoute("ownerA", orgA, "Lima", "Ica")

	e.expect(e.do("ownerA", http.MethodPost, path(orgA, "routes"), map[string]string{"origin": "lima", "destination": "ICA"}), http.StatusConflict)
	e.expect(e.do("ownerA", http.MethodPost, path(orgA, "routes"), map[string]string{"origin": "Lima", "destination": " lima"}), http.StatusUnprocessableEntity)
	e.expect(e.do("ownerA", http.MethodPost, path(orgA, "routes"),
		map[string]string{"origin": "Lima", "destination": "Piura", "organization_id": orgB.String()}), http.StatusBadRequest)
	if n := e.count(`SELECT count(*) FROM routes`); n != 1 {
		t.Fatalf("routes = %d, want 1", n)
	}
}

func TestListDeparturesFiltersByDateRange(t *testing.T) {
	e := newEnv(t)
	r := e.createRoute("ownerA", orgA, "Lima", "Ica")
	base := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	for _, d := range []time.Duration{0, 24 * time.Hour, 48 * time.Hour} {
		e.expect(e.do("ownerA", http.MethodPost, path(orgA, "departures"), departureBody(r.ID, base.Add(d), 10)), http.StatusCreated)
	}

	var list []departure
	q := "?from=" + base.Add(time.Hour).Format(time.RFC3339) + "&to=" + base.Add(48*time.Hour).Format(time.RFC3339)
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "departures")+q, nil), http.StatusOK).decode(t, &list)
	if len(list) != 1 || !list[0].DepartureAt.Equal(base.Add(24*time.Hour)) {
		t.Fatalf("filtered departures = %+v", list)
	}
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "departures")+"?from=yesterday", nil), http.StatusUnprocessableEntity)
}

func TestAdminManagesTransportOfAnyOrganizationAudited(t *testing.T) {
	e := newEnv(t)
	r := e.createRoute("admin", orgB, "Arequipa", "Puno")
	e.expect(e.do("admin", http.MethodPost, path(orgB, "departures"), departureBody(r.ID, time.Now().Add(time.Hour), 30)), http.StatusCreated)
	if n := e.count(`SELECT count(*) FROM audit_events WHERE organization_id = $1 AND actor_user_id = $2`,
		orgB, principals["admin"].UserID); n != 2 {
		t.Fatalf("admin actions audited = %d, want 2", n)
	}
}
