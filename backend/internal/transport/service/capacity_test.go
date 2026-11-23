package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

// Passenger count is validated before the transaction is touched, so nil is enough.
func TestReserveRejectsInvalidPassengerCount(t *testing.T) {
	for _, n := range []int{0, -1, maxCapacity + 1} {
		_, err := New(nil).Reserve(context.Background(), nil, uuid.New(), uuid.New(), uuid.New(), n)
		var v contracts.ValidationError
		if !errors.As(err, &v) || v.Field != "passenger_count" {
			t.Errorf("passengers=%d: err = %v, want validation error on passenger_count", n, err)
		}
	}
}
