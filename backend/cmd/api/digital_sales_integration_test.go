//go:build integration

package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	salescashservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/service"
	transportservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/service"
)

type digitalSale struct {
	ID               string    `json:"id"`
	Status           string    `json:"status"`
	PaymentMethod    string    `json:"payment_method"`
	TotalAmount      int64     `json:"total_amount"`
	PaymentExpiresAt time.Time `json:"payment_expires_at"`
}

// sellDigital starts a Yape/Plin sale: it holds the seats until paid or expired.
func (w *world) sellDigital(c *http.Client, key, sessionID string, passengers int) digitalSale {
	w.t.Helper()
	body := map[string]any{"cash_session_id": sessionID, "departure_id": w.departure, "passenger_count": passengers, "payment_method": "yape_plin"}
	var s digitalSale
	w.expect(w.do(c, http.MethodPost, w.path("sales"), body, "Idempotency-Key", key), http.StatusCreated).decode(w.t, &s)
	return s
}

func (w *world) salescash() *salescashservice.Service {
	return salescashservice.New(w.pool, transportservice.New(w.pool))
}

func (w *world) saleStatus(id string) string {
	w.t.Helper()
	var s string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM sales WHERE id = $1`, id).Scan(&s); err != nil {
		w.t.Fatal(err)
	}
	return s
}

const confirmedEvents = `SELECT count(*) FROM outbox_events WHERE name = 'sale_confirmed'`

func TestDigitalSaleHoldsSeatsButBringsNoCashUntilPaid(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)

	sale := w.sellDigital(a1, "digital-1", s.ID, 2)
	if sale.Status != "pending_payment" || sale.PaymentMethod != "yape_plin" || sale.TotalAmount != 9000 {
		t.Fatalf("sale = %+v", sale)
	}
	if left := time.Until(sale.PaymentExpiresAt); left < 9*time.Minute || left > 10*time.Minute+time.Second {
		t.Fatalf("payment window ends in %v, want 10 minutes", left)
	}
	if got := w.soldCount(); got != 2 {
		t.Fatalf("sold_count = %d, want the 2 seats held", got)
	}
	if n := w.count(`SELECT count(*) FROM cash_movements`); n != 0 {
		t.Fatalf("cash movements = %d, want none before payment", n)
	}
	if n := w.count(confirmedEvents); n != 0 {
		t.Fatalf("sale_confirmed events = %d, want none before payment", n)
	}
}

func TestPaidDigitalSaleIsConfirmedOnceAndStaysOutOfTheCashCount(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	sale := w.sellDigital(a1, "digital-1", s.ID, 2)
	id, ctx, svc := uuid.MustParse(sale.ID), context.Background(), w.salescash()

	if err := svc.ConfirmPaidSale(ctx, w.org, id, 8000, "PEN"); !errors.Is(err, contracts.ErrConflict) {
		t.Fatalf("paid a different amount: err = %v, want conflict", err)
	}
	if got := w.saleStatus(sale.ID); got != "pending_payment" {
		t.Fatalf("after a wrong amount the sale is %s", got)
	}
	for range 2 { // a repeated confirmation changes nothing
		if err := svc.ConfirmPaidSale(ctx, w.org, id, 9000, "PEN"); err != nil {
			t.Fatalf("ConfirmPaidSale: %v", err)
		}
	}
	if got := w.saleStatus(sale.ID); got != "confirmed" {
		t.Fatalf("sale is %s, want confirmed", got)
	}
	if n := w.count(confirmedEvents + ` AND payload->>'payment_method' = 'yape_plin'`); n != 1 {
		t.Fatalf("yape_plin sale_confirmed events = %d, want exactly one", n)
	}

	var closed struct {
		ExpectedAmount int64 `json:"expected_amount"`
	}
	w.expect(w.closeSession(a1, s.ID, 5000), http.StatusOK).decode(t, &closed)
	if closed.ExpectedAmount != 5000 {
		t.Fatalf("expected cash = %d, want only the opening amount: Yape/Plin is not cash", closed.ExpectedAmount)
	}
}

func TestUnpaidDigitalSaleExpiresAndReleasesItsSeats(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	sale := w.sellDigital(a1, "digital-1", s.ID, 2)
	ctx, svc := context.Background(), w.salescash()

	if n, err := svc.ExpirePendingSales(ctx); err != nil || n != 0 {
		t.Fatalf("ExpirePendingSales before the window ends = %d, %v", n, err)
	}
	w.exec(`UPDATE sales SET payment_expires_at = now() - interval '1 second'`)
	// The window is closed even before the expiry job runs.
	if err := svc.ConfirmPaidSale(ctx, w.org, uuid.MustParse(sale.ID), 9000, "PEN"); !errors.Is(err, contracts.ErrPaymentWindowClosed) {
		t.Fatalf("paying after the window, before the job: err = %v, want ErrPaymentWindowClosed", err)
	}
	if n, err := svc.ExpirePendingSales(ctx); err != nil || n != 1 {
		t.Fatalf("ExpirePendingSales = %d, %v; want 1", n, err)
	}
	if got := w.saleStatus(sale.ID); got != "expired" {
		t.Fatalf("sale is %s, want expired", got)
	}
	if got := w.soldCount(); got != 0 {
		t.Fatalf("sold_count = %d, want the seats released", got)
	}
	if err := svc.ConfirmPaidSale(ctx, w.org, uuid.MustParse(sale.ID), 9000, "PEN"); !errors.Is(err, contracts.ErrPaymentWindowClosed) {
		t.Fatalf("paying an expired sale: err = %v, want ErrPaymentWindowClosed", err)
	}
	if n, _ := svc.ExpirePendingSales(ctx); n != 0 {
		t.Fatalf("second ExpirePendingSales = %d, want 0", n)
	}

	w.expect(w.closeSession(a1, s.ID, 5000), http.StatusOK)
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed' AND (payload->>'sales_count')::int = 0`); n != 1 {
		t.Fatal("the X close counted the expired sale")
	}
}

func TestRegisterWithAPaymentInFlightCannotClose(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	sale := w.sellDigital(a1, "digital-1", s.ID, 1)

	expectError(t, w.expect(w.closeSession(a1, s.ID, 5000), http.StatusConflict), "payments_pending")
	if err := w.salescash().ConfirmPaidSale(context.Background(), w.org, uuid.MustParse(sale.ID), 4500, "PEN"); err != nil {
		t.Fatal(err)
	}
	w.expect(w.closeSession(a1, s.ID, 5000), http.StatusOK)
}

func TestSaleRejectsAnUnknownPaymentMethod(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	body := map[string]any{"cash_session_id": s.ID, "departure_id": w.departure, "passenger_count": 1, "payment_method": "card"}
	expectError(t, w.expect(w.do(a1, http.MethodPost, w.path("sales"), body, "Idempotency-Key", "k"), http.StatusUnprocessableEntity), "payment_method")
}

func TestXCloseShowsYapePlinApartFromTheCash(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1) // S/ 50.00 opening
	w.expect(w.sell(a1, "cash-1", s.ID, 1), http.StatusCreated)
	sale := w.sellDigital(a1, "digital-1", s.ID, 2)
	if err := w.salescash().ConfirmPaidSale(context.Background(), w.org, uuid.MustParse(sale.ID), 9000, "PEN"); err != nil {
		t.Fatal(err)
	}

	var closed struct {
		ExpectedAmount     int64 `json:"expected_amount"`
		DifferenceAmount   int64 `json:"difference_amount"`
		DigitalSalesAmount int64 `json:"digital_sales_amount"`
	}
	w.expect(w.closeSession(a1, s.ID, 9500), http.StatusOK).decode(t, &closed)
	if closed.ExpectedAmount != 9500 || closed.DifferenceAmount != 0 || closed.DigitalSalesAmount != 9000 {
		t.Fatalf("X close = %+v; want S/ 95.00 of cash expected and S/ 90.00 of Yape/Plin apart", closed)
	}
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'cash_session_closed'
		AND (payload->>'digital_sales_amount')::bigint = 9000 AND (payload->>'sales_count')::int = 2`); n != 1 {
		t.Fatal("the cash_session_closed event does not carry the Yape/Plin total")
	}
}

func TestZCloseCountsOnlyConfirmedSales(t *testing.T) {
	w := newWorld(t)
	a1 := w.signIn("a1@sales.test")
	s := w.openSession(a1)
	w.sellDigital(a1, "digital-1", s.ID, 2)
	w.exec(`UPDATE sales SET payment_expires_at = now() - interval '1 second'`)
	if _, err := w.salescash().ExpirePendingSales(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.expect(w.sell(a1, "cash-1", s.ID, 1), http.StatusCreated)
	w.expect(w.closeSession(a1, s.ID, 9500), http.StatusOK)

	var dayID string
	if err := w.pool.QueryRow(context.Background(), `SELECT business_day_id FROM cash_sessions WHERE id = $1`, s.ID).Scan(&dayID); err != nil {
		t.Fatal(err)
	}
	w.expect(w.closeDay(a1, dayID), http.StatusOK)
	if n := w.count(`SELECT count(*) FROM outbox_events WHERE name = 'business_day_closed'
		AND (payload->'shifts'->0->>'sales_count')::int = 1 AND (payload->'shifts'->0->>'passenger_count')::int = 1`); n != 1 {
		t.Fatal("the Z counted the expired Yape/Plin sale in its shift")
	}
}
