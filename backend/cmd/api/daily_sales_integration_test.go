//go:build integration

package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	reportingservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
)

type dailySales struct {
	Date string `json:"date"`
	Rows []struct {
		PointOfSaleID  string `json:"point_of_sale_id"`
		RouteID        string `json:"route_id"`
		DepartureID    string `json:"departure_id"`
		PaymentMethod  string `json:"payment_method"`
		SalesCount     int    `json:"sales_count"`
		PassengerCount int    `json:"passenger_count"`
		TotalAmount    int64  `json:"total_amount"`
	} `json:"rows"`
	Totals struct {
		SalesCount     int   `json:"sales_count"`
		PassengerCount int   `json:"passenger_count"`
		TotalAmount    int64 `json:"total_amount"`
	} `json:"totals"`
}

// project delivers pending events to reporting, as cmd/worker does.
func (w *world) project() {
	w.t.Helper()
	if _, err := outbox.DispatchPending(context.Background(), w.pool, reportingservice.New(w.pool).Consume, 100); err != nil {
		w.t.Fatalf("dispatch: %v", err)
	}
}

func (w *world) dailySales(c *http.Client, query string, status int) dailySales {
	w.t.Helper()
	var r dailySales
	res := w.expect(w.do(c, http.MethodGet, w.path("reports/daily-sales"+query), nil), status)
	if status == http.StatusOK {
		res.decode(w.t, &r)
	}
	return r
}

func TestDailySalesLimitsWorkerToOwnPointAndLetsOwnerFilterAllPoints(t *testing.T) {
	w := newWorld(t)
	a1, b1, owner := w.signIn("a1@sales.test"), w.signIn("b1@sales.test"), w.signIn("owner@sales.test")
	var posB string
	if err := w.pool.QueryRow(context.Background(), `SELECT id::text FROM points_of_sale WHERE name = 'Agencia B'`).Scan(&posB); err != nil {
		t.Fatal(err)
	}
	sa, sb := w.openSession(a1), w.openSession(b1)
	w.expect(w.sell(a1, uuid.NewString(), sa.ID, 1), http.StatusCreated)
	w.expect(w.sell(a1, uuid.NewString(), sa.ID, 1), http.StatusCreated)
	w.expect(w.sell(b1, uuid.NewString(), sb.ID, 1), http.StatusCreated)
	w.project()
	// At-least-once delivery: replaying every event must not double count.
	w.exec(`UPDATE outbox_events SET published_at = NULL`)
	w.project()

	var mine dailySales
	w.expect(w.do(a1, http.MethodGet, w.path("reports/my-cash-session"), nil), http.StatusOK).decode(t, &mine)
	if len(mine.Rows) != 1 || mine.Rows[0].PointOfSaleID != w.posA.String() || mine.Rows[0].SalesCount != 2 ||
		mine.Rows[0].PassengerCount != 2 || mine.Rows[0].TotalAmount != 9000 || mine.Rows[0].PaymentMethod != "cash" ||
		mine.Rows[0].DepartureID != w.departure.String() || mine.Rows[0].RouteID == "" || mine.Totals.TotalAmount != 9000 {
		t.Fatalf("worker A report: %+v", mine)
	}
	w.dailySales(a1, "?point_of_sale_id="+posB, http.StatusForbidden)

	onlyB := w.dailySales(owner, "?point_of_sale_id="+posB, http.StatusOK)
	if len(onlyB.Rows) != 1 || onlyB.Totals.SalesCount != 1 || onlyB.Totals.PassengerCount != 1 || onlyB.Totals.TotalAmount != 4500 {
		t.Fatalf("owner report filtered by point B: %+v", onlyB)
	}
	onlyA := w.dailySales(owner, "?point_of_sale_id="+w.posA.String(), http.StatusOK)
	if len(onlyA.Rows) != 1 || onlyA.Totals.TotalAmount != 9000 {
		t.Fatalf("owner report filtered by point A: %+v", onlyA)
	}
	w.dailySales(owner, "?business_day_id="+uuid.NewString(), http.StatusNotFound)
}
