//go:build integration

package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db/dbtest"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/service"
)

type env struct {
	t    *testing.T
	pool *pgxpool.Pool
	svc  *service.Service
	org  uuid.UUID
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
	return &env{t: t, pool: pool, svc: service.New(pool), org: uuid.New()}
}

// departure inserts a departure directly, so tests can also create states the
// API forbids (already departed, cancelled).
func (e *env) departure(capacity int, departsIn, status string) uuid.UUID {
	e.t.Helper()
	ctx := context.Background()
	var routeID, id uuid.UUID
	if err := e.pool.QueryRow(ctx, `INSERT INTO routes (organization_id, origin, destination) VALUES ($1, 'Lima', $2) RETURNING id`,
		e.org, uuid.NewString()).Scan(&routeID); err != nil {
		e.t.Fatalf("route: %v", err)
	}
	if err := e.pool.QueryRow(ctx, `
		INSERT INTO departures (organization_id, route_id, departure_at, fare_amount, capacity, status)
		VALUES ($1, $2, now() + $3::interval, 4500, $4, $5) RETURNING id`,
		e.org, routeID, departsIn, capacity, status).Scan(&id); err != nil {
		e.t.Fatalf("departure: %v", err)
	}
	return id
}

// reserve runs Reserve in its own transaction, like a sale would.
func (e *env) reserve(org, departureID, saleID uuid.UUID, passengers int) (contracts.CapacityReservation, error) {
	var r contracts.CapacityReservation
	err := pgx.BeginFunc(context.Background(), e.pool, func(tx pgx.Tx) error {
		var err error
		r, err = e.svc.Reserve(context.Background(), tx, org, departureID, saleID, passengers)
		return err
	})
	return r, err
}

func (e *env) release(saleID uuid.UUID) {
	e.t.Helper()
	if err := pgx.BeginFunc(context.Background(), e.pool, func(tx pgx.Tx) error {
		return e.svc.Release(context.Background(), tx, e.org, saleID)
	}); err != nil {
		e.t.Fatalf("Release: %v", err)
	}
}

func (e *env) soldCount(departureID uuid.UUID) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT sold_count FROM departures WHERE id = $1`, departureID).Scan(&n); err != nil {
		e.t.Fatalf("sold_count: %v", err)
	}
	return n
}

func (e *env) activeReservations(departureID uuid.UUID) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(),
		`SELECT coalesce(sum(passengers), 0) FROM capacity_reservations WHERE departure_id = $1 AND released_at IS NULL`,
		departureID).Scan(&n); err != nil {
		e.t.Fatalf("reservations: %v", err)
	}
	return n
}

func TestConcurrentReservationNeverExceedsCapacity(t *testing.T) {
	e := newEnv(t)
	dep := e.departure(10, "1 day", "scheduled")

	const attempts = 25
	var wg sync.WaitGroup
	errs := make(chan error, attempts)
	for range attempts {
		wg.Go(func() {
			_, err := e.reserve(e.org, dep, uuid.New(), 1)
			errs <- err
		})
	}
	wg.Wait()
	close(errs)

	confirmed := 0
	for err := range errs {
		switch {
		case err == nil:
			confirmed++
		case !errors.Is(err, contracts.ErrInsufficientCapacity):
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if confirmed != 10 || e.soldCount(dep) != 10 || e.activeReservations(dep) != 10 {
		t.Fatalf("confirmed=%d sold=%d reserved=%d, want 10 each", confirmed, e.soldCount(dep), e.activeReservations(dep))
	}
}

func TestReserveIsIdempotentBySaleID(t *testing.T) {
	e := newEnv(t)
	dep := e.departure(10, "1 day", "scheduled")
	sale := uuid.New()

	var wg sync.WaitGroup
	results := make([]contracts.CapacityReservation, 3)
	errs := make([]error, 3)
	for i := range 3 {
		wg.Go(func() { results[i], errs[i] = e.reserve(e.org, dep, sale, 2) })
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("attempt %d: %v", i, err)
		}
		if results[i] != results[0] {
			t.Fatalf("retries returned different reservations: %+v", results)
		}
	}
	r := results[0]
	if r.SaleID != sale || r.DepartureID != dep || r.Passengers != 2 || r.UnitFareAmount != 4500 || r.Currency != "PEN" {
		t.Fatalf("unexpected reservation: %+v", r)
	}
	if e.soldCount(dep) != 2 {
		t.Fatalf("sold_count = %d, want 2 (one reservation)", e.soldCount(dep))
	}
	if _, err := e.reserve(e.org, dep, sale, 3); !errors.Is(err, contracts.ErrConflict) {
		t.Fatalf("same sale with other passengers: err = %v, want conflict", err)
	}
}

func TestReserveRejectsUnsellableOrForeignDepartures(t *testing.T) {
	e := newEnv(t)
	departed := e.departure(10, "-1 hour", "scheduled")
	cancelled := e.departure(10, "1 day", "cancelled")
	small := e.departure(3, "1 day", "scheduled")

	for _, dep := range []uuid.UUID{departed, cancelled} {
		if _, err := e.reserve(e.org, dep, uuid.New(), 1); !errors.Is(err, contracts.ErrDepartureNotSellable) {
			t.Fatalf("err = %v, want departure not sellable", err)
		}
	}
	if _, err := e.reserve(uuid.New(), small, uuid.New(), 1); !errors.Is(err, contracts.ErrNotFound) {
		t.Fatalf("other organization: err = %v, want not found", err)
	}
	if _, err := e.reserve(e.org, small, uuid.New(), 2); err != nil {
		t.Fatalf("first reservation: %v", err)
	}
	if _, err := e.reserve(e.org, small, uuid.New(), 2); !errors.Is(err, contracts.ErrInsufficientCapacity) {
		t.Fatalf("err = %v, want insufficient capacity", err)
	}
	if e.soldCount(small) != 2 || e.soldCount(departed) != 0 || e.soldCount(cancelled) != 0 {
		t.Fatalf("a rejected reservation consumed capacity")
	}
	if n := e.activeReservations(small); n != 2 {
		t.Fatalf("rejected reservation persisted: %d passengers reserved", n)
	}
}

func TestReleaseRestoresOnlyTheSaleReservation(t *testing.T) {
	e := newEnv(t)
	dep := e.departure(10, "1 day", "scheduled")
	saleA, saleB := uuid.New(), uuid.New()
	for sale, n := range map[uuid.UUID]int{saleA: 2, saleB: 3} {
		if _, err := e.reserve(e.org, dep, sale, n); err != nil {
			t.Fatalf("reserve: %v", err)
		}
	}

	e.release(saleA)
	e.release(saleA) // releasing twice must not free seats twice
	if e.soldCount(dep) != 3 || e.activeReservations(dep) != 3 {
		t.Fatalf("sold=%d reserved=%d, want only sale B's 3", e.soldCount(dep), e.activeReservations(dep))
	}
	if _, err := e.reserve(e.org, dep, saleA, 2); !errors.Is(err, contracts.ErrConflict) {
		t.Fatalf("released sale reserved again: err = %v, want conflict", err)
	}
}
