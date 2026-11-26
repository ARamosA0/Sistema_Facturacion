package service

import (
	"bytes"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/pdf"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

func zClose(opened time.Time) contracts.BusinessDayClosed {
	return contracts.BusinessDayClosed{
		BusinessDayID: uuid.New(), PointOfSaleID: uuid.New(), OpenedBy: uuid.New(), ClosedBy: uuid.New(),
		OpenedAt: opened, ClosedAt: opened.Add(16 * time.Hour), // midnight in Lima: still the same day
		Shifts: []contracts.CashSessionClosed{
			{CashSessionID: uuid.New(), OpenedBy: uuid.New(), OpenedAt: opened, ClosedAt: opened.Add(8 * time.Hour),
				OpeningAmount: 5000, CashSalesAmount: 9000, ExpectedAmount: 14000, DeclaredAmount: 13500, DifferenceAmount: -500,
				SalesCount: 1, PassengerCount: 2, Currency: "PEN"},
			{CashSessionID: uuid.New(), OpenedBy: uuid.New(), OpenedAt: opened.Add(8 * time.Hour), ClosedAt: opened.Add(16 * time.Hour),
				CashSalesAmount: 4500, ExpectedAmount: 4500, DeclaredAmount: 4500, SalesCount: 1, PassengerCount: 1, Currency: "PEN"},
		},
		CashSalesAmount: 13500, ExpectedAmount: 18500, DeclaredAmount: 18000, DifferenceAmount: -500,
		SalesCount: 2, PassengerCount: 3, Currency: "PEN",
	}
}

func salesRow(departureAt time.Time, total int64) model.DailySalesRow {
	return model.DailySalesRow{
		PointOfSaleID: uuid.New(), RouteID: uuid.New(), DepartureID: uuid.New(), PaymentMethod: "cash",
		SalesCount: 2, PassengerCount: 3, TotalAmount: total, RouteOrigin: "Lima", RouteDestination: "Ica", DepartureAt: &departureAt,
	}
}

func TestZClosePDFListsShiftsTotalsAndSales(t *testing.T) {
	opened, _ := time.Parse(time.RFC3339, "2026-11-23T13:00:00Z")
	z := zClose(opened)
	doc, err := ZClosePDF(z, []model.DailySalesRow{salesRow(opened.Add(48*time.Hour), 13500)})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"%PDF-1.4", "Cierre Z", z.BusinessDayID.String(), z.PointOfSaleID.String(), z.Shifts[0].OpenedBy.String(),
		"Apertura: 23/11/2026 08:00", "Cierre: 24/11/2026 00:00", // Peru time
		"Turno 1:", "Turno 2:", "Ventas del d\xeda: 2 \\(3 pasajeros\\)", "Ventas en efectivo: S/ 135.00",
		"Efectivo esperado: S/ 185.00", "Efectivo declarado: S/ 180.00", "Diferencia: -S/ 5.00 \\(faltante\\)",
		"Total por salidas: S/ 135.00", "Lima - Ica \xb7 25/11/2026 08:00 \xb7 2 ventas, 3 pasajeros, S/ 135.00",
	} {
		if !bytes.Contains(doc, []byte(want)) {
			t.Errorf("PDF lacks %q", want)
		}
	}
}

// A failing document would stop the worker's queue, so a busy day is cut to one page.
func TestZClosePDFFitsOnePageWithManyDepartures(t *testing.T) {
	opened, _ := time.Parse(time.RFC3339, "2026-11-23T13:00:00Z")
	rows := make([]model.DailySalesRow, 60)
	for i := range rows {
		rows[i] = salesRow(opened.Add(time.Duration(i)*time.Hour), 4500)
	}
	doc, err := ZClosePDF(zClose(opened), rows)
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(doc, []byte(" Tj T*")); n > pdf.MaxLines || !bytes.Contains(doc, []byte("ver Reporte diario")) {
		t.Fatalf("%d lines (max %d); want the cut notice", n, pdf.MaxLines)
	}
	if !bytes.Contains(doc, []byte("Total por salidas: S/ 2700.00")) {
		t.Errorf("the total must cover every departure, also the ones cut")
	}
}

// Helvetica 11pt fits about 90 characters between the margins: the shift's
// difference, the key number of a Z, must not run off the page.
func TestZClosePDFShiftDifferenceFitsThePageWidth(t *testing.T) {
	opened, _ := time.Parse(time.RFC3339, "2026-11-23T13:00:00Z")
	z := zClose(opened)
	z.Shifts[0].OpeningAmount, z.Shifts[0].CashSalesAmount, z.Shifts[0].ExpectedAmount = 1_000_000, 9_999_900, 10_999_900
	z.Shifts[0].DeclaredAmount, z.Shifts[0].DifferenceAmount = 10_999_000, -900
	doc, err := ZClosePDF(z, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(doc, []byte("(  Declarado S/ 109990.00 \xb7 Diferencia -S/ 9.00 \\(faltante\\)) Tj")) {
		t.Fatal("the shift's declared cash and difference must have a line of their own")
	}
	for _, line := range bytes.Split(doc, []byte(" Tj")) {
		if i := bytes.LastIndexByte(line, '('); i >= 0 && len(line)-i > 90 {
			t.Errorf("line too wide for the page: %s", line[i:])
		}
	}
}

func TestZClosePDFShowsYapePlinApartFromTheCash(t *testing.T) {
	opened, _ := time.Parse(time.RFC3339, "2026-11-23T13:00:00Z")
	z := zClose(opened)
	z.Shifts[1].DigitalSalesAmount = 9000
	doc, err := ZClosePDF(z, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Ventas en efectivo: S/ 135.00", "Ventas Yape/Plin \\(no son efectivo\\): S/ 90.00", "Efectivo esperado: S/ 185.00"} {
		if !bytes.Contains(doc, []byte(want)) {
			t.Errorf("the Z PDF lacks %q", want)
		}
	}
	if n := bytes.Count(doc, []byte("(  Yape/Plin \\(no son efectivo\\) S/ 90.00) Tj")); n != 1 {
		t.Fatalf("%d shift lines with Yape/Plin; want one, for the shift that charged it", n)
	}
}
