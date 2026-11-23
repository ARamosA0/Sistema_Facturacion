package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
)

// Validation and authorization run before any database access, so a nil pool is enough.
func TestCreateDepartureRejectsPastDateOrZeroCapacity(t *testing.T) {
	org := uuid.New()
	owner := contracts.Principal{UserID: uuid.New(), Role: contracts.RoleOwner, OrganizationID: uuid.NullUUID{UUID: org, Valid: true}}
	valid := model.CreateDepartureInput{RouteID: uuid.New(), DepartureAt: time.Now().Add(24 * time.Hour), FareAmount: 4500, Capacity: 40}

	cases := []struct {
		field  string
		mutate func(*model.CreateDepartureInput)
	}{
		{"departure_at", func(in *model.CreateDepartureInput) { in.DepartureAt = time.Now().Add(-time.Minute) }},
		{"departure_at", func(in *model.CreateDepartureInput) { in.DepartureAt = time.Time{} }},
		{"capacity", func(in *model.CreateDepartureInput) { in.Capacity = 0 }},
		{"capacity", func(in *model.CreateDepartureInput) { in.Capacity = maxCapacity + 1 }},
		{"fare_amount", func(in *model.CreateDepartureInput) { in.FareAmount = 0 }},
		{"route_id", func(in *model.CreateDepartureInput) { in.RouteID = uuid.Nil }},
	}
	for _, c := range cases {
		in := valid
		c.mutate(&in)
		_, err := New(nil).CreateDeparture(context.Background(), owner, org, in)
		var v contracts.ValidationError
		if !errors.As(err, &v) || v.Field != c.field {
			t.Errorf("%+v: err = %v, want validation error on %s", in, err, c.field)
		}
	}
}

func TestWorkerCannotAdministerTransport(t *testing.T) {
	org := uuid.New()
	worker := contracts.Principal{UserID: uuid.New(), Role: contracts.RoleWorker, OrganizationID: uuid.NullUUID{UUID: org, Valid: true}}
	svc := New(nil)

	if _, err := svc.CreateRoute(context.Background(), worker, org, model.CreateRouteInput{Origin: "Lima", Destination: "Ica"}); !errors.Is(err, contracts.ErrForbidden) {
		t.Fatalf("CreateRoute err = %v, want forbidden", err)
	}
	if _, err := svc.CreateDeparture(context.Background(), worker, org, model.CreateDepartureInput{}); !errors.Is(err, contracts.ErrForbidden) {
		t.Fatalf("CreateDeparture err = %v, want forbidden", err)
	}
}
