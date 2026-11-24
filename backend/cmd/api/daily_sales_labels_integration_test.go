//go:build integration

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Reports show the route and departure time without reading transport tables:
// the sale event carries them into the projection.
func TestDailySalesRowsCarryRouteAndDepartureTime(t *testing.T) {
	w := newWorld(t)
	a1, owner := w.signIn("a1@sales.test"), w.signIn("owner@sales.test")
	s := w.openSession(a1)
	w.expect(w.sell(a1, uuid.NewString(), s.ID, 1), http.StatusCreated)
	w.project()

	var departureAt time.Time
	if err := w.pool.QueryRow(context.Background(), `SELECT departure_at FROM departures WHERE id = $1`, w.departure).Scan(&departureAt); err != nil {
		t.Fatal(err)
	}
	var report struct {
		Rows []struct {
			RouteOrigin      string    `json:"route_origin"`
			RouteDestination string    `json:"route_destination"`
			DepartureAt      time.Time `json:"departure_at"`
		} `json:"rows"`
	}
	res := w.expect(w.do(owner, http.MethodGet, w.path("reports/daily-sales"), nil), http.StatusOK)
	if err := json.Unmarshal([]byte(res.body), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Rows) != 1 || report.Rows[0].RouteOrigin != "Lima" || report.Rows[0].RouteDestination != "Ica" ||
		!report.Rows[0].DepartureAt.Equal(departureAt) {
		t.Fatalf("report rows = %+v, want Lima → Ica at %s", report.Rows, departureAt)
	}
}
