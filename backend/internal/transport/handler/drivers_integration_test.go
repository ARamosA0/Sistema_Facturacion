//go:build integration

package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type driver struct {
	ID               string `json:"id"`
	FirstName        string `json:"first_name"`
	DNI              string `json:"dni"`
	LicenseCategory  string `json:"license_category"`
	LicenseExpiresOn string `json:"license_expires_on"`
	Active           bool   `json:"active"`
}

func driverBody(dni, expiresOn string) map[string]any {
	return map[string]any{
		"first_name": "Juan", "last_name": "Pérez", "dni": dni, "license_number": "Q12345678",
		"license_category": "A-IIIb", "license_expires_on": expiresOn, "phone": "987654321",
	}
}

func (e *env) createDriver(who string, org uuid.UUID, dni, expiresOn string) driver {
	e.t.Helper()
	var d driver
	e.expect(e.do(who, http.MethodPost, path(org, "drivers"), driverBody(dni, expiresOn)), http.StatusCreated).decode(e.t, &d)
	return d
}

// scheduledDeparture creates a departure at the given time in orgA.
func (e *env) scheduledDeparture(at time.Time) string {
	e.t.Helper()
	r := e.createRoute("ownerA", orgA, "Lima", "Ica "+uuid.NewString()[:8])
	var d departure
	e.expect(e.do("ownerA", http.MethodPost, path(orgA, "departures"), departureBody(r.ID, at, 40)), http.StatusCreated).decode(e.t, &d)
	return d.ID
}

func assignment(departureID, driverID string) string {
	return "departures/" + departureID + "/drivers/" + driverID
}

func TestOwnerRegistersDriversAndAssignsSeveralToADeparture(t *testing.T) {
	e := newEnv(t)
	dep := e.scheduledDeparture(time.Now().Add(48 * time.Hour))
	far := time.Now().AddDate(2, 0, 0).Format(time.DateOnly)
	d1, d2 := e.createDriver("ownerA", orgA, "11111111", far), e.createDriver("ownerA", orgA, "22222222", far)
	if d1.FirstName != "Juan" || d1.LicenseCategory != "A-IIIb" || d1.LicenseExpiresOn != far || !d1.Active {
		t.Fatalf("created driver: %+v", d1)
	}

	for range 2 { // assigning is idempotent
		e.expect(e.do("ownerA", http.MethodPut, path(orgA, assignment(dep, d1.ID)), nil), http.StatusNoContent)
	}
	e.expect(e.do("ownerA", http.MethodPut, path(orgA, assignment(dep, d2.ID)), nil), http.StatusNoContent)
	var assigned []driver
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "departures/"+dep+"/drivers"), nil), http.StatusOK).decode(t, &assigned)
	if len(assigned) != 2 {
		t.Fatalf("assigned drivers = %+v, want 2", assigned)
	}
	e.expect(e.do("ownerA", http.MethodDelete, path(orgA, assignment(dep, d1.ID)), nil), http.StatusNoContent)
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "departures/"+dep+"/drivers"), nil), http.StatusOK).decode(t, &assigned)
	if len(assigned) != 1 || assigned[0].ID != d2.ID {
		t.Fatalf("after removing one: %+v", assigned)
	}
	var all []driver
	e.expect(e.do("ownerA", http.MethodGet, path(orgA, "drivers"), nil), http.StatusOK).decode(t, &all)
	if len(all) != 2 {
		t.Fatalf("drivers = %+v", all)
	}
	for action, want := range map[string]int{"driver.created": 2, "departure.driver_assigned": 2, "departure.driver_unassigned": 1} {
		if n := e.count(`SELECT count(*) FROM audit_events WHERE action = $1`, action); n != want {
			t.Fatalf("%s audits = %d, want %d", action, n, want)
		}
	}
}

func TestDriverAssignmentRules(t *testing.T) {
	e := newEnv(t)
	lima := time.FixedZone("America/Lima", -5*60*60)
	at := time.Now().Add(72 * time.Hour)
	dep := e.scheduledDeparture(at)
	departureDay := at.In(lima)
	far := time.Now().AddDate(2, 0, 0).Format(time.DateOnly)

	inactive := e.createDriver("ownerA", orgA, "11111111", far)
	update := driverBody("11111111", far)
	update["active"] = false
	e.expect(e.do("ownerA", http.MethodPatch, path(orgA, "drivers/"+inactive.ID), update), http.StatusOK)
	expectCode(t, e.expect(e.do("ownerA", http.MethodPut, path(orgA, assignment(dep, inactive.ID)), nil), http.StatusConflict), "driver_not_assignable")

	expiresBefore := e.createDriver("ownerA", orgA, "22222222", departureDay.AddDate(0, 0, -1).Format(time.DateOnly))
	expectCode(t, e.expect(e.do("ownerA", http.MethodPut, path(orgA, assignment(dep, expiresBefore.ID)), nil), http.StatusConflict), "driver_not_assignable")
	expiresThatDay := e.createDriver("ownerA", orgA, "33333333", departureDay.Format(time.DateOnly))
	e.expect(e.do("ownerA", http.MethodPut, path(orgA, assignment(dep, expiresThatDay.ID)), nil), http.StatusNoContent)

	if _, err := e.pool.Exec(context.Background(), `UPDATE departures SET departure_at = now() - interval '1 hour' WHERE id = $1`, dep); err != nil {
		t.Fatal(err)
	}
	expectCode(t, e.expect(e.do("ownerA", http.MethodDelete, path(orgA, assignment(dep, expiresThatDay.ID)), nil), http.StatusConflict), "departure_not_editable")

	expectCode(t, e.expect(e.do("ownerA", http.MethodPost, path(orgA, "drivers"), driverBody("33333333", far)), http.StatusConflict), "conflict")
	bad := driverBody("44444444", far)
	bad["license_category"] = "B-I"
	expectCode(t, e.expect(e.do("ownerA", http.MethodPost, path(orgA, "drivers"), bad), http.StatusUnprocessableEntity), "license_category")
	e.expect(e.do("workerA", http.MethodGet, path(orgA, "drivers"), nil), http.StatusForbidden)
	e.expect(e.do("workerA", http.MethodPost, path(orgA, "drivers"), driverBody("55555555", far)), http.StatusForbidden)

	other := e.createDriver("ownerB", orgB, "66666666", far)
	next := e.scheduledDeparture(time.Now().Add(48 * time.Hour))
	e.expect(e.do("ownerA", http.MethodPut, path(orgA, assignment(next, other.ID)), nil), http.StatusNotFound)
	e.expect(e.do("ownerA", http.MethodPatch, path(orgA, "drivers/"+other.ID), driverBody("66666666", far)), http.StatusNotFound)
}

func expectCode(t *testing.T, r response, code string) {
	t.Helper()
	if !strings.Contains(r.body, `"`+code+`"`) {
		t.Fatalf("want %q in %s", code, r.body)
	}
}
