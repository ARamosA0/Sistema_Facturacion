package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/pdf"
)

// Consume creates the document of a confirmed sale that asked for one: its
// series, number and idempotency key, in one transaction, pending its issue.
// A redelivered event changes nothing.
func (s *Service) Consume(ctx context.Context, e contracts.Event) error {
	if e.Name != contracts.EventSaleConfirmed {
		return nil
	}
	var sale contracts.SaleConfirmed
	if err := json.Unmarshal(e.Payload, &sale); err != nil {
		return fmt.Errorf("fiscal: sale_confirmed %s: %w", e.ID, err)
	}
	choice := sale.FiscalIssueChoice
	if choice == nil {
		return nil
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if first, err := outbox.FirstDelivery(ctx, tx, "fiscal", e.ID); err != nil || !first {
			return err
		}
		series, number, err := repository.ReserveNumber(ctx, tx, e.OrganizationID, sale.PointOfSaleID, choice.Kind)
		if err != nil {
			return err
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		var name *string
		if choice.CustomerName != "" {
			name = &choice.CustomerName
		}
		return repository.InsertDocument(ctx, tx, repository.Document{
			ID: id, OrganizationID: e.OrganizationID, Kind: choice.Kind, Series: series, Number: number,
			IdempotencyKey: id.String(), CustomerDocument: choice.CustomerDocument, CustomerName: name,
			TotalAmount: sale.TotalAmount, Currency: sale.Currency, IssuedAt: e.OccurredAt,
		}, sale.SaleID, sale.PointOfSaleID)
	})
}

// IssueDue tries the documents whose turn came; the worker runs it periodically.
func (s *Service) IssueDue(ctx context.Context) (int, error) {
	ids, err := repository.DueDocuments(ctx, s.pool, 20)
	if err != nil {
		return 0, err
	}
	var errs []error
	for _, id := range ids {
		if err := s.Issue(ctx, id); err != nil {
			errs = append(errs, fmt.Errorf("document %s: %w", id, err))
		}
	}
	return len(ids), errors.Join(errs...)
}

// Issue submits one document through the organization's issuers in order. An
// issuer that may have received it (no answer, or a crash after sending) is
// asked first; the next issuer is tried only once the previous one is proven
// not to have it. When no issuer can take it, the document waits for a retry
// and the sale stays as it is.
func (s *Service) Issue(ctx context.Context, id uuid.UUID) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	lock := "fiscal_document:" + id.String()
	var mine bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1, 0))`, lock).Scan(&mine); err != nil || !mine {
		return err // another worker is issuing it
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtextextended($1, 0))`, lock)

	doc, err := repository.GetDocument(ctx, s.pool, id)
	if err != nil {
		return err
	}
	if doc.Status != "pending_issue" && doc.Status != "retry_scheduled" {
		return nil
	}
	issuers, err := s.IssuersFor(ctx, doc.OrganizationID)
	if err != nil {
		return err
	}
	byName := map[string]model.Issuer{}
	for _, is := range issuers {
		byName[is.Name()] = is
	}

	// First, the issuers that may already have it.
	open, err := repository.ProvidersThatMayHaveIt(ctx, s.pool, id)
	if err != nil {
		return err
	}
	for _, name := range open {
		is, ok := byName[name]
		if !ok { // disabled since: it cannot be asked, so it cannot be proven not to have it
			return repository.ScheduleRetry(ctx, s.pool, id)
		}
		if done, err := s.ask(ctx, doc, is); done || err != nil {
			return err
		}
	}

	sub := model.Submission{
		IdempotencyKey: doc.IdempotencyKey, Kind: doc.Kind, Series: doc.Series, Number: doc.Number,
		CustomerDocument: doc.CustomerDocument, TotalAmount: doc.TotalAmount, Currency: doc.Currency, IssuedAt: doc.IssuedAt,
	}
	if doc.CustomerName != nil {
		sub.CustomerName = *doc.CustomerName
	}
	request, _ := json.Marshal(sub)
	hash := sha256.Sum256(request)
	for _, is := range issuers {
		if err := repository.RecordSent(ctx, s.pool, id, is.Name(), hex.EncodeToString(hash[:])); err != nil {
			return err
		}
		res, err := is.Submit(ctx, sub)
		switch {
		case err == nil:
			return s.settle(ctx, doc, is.Name(), res)
		case errors.Is(err, model.ErrUnavailable):
			if err := repository.SettleAttempts(ctx, s.pool, id, is.Name(), "not_sent"); err != nil {
				return err
			}
		default: // no answer: it may have arrived
			if done, err := s.ask(ctx, doc, is); done || err != nil {
				return err
			}
		}
	}
	return repository.ScheduleRetry(ctx, s.pool, id)
}

// ask settles the document if the issuer has it. done=false only when the
// issuer is proven not to have it; when that cannot be known, the document
// waits for a retry (done=true) and no other issuer is tried.
func (s *Service) ask(ctx context.Context, doc repository.Document, is model.Issuer) (bool, error) {
	found, err := is.FindByIdempotencyKey(ctx, doc.IdempotencyKey)
	switch {
	case err != nil:
		return true, repository.ScheduleRetry(ctx, s.pool, doc.ID)
	case found.Found:
		return true, s.settle(ctx, doc, is.Name(), found.Result)
	}
	return false, repository.SettleAttempts(ctx, s.pool, doc.ID, is.Name(), "not_received")
}

// settle records the issuer's final answer. An accepted document keeps its XML,
// CDR and PDF under keys of its own, written once.
func (s *Service) settle(ctx context.Context, doc repository.Document, provider string, res model.Result) error {
	if !res.Accepted {
		return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			if err := repository.SettleAttempts(ctx, tx, doc.ID, provider, "rejected"); err != nil {
				return err
			}
			return repository.Reject(ctx, tx, doc.ID, res.Reason)
		})
	}
	name := doc.Series + "-" + fmt.Sprintf("%08d", doc.Number)
	prefix := "organizations/" + doc.OrganizationID.String() + "/fiscal-documents/" + doc.ID.String() + "/" + name
	printed, err := documentPDF(doc, name, provider)
	if err != nil {
		return err
	}
	for key, file := range map[string]struct {
		data []byte
		kind string
	}{prefix + ".xml": {res.XML, "application/xml"}, prefix + "-cdr.xml": {res.CDR, "application/xml"}, prefix + ".pdf": {printed, "application/pdf"}} {
		if err := s.Files.Put(ctx, key, file.data, file.kind); err != nil {
			return err // the attempt stays open: the next run asks the issuer again
		}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.SettleAttempts(ctx, tx, doc.ID, provider, "accepted"); err != nil {
			return err
		}
		return repository.Accept(ctx, tx, doc.ID, provider, prefix+".xml", prefix+"-cdr.xml", prefix+".pdf")
	})
}

// documentPDF prints the accepted document. shortcut: one text page without
// the issuer's own data; use the issuer's representation once one is certified.
func documentPDF(doc repository.Document, name, provider string) ([]byte, error) {
	title := map[string]string{"boleta": "Boleta de venta electrónica", "factura": "Factura electrónica"}[doc.Kind]
	customer := "DNI " + doc.CustomerDocument
	if doc.Kind == "factura" {
		customer = "RUC " + doc.CustomerDocument
	}
	lines := []string{name, "Cliente: " + customer}
	if doc.CustomerName != nil {
		lines = append(lines, "Razón social: "+*doc.CustomerName)
	}
	return pdf.Text(title, append(lines,
		"Emitido: "+doc.IssuedAt.Format("02/01/2006"),
		"Total: S/ "+strconv.FormatFloat(float64(doc.TotalAmount)/100, 'f', 2, 64),
		"Aceptado por: "+provider,
	))
}
