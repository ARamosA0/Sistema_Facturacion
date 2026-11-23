package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

// Authorization and validation run before any database access, so nil
// dependencies are enough here.

func worker(org uuid.UUID) contracts.Principal {
	return contracts.Principal{
		UserID: uuid.New(), Role: contracts.RoleWorker,
		OrganizationID: uuid.NullUUID{UUID: org, Valid: true}, PointOfSaleID: uuid.NullUUID{UUID: uuid.New(), Valid: true},
	}
}

func TestOnlyWorkersOpenSessionsAndSell(t *testing.T) {
	org := uuid.New()
	svc := New(nil, nil)
	for _, p := range []contracts.Principal{
		{UserID: uuid.New(), Role: contracts.RoleOwner, OrganizationID: uuid.NullUUID{UUID: org, Valid: true}},
		{UserID: uuid.New(), Role: contracts.RoleAdmin},
	} {
		if _, err := svc.OpenSession(context.Background(), p, org, model.OpenSessionInput{}); !errors.Is(err, contracts.ErrForbidden) {
			t.Errorf("%s OpenSession err = %v, want forbidden", p.Role, err)
		}
		if _, _, err := svc.RecordCashSale(context.Background(), p, org, "key", model.CreateSaleInput{}); !errors.Is(err, contracts.ErrForbidden) {
			t.Errorf("%s RecordCashSale err = %v, want forbidden", p.Role, err)
		}
	}
}

func TestRecordCashSaleValidatesInputBeforeTouchingData(t *testing.T) {
	org := uuid.New()
	valid := model.CreateSaleInput{CashSessionID: uuid.New(), DepartureID: uuid.New(), PassengerCount: 1}
	cases := []struct {
		field  string
		key    string
		mutate func(*model.CreateSaleInput)
	}{
		{"idempotency_key", "", func(*model.CreateSaleInput) {}},
		{"idempotency_key", strings.Repeat("k", 129), func(*model.CreateSaleInput) {}},
		{"cash_session_id", "k", func(in *model.CreateSaleInput) { in.CashSessionID = uuid.Nil }},
		{"departure_id", "k", func(in *model.CreateSaleInput) { in.DepartureID = uuid.Nil }},
		{"passenger_count", "k", func(in *model.CreateSaleInput) { in.PassengerCount = 0 }},
	}
	for _, c := range cases {
		in := valid
		c.mutate(&in)
		_, _, err := New(nil, nil).RecordCashSale(context.Background(), worker(org), org, c.key, in)
		var v contracts.ValidationError
		if !errors.As(err, &v) || v.Field != c.field {
			t.Errorf("%s: err = %v, want validation error on %s", c.field, err, c.field)
		}
	}
}

func TestCloseSessionRejectsNegativeDeclaredAmountAndNonWorkers(t *testing.T) {
	org := uuid.New()
	_, err := New(nil, nil).CloseSession(context.Background(), worker(org), org, uuid.New(), -1)
	var v contracts.ValidationError
	if !errors.As(err, &v) || v.Field != "declared_amount" {
		t.Fatalf("err = %v, want validation error on declared_amount", err)
	}
	owner := contracts.Principal{UserID: uuid.New(), Role: contracts.RoleOwner, OrganizationID: uuid.NullUUID{UUID: org, Valid: true}}
	if _, err := New(nil, nil).CloseSession(context.Background(), owner, org, uuid.New(), 0); !errors.Is(err, contracts.ErrForbidden) {
		t.Fatalf("owner close err = %v, want forbidden", err)
	}
}

func TestOpenSessionRejectsNegativeOpeningAmount(t *testing.T) {
	org := uuid.New()
	_, err := New(nil, nil).OpenSession(context.Background(), worker(org), org, model.OpenSessionInput{OpeningAmount: -1})
	var v contracts.ValidationError
	if !errors.As(err, &v) || v.Field != "opening_amount" {
		t.Fatalf("err = %v, want validation error on opening_amount", err)
	}
}

func TestOnlyWorkersOperateBusinessDays(t *testing.T) {
	org := uuid.New()
	svc := New(nil, nil)
	for _, p := range []contracts.Principal{
		{UserID: uuid.New(), Role: contracts.RoleOwner, OrganizationID: uuid.NullUUID{UUID: org, Valid: true}},
		{UserID: uuid.New(), Role: contracts.RoleAdmin},
	} {
		if _, err := svc.OpenBusinessDay(context.Background(), p, org); !errors.Is(err, contracts.ErrForbidden) {
			t.Errorf("%s OpenBusinessDay err = %v, want forbidden", p.Role, err)
		}
		if _, err := svc.CurrentBusinessDay(context.Background(), p, org); !errors.Is(err, contracts.ErrForbidden) {
			t.Errorf("%s CurrentBusinessDay err = %v, want forbidden", p.Role, err)
		}
		if _, err := svc.CloseBusinessDay(context.Background(), p, org, uuid.New()); !errors.Is(err, contracts.ErrForbidden) {
			t.Errorf("%s CloseBusinessDay err = %v, want forbidden", p.Role, err)
		}
	}
}
