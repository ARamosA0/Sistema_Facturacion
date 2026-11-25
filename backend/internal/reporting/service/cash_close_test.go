package service

import (
	"bytes"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

func TestCashReportPDFContainsSessionAndTotals(t *testing.T) {
	opened, _ := time.Parse(time.RFC3339, "2026-11-23T13:00:00Z")
	c := contracts.CashSessionClosed{
		CashSessionID: uuid.New(), PointOfSaleID: uuid.New(), OpenedBy: uuid.New(),
		OpenedAt: opened, ClosedAt: opened.Add(9 * time.Hour),
		OpeningAmount: 5000, CashSalesAmount: 9000, ExpectedAmount: 14000, DeclaredAmount: 13500, DifferenceAmount: -500,
		SalesCount: 1, PassengerCount: 2, Currency: "PEN",
	}
	doc, err := CashClosePDF(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"%PDF-1.4", c.CashSessionID.String(), c.PointOfSaleID.String(),
		"Apertura: 23/11/2026 08:00", "Cierre: 23/11/2026 17:00", // Peru time
		"Ventas: 1 \\(2 pasajeros\\)", "Monto inicial: S/ 50.00", "Ventas en efectivo: S/ 90.00",
		"Efectivo esperado: S/ 140.00", "Efectivo declarado: S/ 135.00", "Diferencia: -S/ 5.00 \\(faltante\\)",
	} {
		if !bytes.Contains(doc, []byte(want)) {
			t.Errorf("PDF lacks %q", want)
		}
	}
}

func TestCashReportPDFNamesItsBusinessDay(t *testing.T) {
	day := uuid.New()
	doc, err := CashClosePDF(contracts.CashSessionClosed{
		CashSessionID: uuid.New(), BusinessDayID: uuid.NullUUID{UUID: day, Valid: true}, Currency: "PEN",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(doc, []byte("D\xeda operativo: "+day.String())) {
		t.Fatalf("PDF does not name business day %s", day)
	}
}

func TestCashReportPDFSaysWhenTheOwnerClosedIt(t *testing.T) {
	worker, owner := uuid.New(), uuid.New()
	byOwner, err := CashClosePDF(contracts.CashSessionClosed{CashSessionID: uuid.New(), OpenedBy: worker, ClosedBy: owner, Currency: "PEN"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(byOwner, []byte("Cerrada por el propietario: "+owner.String())) {
		t.Fatal("a register closed by the owner must say so")
	}
	for _, closedBy := range []uuid.UUID{worker, uuid.Nil} { // uuid.Nil: events published before closed_by existed
		doc, err := CashClosePDF(contracts.CashSessionClosed{CashSessionID: uuid.New(), OpenedBy: worker, ClosedBy: closedBy, Currency: "PEN"})
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(doc, []byte("propietario")) {
			t.Fatalf("closed by %s: only an owner's close is labelled", closedBy)
		}
	}
}

func TestCashClosePDFShowsYapePlinApartFromTheCash(t *testing.T) {
	doc, err := CashClosePDF(contracts.CashSessionClosed{
		CashSessionID: uuid.New(), OpenedBy: uuid.New(), Currency: "PEN",
		CashSalesAmount: 4500, DigitalSalesAmount: 9000, ExpectedAmount: 9500, DeclaredAmount: 9500,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Ventas en efectivo: S/ 45.00", "Ventas Yape/Plin \\(no son efectivo\\): S/ 90.00", "Efectivo esperado: S/ 95.00"} {
		if !bytes.Contains(doc, []byte(want)) {
			t.Errorf("the X close PDF lacks %q", want)
		}
	}
}
