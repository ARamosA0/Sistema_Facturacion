//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	identitymodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	identityservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db/dbtest"
	transportmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
	transportservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/service"
)

// These tests drive the composed API (newAPI) exactly as cmd/api serves it:
// identity's session cookie and tenant check, transport's capacity and salescash.

const password = "a-long-enough-password"

type world struct {
	t         *testing.T
	pool      *pgxpool.Pool
	srv       *httptest.Server
	org       uuid.UUID
	posA      uuid.UUID
	departure uuid.UUID // capacity 3, fare S/ 45.00
}

// newWorld builds one organization with agencies A (workers a1, a2) and B
// (worker b1), an owner and one departure.
func newWorld(t *testing.T) *world {
	t.Helper()
	url := dbtest.EmptyDatabase(t)
	if err := db.Migrate(url); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	ids := identityservice.New(pool)
	admin, err := ids.CreateAdmin(ctx, "admin@sales.test", password)
	must(err)
	adminP := contracts.Principal{UserID: admin.ID, Role: contracts.RoleAdmin}
	org, _, err := ids.CreateOrganization(ctx, adminP, identitymodel.CreateOrganizationInput{
		LegalName: "Expreso Sur", OwnerEmail: "owner@sales.test", OwnerPassword: password,
	})
	must(err)
	posA, err := ids.CreatePointOfSale(ctx, adminP, org.ID, "Agencia A")
	must(err)
	posB, err := ids.CreatePointOfSale(ctx, adminP, org.ID, "Agencia B")
	must(err)
	for email, pos := range map[string]uuid.UUID{"a1@sales.test": posA.ID, "a2@sales.test": posA.ID, "b1@sales.test": posB.ID} {
		_, err := ids.CreateWorker(ctx, adminP, org.ID, identitymodel.CreateWorkerInput{Email: email, Password: password, PointOfSaleID: pos})
		must(err)
	}
	ts := transportservice.New(pool)
	route, err := ts.CreateRoute(ctx, adminP, org.ID, transportmodel.CreateRouteInput{Origin: "Lima", Destination: "Ica"})
	must(err)
	dep, err := ts.CreateDeparture(ctx, adminP, org.ID, transportmodel.CreateDepartureInput{
		RouteID: route.ID, DepartureAt: time.Now().Add(24 * time.Hour), FareAmount: 4500, Capacity: 3,
	})
	must(err)

	srv := httptest.NewTLSServer(newAPI(pool, nil))
	t.Cleanup(srv.Close)
	return &world{t: t, pool: pool, srv: srv, org: org.ID, posA: posA.ID, departure: dep.ID}
}

func (w *world) signIn(email string) *http.Client {
	w.t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Transport: w.srv.Client().Transport, Jar: jar}
	w.expect(w.do(c, http.MethodPost, "/v1/auth/sign-in", map[string]string{"email": email, "password": password}), http.StatusOK)
	return c
}

type response struct {
	status int
	body   string
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.body), v); err != nil {
		t.Fatalf("decode %q: %v", r.body, err)
	}
}

// do sends a request; extra arguments are header name/value pairs.
func (w *world) do(c *http.Client, method, path string, body any, headers ...string) response {
	w.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, w.srv.URL+path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := c.Do(req)
	if err != nil {
		w.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return response{status: resp.StatusCode, body: string(b)}
}

func (w *world) expect(r response, status int) response {
	w.t.Helper()
	if r.status != status {
		w.t.Fatalf("status = %d, want %d; body=%s", r.status, status, r.body)
	}
	return r
}

func (w *world) path(resource string) string {
	return "/v1/organizations/" + w.org.String() + "/" + resource
}

type session struct {
	ID            string `json:"id"`
	PointOfSaleID string `json:"point_of_sale_id"`
	OpeningAmount int64  `json:"opening_amount"`
	Status        string `json:"status"`
}

func (w *world) openSession(c *http.Client) session {
	w.t.Helper()
	// Registers open inside the point's business day, which may already be open.
	if r := w.do(c, http.MethodPost, w.path("business-days"), nil); r.status != http.StatusCreated {
		expectError(w.t, w.expect(r, http.StatusConflict), "business_day_open")
	}
	var s session
	w.expect(w.do(c, http.MethodPost, w.path("cash-sessions"), map[string]any{"opening_amount": 5000}), http.StatusCreated).decode(w.t, &s)
	return s
}

func (w *world) sell(c *http.Client, key, sessionID string, passengers int) response {
	w.t.Helper()
	body := map[string]any{"cash_session_id": sessionID, "departure_id": w.departure, "passenger_count": passengers}
	return w.do(c, http.MethodPost, w.path("sales"), body, "Idempotency-Key", key)
}

func (w *world) count(sql string, args ...any) int {
	w.t.Helper()
	var n int
	if err := w.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		w.t.Fatalf("count: %v", err)
	}
	return n
}

func (w *world) exec(sql string) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql); err != nil {
		w.t.Fatalf("exec: %v", err)
	}
}

func (w *world) soldCount() int {
	return w.count(`SELECT sold_count FROM departures WHERE id = $1`, w.departure)
}

func expectError(t *testing.T, r response, code string) {
	t.Helper()
	if !strings.Contains(r.body, `"`+code+`"`) {
		t.Fatalf("want error %q, got %s", code, r.body)
	}
}

type sale struct {
	ID             string `json:"id"`
	CashSessionID  string `json:"cash_session_id"`
	PointOfSaleID  string `json:"point_of_sale_id"`
	PassengerCount int    `json:"passenger_count"`
	UnitFareAmount int64  `json:"unit_fare_amount"`
	TotalAmount    int64  `json:"total_amount"`
	Currency       string `json:"currency"`
	PaymentMethod  string `json:"payment_method"`
	Status         string `json:"status"`
}

func TestRecordCashSaleRequiresOpenSessionAtWorkersPoint(t *testing.T) {
	w := newWorld(t)
	a1, b1 := w.signIn("a1@sales.test"), w.signIn("b1@sales.test")

	expectError(t, w.expect(w.sell(a1, uuid.NewString(), uuid.NewString(), 1), http.StatusUnprocessableEntity), "validation_failed")
	s := w.openSession(a1)
	w.expect(w.sell(b1, uuid.NewString(), s.ID, 1), http.StatusForbidden) // another agency's cash session
	w.exec(`UPDATE cash_sessions SET status = 'closed', closed_at = now()`)
	expectError(t, w.expect(w.sell(a1, uuid.NewString(), s.ID, 1), http.StatusConflict), "cash_session_closed")

	if n := w.count(`SELECT (SELECT count(*) FROM sales) + (SELECT count(*) FROM cash_movements) + (SELECT count(*) FROM capacity_reservations)`); n != 0 || w.soldCount() != 0 {
		t.Fatalf("rejected sales left %d rows and sold_count=%d", n, w.soldCount())
	}
}

func TestRecordCashSaleWithSameIdempotencyKeyCreatesOneSale(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	key := uuid.NewString()

	// The original request races its own retries: exactly one creates the sale.
	var wg sync.WaitGroup
	attempts := make([]response, 10)
	for i := range attempts {
		wg.Go(func() { attempts[i] = w.sell(a1, key, s.ID, 2) })
	}
	wg.Wait()
	var first sale
	created := 0
	for _, r := range attempts {
		if r.status == http.StatusCreated {
			created++
			r.decode(t, &first)
		}
	}
	if created != 1 {
		t.Fatalf("created %d sales for one key: %+v", created, attempts)
	}
	if first.CashSessionID != s.ID || first.PointOfSaleID != w.posA.String() || first.PassengerCount != 2 ||
		first.UnitFareAmount != 4500 || first.TotalAmount != 9000 || first.Currency != "PEN" ||
		first.PaymentMethod != "cash" || first.Status != "confirmed" {
		t.Fatalf("unexpected sale: %+v", first)
	}
	for _, r := range attempts {
		if r.status == http.StatusCreated {
			continue
		}
		var again sale
		w.expect(r, http.StatusOK).decode(t, &again)
		if again != first {
			t.Fatalf("retry returned %+v, want %+v", again, first)
		}
	}

	checks := map[string]int{
		`SELECT count(*) FROM sales`:                                                       1,
		`SELECT count(*) FROM cash_movements WHERE amount = 9000`:                          1,
		`SELECT count(*) FROM cash_movements`:                                              1,
		`SELECT count(*) FROM outbox_events WHERE name = 'sale_confirmed'`:                 1,
		`SELECT count(*) FROM audit_events WHERE action = 'sale.confirmed'`:                1,
		`SELECT count(*) FROM capacity_reservations WHERE passengers = 2`:                  1,
		`SELECT sold_count FROM departures`:                                                2,
		`SELECT count(*) FROM outbox_events WHERE payload->>'total_amount' = '9000'`:       1,
		`SELECT count(*) FROM audit_events WHERE action = 'cash_session.opened'`:           1,
		`SELECT count(*) FROM outbox_events WHERE payload->>'payment_method' = 'cash'`:     1,
		`SELECT count(*) FROM outbox_events WHERE aggregate_id::text = '` + first.ID + `'`: 1,
	}
	for sql, want := range checks {
		if got := w.count(sql); got != want {
			t.Fatalf("%s = %d, want %d", sql, got, want)
		}
	}

	expectError(t, w.expect(w.sell(a1, key, s.ID, 1), http.StatusConflict), "conflict") // same key, other request
	expectError(t, w.expect(w.sell(a1, "", s.ID, 1), http.StatusUnprocessableEntity), "idempotency_key")
	// The client cannot set the price: unknown fields are rejected.
	w.expect(w.do(a1, http.MethodPost, w.path("sales"), map[string]any{
		"cash_session_id": s.ID, "departure_id": w.departure, "passenger_count": 1, "unit_fare_amount": 1,
	}, "Idempotency-Key", uuid.NewString()), http.StatusBadRequest)
}

func TestFailedSaleDoesNotConsumeCapacity(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)

	w.expect(w.sell(a1, uuid.NewString(), s.ID, 2), http.StatusCreated)
	expectError(t, w.expect(w.sell(a1, uuid.NewString(), s.ID, 2), http.StatusConflict), "insufficient_capacity")
	w.exec(`UPDATE departures SET departure_at = now() - interval '1 hour'`)
	expectError(t, w.expect(w.sell(a1, uuid.NewString(), s.ID, 1), http.StatusConflict), "departure_not_sellable")

	if w.soldCount() != 2 || w.count(`SELECT count(*) FROM sales`) != 1 || w.count(`SELECT count(*) FROM cash_movements`) != 1 ||
		w.count(`SELECT count(*) FROM capacity_reservations`) != 1 || w.count(`SELECT count(*) FROM outbox_events WHERE name = 'sale_confirmed'`) != 1 {
		t.Fatalf("a failed sale left data behind (sold_count=%d)", w.soldCount())
	}
}

func TestOneOpenSessionPerPointOfSaleOperatedByItsOpener(t *testing.T) {
	w := newWorld(t)
	a1, a2, b1 := w.signIn("a1@sales.test"), w.signIn("a2@sales.test"), w.signIn("b1@sales.test")

	w.expect(w.do(b1, http.MethodGet, w.path("cash-sessions/current"), nil), http.StatusNotFound)
	s := w.openSession(a1)
	if s.PointOfSaleID != w.posA.String() || s.OpeningAmount != 5000 || s.Status != "open" {
		t.Fatalf("unexpected session: %+v", s)
	}
	w.expect(w.do(a2, http.MethodPost, w.path("cash-sessions"), map[string]any{"opening_amount": 0}), http.StatusConflict)
	var current session
	w.expect(w.do(a2, http.MethodGet, w.path("cash-sessions/current"), nil), http.StatusOK).decode(t, &current)
	if current.ID != s.ID {
		t.Fatalf("current session = %+v, want %s", current, s.ID)
	}
	w.expect(w.sell(a2, uuid.NewString(), s.ID, 1), http.StatusForbidden) // only its opener operates it
	w.openSession(b1)                                                     // another agency has its own register

	owner := w.signIn("owner@sales.test")
	w.expect(w.do(owner, http.MethodPost, w.path("cash-sessions"), map[string]any{"opening_amount": 0}), http.StatusForbidden)
	// The point of sale comes from the session, never from the body.
	w.expect(w.do(a2, http.MethodPost, w.path("cash-sessions"), map[string]any{"opening_amount": 0, "point_of_sale_id": uuid.NewString()}),
		http.StatusBadRequest)
}
