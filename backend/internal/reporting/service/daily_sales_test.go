package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

// Authorization runs before any database access, so a nil pool is enough.
func TestWorkerSeesOnlyItsOwnPointOfSale(t *testing.T) {
	org := uuid.New()
	worker := contracts.Principal{
		UserID: uuid.New(), Role: contracts.RoleWorker,
		OrganizationID: uuid.NullUUID{UUID: org, Valid: true}, PointOfSaleID: uuid.NullUUID{UUID: uuid.New(), Valid: true},
	}
	_, err := New(nil).DailySales(context.Background(), worker, org, model.DailySalesFilter{PointOfSaleID: uuid.New()})
	if !errors.Is(err, contracts.ErrForbidden) {
		t.Fatalf("err = %v, want forbidden", err)
	}
}
