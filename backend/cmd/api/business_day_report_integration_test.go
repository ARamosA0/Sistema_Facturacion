//go:build integration

package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	reportingservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
)

type dayReport struct {
	BusinessDayID *string `json:"business_day_id"`
	Totals        struct {
		SalesCount     int   `json:"sales_count"`
		PassengerCount int   `json:"passenger_count"`
		TotalAmount    int64 `json:"total_amount"`
	} `json:"totals"`
}

func (w *world) dayReport(c *http.Client, query string, status int) dayReport {
	w.t.Helper()
	var r dayReport
	if res := w.expect(w.do(c, http.MethodGet, w.path("reports/daily-sales"+query), nil), status); status == http.StatusOK {
		res.decode(w.t, &r)
	}
	return r
}

func (w *world) reportedDays(c *http.Client, query string, status int) []businessDay {
	w.t.Helper()
	var days []businessDay
	if res := w.expect(w.do(c, http.MethodGet, w.path("reports/business-days"+query), nil), status); status == http.StatusOK {
		res.decode(w.t, &days)
	}
	return days
}

// shift opens a register in the point's open day, sells and closes it with an exact count.
func (w *world) shift(c *http.Client, passengers int) {
	w.t.Helper()
	var s session
	w.expect(w.openRegister(c, 0), http.StatusCreated).decode(w.t, &s)
	w.expect(w.sell(c, uuid.NewString(), s.ID, passengers), http.StatusCreated)
	w.expect(w.closeSession(c, s.ID, int64(passengers)*4500), http.StatusOK)
}

func (w *world) pointB() string {
	w.t.Helper()
	var id string
	if err := w.pool.QueryRow(context.Background(), `SELECT id::text FROM points_of_sale WHERE name = 'Agencia B'`).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return id
}

func TestDailySalesFollowsTheBusinessDayAcrossShifts(t *testing.T) {
	w := newWorld(t)
	w.exec(`UPDATE departures SET capacity = 100`)
	a1, a2, b1, owner := w.signIn("a1@sales.test"), w.signIn("a2@sales.test"), w.signIn("b1@sales.test"), w.signIn("owner@sales.test")
	posB := w.pointB()

	day1 := w.openDay(a1)
	w.shift(a1, 1)
	w.expect(w.closeDay(a1, day1.ID), http.StatusOK)
	// Day 2 stays open with two shifts: a shift after midnight still counts here.
	day2 := w.openDay(a1)
	w.shift(a1, 1)
	w.shift(a2, 2)
	w.openDay(b1)
	w.shift(b1, 1)
	w.project()
	w.exec(`UPDATE outbox_events SET published_at = NULL`) // redelivery must not double count
	w.project()

	posA := "?point_of_sale_id=" + w.posA.String()
	if r := w.dayReport(owner, posA, http.StatusOK); r.BusinessDayID == nil || *r.BusinessDayID != day2.ID ||
		r.Totals.SalesCount != 2 || r.Totals.PassengerCount != 3 || r.Totals.TotalAmount != 13500 {
		t.Fatalf("point A's current day: %+v", r)
	}
	if r := w.dayReport(owner, "?business_day_id="+day1.ID, http.StatusOK); r.Totals.TotalAmount != 4500 {
		t.Fatalf("point A's previous day: %+v", r)
	}
	w.dayReport(b1, "?business_day_id="+day2.ID, http.StatusForbidden) // another agency's day
	w.dayReport(owner, "?business_day_id="+uuid.NewString(), http.StatusNotFound)
	w.dayReport(owner, "?business_day_id=nope", http.StatusUnprocessableEntity)

	days := w.reportedDays(owner, posA, http.StatusOK)
	if len(days) != 2 || days[0].ID != day2.ID || days[0].Status != "open" || days[1].ID != day1.ID || days[1].Status != "closed" {
		t.Fatalf("point A's days, newest first: %+v", days)
	}
	w.reportedDays(a1, "?point_of_sale_id="+posB, http.StatusForbidden)
	w.dayReport(a1, "", http.StatusForbidden) // workers see only their own register
	w.reportedDays(a1, "", http.StatusForbidden)
	if all := w.reportedDays(owner, "", http.StatusOK); len(all) != 3 {
		t.Fatalf("owner sees every agency's days: %+v", all)
	}
	if onlyB := w.reportedDays(owner, "?point_of_sale_id="+posB, http.StatusOK); len(onlyB) != 1 || onlyB[0].PointOfSaleID != posB {
		t.Fatalf("owner filtered by point B: %+v", onlyB)
	}
	if r := w.dayReport(owner, "?point_of_sale_id="+posB, http.StatusOK); r.Totals.TotalAmount != 4500 {
		t.Fatalf("owner report for point B's latest day: %+v", r)
	}
}

// The Z PDF and the daily report read the same projection, so they agree.
func TestZCloseDocumentMatchesTheDailyReport(t *testing.T) {
	w := newWorld(t)
	store := &memoryStore{objects: map[string][]byte{}}
	w.srv = httptest.NewTLSServer(newAPI(w.pool, store))
	t.Cleanup(w.srv.Close)
	a1, a2, b1, owner := w.signIn("a1@sales.test"), w.signIn("a2@sales.test"), w.signIn("b1@sales.test"), w.signIn("owner@sales.test")
	noRedirect := func(c *http.Client) *http.Client {
		jar, _ := cookiejar.New(nil)
		jar.SetCookies(mustParse(w.srv.URL), c.Jar.Cookies(mustParse(w.srv.URL)))
		return &http.Client{Transport: c.Transport, Jar: jar,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}

	day := w.openDay(a1)
	w.shift(a1, 2)
	w.shift(a2, 1)
	w.expect(w.closeDay(a2, day.ID), http.StatusOK)

	reporting, documents := reportingservice.New(w.pool), reportingservice.NewDocuments(w.pool, store)
	deliver := func(ctx context.Context, e contracts.Event) error { // as cmd/worker does
		if err := reporting.Consume(ctx, e); err != nil {
			return err
		}
		return documents.Consume(ctx, e)
	}
	for range 2 { // redelivery keeps one document
		w.exec(`UPDATE outbox_events SET published_at = NULL`)
		if _, err := outbox.DispatchPending(context.Background(), w.pool, deliver, 100); err != nil {
			t.Fatalf("dispatch: %v", err)
		}
	}

	var status struct {
		Status     string  `json:"status"`
		DocumentID *string `json:"document_id"`
	}
	w.expect(w.do(a2, http.MethodGet, w.path("business-days/"+day.ID+"/report"), nil), http.StatusOK).decode(t, &status)
	if status.Status != "ready" || status.DocumentID == nil {
		t.Fatalf("Z report status: %+v", status)
	}
	if n := w.count(`SELECT count(*) FROM cash_close_documents WHERE business_day_id IS NOT NULL`); n != 1 {
		t.Fatalf("Z documents = %d, want 1", n)
	}
	key := "organizations/" + w.org.String() + "/z-closes/" + day.ID + ".pdf"
	report := w.dayReport(owner, "?business_day_id="+day.ID, http.StatusOK)
	total := fmt.Sprintf("S/ %d.%02d", report.Totals.TotalAmount/100, report.Totals.TotalAmount%100)
	for _, want := range []string{"%PDF-", "Ventas en efectivo: " + total, "Total por salidas: " + total} {
		if !bytes.Contains(store.objects[key], []byte(want)) {
			t.Fatalf("Z PDF at %s lacks %q (report total %s)", key, want, total)
		}
	}

	download := w.path("documents/" + *status.DocumentID + "/download")
	resp, err := noRedirect(owner).Get(w.srv.URL + download)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "https://storage.test/"+key+"?expires=5m0s" {
		t.Fatalf("owner download: %d Location=%q", resp.StatusCode, resp.Header.Get("Location"))
	}
	w.expect(w.do(b1, http.MethodGet, w.path("business-days/"+day.ID+"/report"), nil), http.StatusForbidden)
	w.expect(w.do(noRedirect(b1), http.MethodGet, download, nil), http.StatusForbidden)
	w.expect(w.do(a1, http.MethodGet, w.path("business-days/"+day.ID+"/report"), nil), http.StatusForbidden) // a2 did the Z
}

// A sale event enqueued before business days existed has no day to count in;
// failing on it would stop every later event.
func TestSaleEventWithoutBusinessDayDoesNotBlockDelivery(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	e, err := contracts.NewEvent(contracts.EventSaleConfirmed, w.org, uuid.New(), "", map[string]any{
		"sale_id": uuid.New(), "cash_session_id": uuid.New(), "point_of_sale_id": w.posA, "departure_id": w.departure,
		"route_id": uuid.New(), "passenger_count": 1, "total_amount": 4500, "currency": "PEN", "payment_method": "cash",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error { return outbox.Enqueue(ctx, tx, e) }); err != nil {
		t.Fatal(err)
	}
	if n, err := outbox.DispatchPending(ctx, w.pool, reportingservice.New(w.pool).Consume, 100); err != nil || n != 1 {
		t.Fatalf("dispatch = %d, %v; want the event published", n, err)
	}
	if n := w.count(`SELECT count(*) FROM daily_sales`); n != 0 {
		t.Fatalf("daily_sales rows = %d, want 0", n)
	}
}
