//go:build integration

package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"
)

type sellable struct {
	departure
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
}

func TestWorkersSeeSellableDeparturesWithTheirRoute(t *testing.T) {
	e := newEnv(t)
	r := e.createRoute("ownerA", orgA, "Lima", "Huancayo")
	soon := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	for _, at := range []time.Time{soon.Add(24 * time.Hour), soon, soon.Add(48 * time.Hour)} {
		e.expect(e.do("ownerA", http.MethodPost, path(orgA, "departures"), departureBody(r.ID, at, 10)), http.StatusCreated)
	}
	// Departed and cancelled departures cannot be sold.
	if _, err := e.pool.Exec(context.Background(), `
		UPDATE departures SET departure_at = now() - interval '1 hour' WHERE departure_at = $1;
	`, soon.Add(48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE departures SET status = 'cancelled' WHERE departure_at = $1`, soon.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	var list []sellable
	e.expect(e.do("workerA", http.MethodGet, path(orgA, "departures/sellable"), nil), http.StatusOK).decode(t, &list)
	if len(list) != 1 || !list[0].DepartureAt.Equal(soon) || list[0].Origin != "Lima" || list[0].Destination != "Huancayo" ||
		list[0].Capacity != 10 || list[0].SoldCount != 0 || list[0].FareAmount != 4500 {
		t.Fatalf("sellable departures = %+v", list)
	}
	e.expect(e.do("ownerB", http.MethodGet, path(orgA, "departures/sellable"), nil), http.StatusNotFound)
}
