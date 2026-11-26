package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/pdf"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/repository"
)

// storeZClose renders the Z from its snapshot and the day's sales projection.
// The worker delivers events in order and stops on a failure, so every sale
// of the day is already projected when its Z arrives.
// shortcut: that order is occurred_at from one API clock and one worker; with
// several API replicas or workers, build the Z once its sales are projected.
func (d *Documents) storeZClose(ctx context.Context, e contracts.Event) error {
	var z contracts.BusinessDayClosed
	if err := json.Unmarshal(e.Payload, &z); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	rows, err := repository.DailySales(ctx, d.pool, e.OrganizationID, z.BusinessDayID)
	if err != nil {
		return err
	}
	doc, err := ZClosePDF(z, rows)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("organizations/%s/z-closes/%s.pdf", e.OrganizationID, z.BusinessDayID)
	if err := d.store.Put(ctx, key, doc, "application/pdf"); err != nil {
		return err
	}
	return repository.InsertZCloseDocument(ctx, d.pool, e.OrganizationID, z.BusinessDayID, z.PointOfSaleID, key, z.ClosedBy, z.ClosedAt)
}

// ZClosePDF renders the day's X closes, its totals and its sales by
// departure. A busy day is cut to one page: failing would stop the worker.
// shortcut: shows IDs, not names, and one page; paginate when platform/pdf supports pages.
func ZClosePDF(z contracts.BusinessDayClosed, rows []model.DailySalesRow) ([]byte, error) {
	lines := []string{
		"Día operativo: " + z.BusinessDayID.String(),
		"Punto de venta: " + z.PointOfSaleID.String(),
		"Apertura: " + peru(z.OpenedAt) + " (hora de Perú) por " + z.OpenedBy.String(),
		"Cierre: " + peru(z.ClosedAt) + " (hora de Perú) por " + z.ClosedBy.String(),
		"",
	}
	var digital int64
	for i, x := range z.Shifts {
		lines = append(lines,
			fmt.Sprintf("Turno %d: %s, %s a %s", i+1, x.OpenedBy, peru(x.OpenedAt), peru(x.ClosedAt)),
			fmt.Sprintf("  Inicial %s · Ventas %s · Esperado %s", soles(x.OpeningAmount), soles(x.CashSalesAmount), soles(x.ExpectedAmount)),
			fmt.Sprintf("  Declarado %s · Diferencia %s", soles(x.DeclaredAmount), difference(x.DifferenceAmount)))
		if x.DigitalSalesAmount > 0 {
			lines = append(lines, "  Yape/Plin (no son efectivo) "+soles(x.DigitalSalesAmount))
		}
		digital += x.DigitalSalesAmount
	}
	var byDeparture int64
	for _, r := range rows {
		byDeparture += r.TotalAmount
	}
	lines = append(lines, "",
		fmt.Sprintf("Ventas del día: %d (%d pasajeros)", z.SalesCount, z.PassengerCount),
		"Ventas en efectivo: "+soles(z.CashSalesAmount),
		"Ventas Yape/Plin (no son efectivo): "+soles(digital),
		"Efectivo esperado: "+soles(z.ExpectedAmount),
		"Efectivo declarado: "+soles(z.DeclaredAmount),
		"Diferencia: "+difference(z.DifferenceAmount),
		"Total por salidas: "+soles(byDeparture),
		"", "Ventas por salida:")
	for _, r := range rows {
		departure := "—"
		if r.DepartureAt != nil {
			departure = peru(*r.DepartureAt)
		}
		lines = append(lines, fmt.Sprintf("%s - %s · %s · %d ventas, %d pasajeros, %s",
			r.RouteOrigin, r.RouteDestination, departure, r.SalesCount, r.PassengerCount, soles(r.TotalAmount)))
	}
	if len(lines) > pdf.MaxLines {
		cut := len(lines) - (pdf.MaxLines - 1)
		lines = append(lines[:pdf.MaxLines-1], fmt.Sprintf("… y %d líneas más: ver Reporte diario", cut))
	}
	return pdf.Text("Cierre Z del día operativo", lines)
}

// DayStatus says whether a business day's Z document is ready.
func (d *Documents) DayStatus(ctx context.Context, p contracts.Principal, orgID, dayID uuid.UUID) (model.CashCloseStatus, error) {
	return d.status(ctx, p, orgID, func() (model.CashCloseDocument, error) {
		return repository.FindDocumentByDay(ctx, d.pool, orgID, dayID)
	})
}
