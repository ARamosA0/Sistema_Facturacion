package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

func TestBusinessDateUsesPeruTime(t *testing.T) {
	cases := map[string]string{
		"2026-11-24T03:00:00Z": "2026-11-23", // 22:00 in Lima, still the previous day
		"2026-11-24T05:00:00Z": "2026-11-24", // midnight in Lima
	}
	for at, want := range cases {
		ts, _ := time.Parse(time.RFC3339, at)
		if got := BusinessDate(ts); got != want {
			t.Errorf("BusinessDate(%s) = %s, want %s", at, got, want)
		}
	}
}

// Authorization runs before any database access, so a nil pool is enough.
func TestWorkerSeesOnlyItsOwnPointOfSale(t *testing.T) {
	org := uuid.New()
	worker := contracts.Principal{
		UserID: uuid.New(), Role: contracts.RoleWorker,
		OrganizationID: uuid.NullUUID{UUID: org, Valid: true}, PointOfSaleID: uuid.NullUUID{UUID: uuid.New(), Valid: true},
	}
	_, err := New(nil).DailySales(context.Background(), worker, org, model.DailySalesFilter{Date: "2026-11-23", PointOfSaleID: uuid.New()})
	if !errors.Is(err, contracts.ErrForbidden) {
		t.Fatalf("err = %v, want forbidden", err)
	}
	_, err = New(nil).DailySales(context.Background(), worker, org, model.DailySalesFilter{Date: "23/11/2026"})
	var v contracts.ValidationError
	if !errors.As(err, &v) || v.Field != "date" {
		t.Fatalf("err = %v, want validation error on date", err)
	}
}
