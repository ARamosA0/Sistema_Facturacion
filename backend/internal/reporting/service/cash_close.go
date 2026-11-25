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

// Documents builds the X and Z closing documents and hands out their download links.
type Documents struct {
	pool  *pgxpool.Pool
	store Storage
}

func NewDocuments(pool *pgxpool.Pool, store Storage) *Documents {
	return &Documents{pool: pool, store: store}
}

// Consume builds a closing PDF from the cash_session_closed (X) or
// business_day_closed (Z) snapshot and stores it. Redelivery rewrites the
// same object and keeps the first row.
func (d *Documents) Consume(ctx context.Context, e contracts.Event) error {
	switch e.Name {
	case contracts.EventCashSessionClosed:
		return d.storeCashClose(ctx, e)
	case contracts.EventBusinessDayClosed:
		return d.storeZClose(ctx, e)
	}
	return nil
}

func (d *Documents) storeCashClose(ctx context.Context, e contracts.Event) error {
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
	return repository.InsertCashCloseDocument(ctx, d.pool, e.OrganizationID, c.CashSessionID, c.PointOfSaleID, key, closer(c), c.ClosedAt)
}

// CashClosePDF renders the closing snapshot; times in Peru time.
// shortcut: shows IDs, not names; add a directory contract when owners ask for names.
func CashClosePDF(c contracts.CashSessionClosed) ([]byte, error) {
	lines := []string{"Caja: " + c.CashSessionID.String()}
	if c.BusinessDayID.Valid {
		lines = append(lines, "Día operativo: "+c.BusinessDayID.UUID.String())
	}
	lines = append(lines,
		"Punto de venta: "+c.PointOfSaleID.String(),
		"Cajero: "+c.OpenedBy.String(),
	)
	if closer(c) != c.OpenedBy { // only an owner closes another's register
		lines = append(lines, "Cerrada por el propietario: "+c.ClosedBy.String())
	}
	return pdf.Text("Cierre de caja (X)", append(lines,
		"Apertura: "+peru(c.OpenedAt)+" (hora de Perú)",
		"Cierre: "+peru(c.ClosedAt)+" (hora de Perú)",
		"",
		fmt.Sprintf("Ventas: %d (%d pasajeros)", c.SalesCount, c.PassengerCount),
		"Monto inicial: "+soles(c.OpeningAmount),
		"Ventas en efectivo: "+soles(c.CashSalesAmount),
		"Ventas Yape/Plin (no son efectivo): "+soles(c.DigitalSalesAmount),
		"Efectivo esperado: "+soles(c.ExpectedAmount),
		"Efectivo declarado: "+soles(c.DeclaredAmount),
		"Diferencia: "+difference(c.DifferenceAmount),
	))
}

// peru prints t as a Peru date and time.
func peru(t time.Time) string { return t.In(lima).Format("02/01/2006 15:04") }

// difference labels a cash count difference as shortage or surplus.
func difference(cents int64) string {
	switch {
	case cents < 0:
		return soles(cents) + " (faltante)"
	case cents > 0:
		return soles(cents) + " (sobrante)"
	}
	return soles(cents)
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
	return d.status(ctx, p, orgID, func() (model.CashCloseDocument, error) {
		return repository.FindDocumentBySession(ctx, d.pool, orgID, sessionID)
	})
}

// status is "pending" while find finds no document yet.
func (d *Documents) status(ctx context.Context, p contracts.Principal, orgID uuid.UUID, find func() (model.CashCloseDocument, error)) (model.CashCloseStatus, error) {
	doc, err := d.authorizedDocument(ctx, p, orgID, find)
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
// organization; a worker only the last X close it did and the Z it did while
// that is its point's latest.
func (d *Documents) authorizedDocument(ctx context.Context, p contracts.Principal, orgID uuid.UUID, find func() (model.CashCloseDocument, error)) (model.CashCloseDocument, error) {
	if p.Role != contracts.RoleWorker {
		if err := authorizeReports(p, orgID); err != nil {
			return model.CashCloseDocument{}, err
		}
		return find()
	}
	if err := p.AuthorizeOrganization(orgID); err != nil {
		return model.CashCloseDocument{}, err
	}
	doc, err := find()
	if err != nil {
		return model.CashCloseDocument{}, err
	}
	if !p.PointOfSaleID.Valid || doc.ClosedBy != (uuid.NullUUID{UUID: p.UserID, Valid: true}) {
		return model.CashCloseDocument{}, contracts.ErrForbidden
	}
	var latest model.CashCloseDocument
	if doc.CashSessionID.Valid {
		latest, err = repository.LatestXClosedBy(ctx, d.pool, orgID, p.UserID)
	} else {
		latest, err = repository.LatestZOfPoint(ctx, d.pool, orgID, p.PointOfSaleID.UUID)
	}
	if err != nil {
		return model.CashCloseDocument{}, err
	}
	if latest.ID != doc.ID {
		return model.CashCloseDocument{}, contracts.ErrForbidden
	}
	return doc, nil
}
