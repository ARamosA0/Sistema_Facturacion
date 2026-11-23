package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/pdf"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/repository"
)

// Storage keeps documents; platform/storage implements it on S3.
type Storage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	DownloadURL(ctx context.Context, key string, ttl time.Duration) (string, error)
}

// downloadTTL bounds how long a signed download link works.
const downloadTTL = 5 * time.Minute

// Documents builds cash-close documents and hands out their download links.
type Documents struct {
	pool  *pgxpool.Pool
	store Storage
}

func NewDocuments(pool *pgxpool.Pool, store Storage) *Documents {
	return &Documents{pool: pool, store: store}
}

// Consume builds the closing PDF from the cash_session_closed snapshot and
// stores it. Redelivery rewrites the same object and keeps the first row.
func (d *Documents) Consume(ctx context.Context, e contracts.Event) error {
	if e.Name != contracts.EventCashSessionClosed {
		return nil
	}
	var c contracts.CashSessionClosed
	if err := json.Unmarshal(e.Payload, &c); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	doc, err := CashClosePDF(c)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("organizations/%s/cash-closes/%s.pdf", e.OrganizationID, c.CashSessionID)
	if err := d.store.Put(ctx, key, doc, "application/pdf"); err != nil {
		return err
	}
	return repository.InsertCashCloseDocument(ctx, d.pool, e.OrganizationID, c.CashSessionID, c.PointOfSaleID, key)
}

// CashClosePDF renders the closing snapshot; times in Peru time.
// shortcut: shows IDs, not names; add a directory contract when owners ask for names.
func CashClosePDF(c contracts.CashSessionClosed) ([]byte, error) {
	difference := soles(c.DifferenceAmount)
	switch {
	case c.DifferenceAmount < 0:
		difference += " (faltante)"
	case c.DifferenceAmount > 0:
		difference += " (sobrante)"
	}
	const layout = "02/01/2006 15:04"
	return pdf.Text("Cierre de caja", []string{
		"Caja: " + c.CashSessionID.String(),
		"Punto de venta: " + c.PointOfSaleID.String(),
		"Cajero: " + c.OpenedBy.String(),
		"Apertura: " + c.OpenedAt.In(lima).Format(layout) + " (hora de Perú)",
		"Cierre: " + c.ClosedAt.In(lima).Format(layout) + " (hora de Perú)",
		"",
		fmt.Sprintf("Ventas: %d (%d pasajeros)", c.SalesCount, c.PassengerCount),
		"Monto inicial: " + soles(c.OpeningAmount),
		"Ventas en efectivo: " + soles(c.CashSalesAmount),
		"Efectivo esperado: " + soles(c.ExpectedAmount),
		"Efectivo declarado: " + soles(c.DeclaredAmount),
		"Diferencia: " + difference,
	})
}

func soles(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%sS/ %d.%02d", sign, cents/100, cents%100)
}

// Status says whether a session's closing document is ready.
func (d *Documents) Status(ctx context.Context, p contracts.Principal, orgID, sessionID uuid.UUID) (model.CashCloseStatus, error) {
	doc, err := d.authorizedDocument(ctx, p, orgID, func() (model.CashCloseDocument, error) {
		return repository.FindDocumentBySession(ctx, d.pool, orgID, sessionID)
	})
	if errors.Is(err, contracts.ErrNotFound) {
		return model.CashCloseStatus{Status: model.DocumentPending}, nil
	}
	if err != nil {
		return model.CashCloseStatus{}, err
	}
	return model.CashCloseStatus{Status: model.DocumentReady, DocumentID: &doc.ID}, nil
}

// DownloadURL returns a short-lived signed link to the document.
func (d *Documents) DownloadURL(ctx context.Context, p contracts.Principal, orgID, documentID uuid.UUID) (string, error) {
	doc, err := d.authorizedDocument(ctx, p, orgID, func() (model.CashCloseDocument, error) {
		return repository.FindDocument(ctx, d.pool, orgID, documentID)
	})
	if err != nil {
		return "", err
	}
	return d.store.DownloadURL(ctx, doc.ObjectKey, downloadTTL)
}

// authorizedDocument lets owners and admins read every document of the
// organization and a worker only those of its own point of sale.
func (d *Documents) authorizedDocument(ctx context.Context, p contracts.Principal, orgID uuid.UUID, find func() (model.CashCloseDocument, error)) (model.CashCloseDocument, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleAdmin, contracts.RoleOwner, contracts.RoleWorker); err != nil {
		return model.CashCloseDocument{}, err
	}
	doc, err := find()
	if err != nil {
		return model.CashCloseDocument{}, err
	}
	if p.Role == contracts.RoleWorker && (!p.PointOfSaleID.Valid || p.PointOfSaleID.UUID != doc.PointOfSaleID) {
		return model.CashCloseDocument{}, contracts.ErrForbidden
	}
	return doc, nil
}
