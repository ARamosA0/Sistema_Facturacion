package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

// Document is a CPE as the issuing job reads it.
type Document struct {
	ID               uuid.UUID
	OrganizationID   uuid.UUID
	Kind             string
	Series           string
	Number           int64
	IdempotencyKey   string
	CustomerDocument string
	CustomerName     *string
	TotalAmount      int64
	Currency         string
	IssuedAt         time.Time
	Status           string
	Attempts         int
}

// ReserveNumber takes the next number of the point's series for kind,
// creating the series on the point's first document: B001/F001 for the
// organization's first point, then B002/F002. The row lock serializes numbers.
func ReserveNumber(ctx context.Context, tx pgx.Tx, orgID, posID uuid.UUID, kind string) (string, int64, error) {
	prefix := map[string]string{"boleta": "B", "factura": "F"}[kind]
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "fiscal_series:"+orgID.String()+":"+kind); err != nil {
		return "", 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO fiscal_series (organization_id, point_of_sale_id, kind, series)
		SELECT $1, $2, $3, $4 || lpad((count(*) + 1)::text, 3, '0') FROM fiscal_series WHERE organization_id = $1 AND kind = $3
		ON CONFLICT (organization_id, point_of_sale_id, kind) DO NOTHING`, orgID, posID, kind, prefix); err != nil {
		return "", 0, err
	}
	var series string
	var number int64
	err := tx.QueryRow(ctx, `
		UPDATE fiscal_series SET next_number = next_number + 1
		WHERE organization_id = $1 AND point_of_sale_id = $2 AND kind = $3
		RETURNING series, next_number - 1`, orgID, posID, kind).Scan(&series, &number)
	return series, number, err
}

func InsertDocument(ctx context.Context, tx pgx.Tx, d Document, saleID, posID uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO fiscal_documents (id, organization_id, sale_id, point_of_sale_id, kind, series, number, idempotency_key,
			customer_document, customer_name, total_amount, currency, issued_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		d.ID, d.OrganizationID, saleID, posID, d.Kind, d.Series, d.Number, d.IdempotencyKey,
		d.CustomerDocument, d.CustomerName, d.TotalAmount, d.Currency, d.IssuedAt)
	return err
}

// DueDocuments lists documents waiting for an issuer, of every organization.
func DueDocuments(ctx context.Context, q querier, limit int) ([]uuid.UUID, error) {
	rows, err := q.Query(ctx, `SELECT id FROM fiscal_documents
		WHERE status IN ('pending_issue', 'retry_scheduled') AND next_attempt_at <= now()
		ORDER BY next_attempt_at LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func GetDocument(ctx context.Context, q querier, id uuid.UUID) (Document, error) {
	var d Document
	err := q.QueryRow(ctx, `SELECT id, organization_id, kind, series, number, idempotency_key, customer_document, customer_name,
			total_amount, currency, issued_at, status, attempts
		FROM fiscal_documents WHERE id = $1`, id).Scan(&d.ID, &d.OrganizationID, &d.Kind, &d.Series, &d.Number,
		&d.IdempotencyKey, &d.CustomerDocument, &d.CustomerName, &d.TotalAmount, &d.Currency, &d.IssuedAt, &d.Status, &d.Attempts)
	return d, err
}

// ProvidersThatMayHaveIt are the issuers sent the document without a final answer yet.
func ProvidersThatMayHaveIt(ctx context.Context, q querier, id uuid.UUID) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT DISTINCT provider FROM fiscal_document_attempts WHERE document_id = $1 AND outcome = 'sent'`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// RecordSent writes, and commits, that the document is about to leave for provider.
func RecordSent(ctx context.Context, q execer, id uuid.UUID, provider, requestHash string) error {
	_, err := q.Exec(ctx, `INSERT INTO fiscal_document_attempts (document_id, provider, outcome, request_hash)
		VALUES ($1, $2, 'sent', $3)`, id, provider, requestHash)
	return err
}

// SettleAttempts turns the provider's open attempts into outcome.
func SettleAttempts(ctx context.Context, q execer, id uuid.UUID, provider, outcome string) error {
	_, err := q.Exec(ctx, `UPDATE fiscal_document_attempts SET outcome = $3
		WHERE document_id = $1 AND provider = $2 AND outcome = 'sent'`, id, provider, outcome)
	return err
}

func Accept(ctx context.Context, q execer, id uuid.UUID, provider, xmlKey, cdrKey, pdfKey string) error {
	_, err := q.Exec(ctx, `UPDATE fiscal_documents SET status = 'accepted', accepted_by = $2, xml_key = $3, cdr_key = $4, pdf_key = $5
		WHERE id = $1`, id, provider, xmlKey, cdrKey, pdfKey)
	return err
}

func Reject(ctx context.Context, q execer, id uuid.UUID, reason string) error {
	_, err := q.Exec(ctx, `UPDATE fiscal_documents SET status = 'rejected', rejection_reason = $2 WHERE id = $1`, id, reason)
	return err
}

// ScheduleRetry waits 1, 2, 4… minutes, at most an hour, before trying again.
func ScheduleRetry(ctx context.Context, q execer, id uuid.UUID) error {
	_, err := q.Exec(ctx, `UPDATE fiscal_documents SET status = 'retry_scheduled', attempts = attempts + 1,
		next_attempt_at = now() + least(power(2, attempts), 60) * interval '1 minute' WHERE id = $1`, id)
	return err
}

// DocumentStatus is a sale's document as the counter follows it.
type DocumentStatus struct {
	Kind   string `json:"kind"`
	Series string `json:"series"`
	Number int64  `json:"number"`
	Status string `json:"status"`
}

// DocumentOfSale is the sale's document; posID nil reads any point's.
func DocumentOfSale(ctx context.Context, q querier, orgID, saleID uuid.UUID, posID *uuid.UUID) (DocumentStatus, error) {
	var d DocumentStatus
	err := q.QueryRow(ctx, `SELECT kind, series, number, status FROM fiscal_documents
		WHERE organization_id = $1 AND sale_id = $2 AND ($3::uuid IS NULL OR point_of_sale_id = $3)`, orgID, saleID, posID).
		Scan(&d.Kind, &d.Series, &d.Number, &d.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, contracts.ErrNotFound
	}
	return d, err
}

// DocumentRow is a document as the owner's history lists it.
type DocumentRow struct {
	ID               uuid.UUID `json:"id"`
	SaleID           uuid.UUID `json:"sale_id"`
	PointOfSaleID    uuid.UUID `json:"point_of_sale_id"`
	Kind             string    `json:"kind"`
	Series           string    `json:"series"`
	Number           int64     `json:"number"`
	CustomerDocument string    `json:"customer_document"`
	CustomerName     *string   `json:"customer_name"`
	TotalAmount      int64     `json:"total_amount"`
	Currency         string    `json:"currency"`
	IssuedAt         time.Time `json:"issued_at"`
	Status           string    `json:"status"`
	RejectionReason  *string   `json:"rejection_reason"`
}

// ListDocuments lists the organization's documents issued in [from, to), newest first.
func ListDocuments(ctx context.Context, q querier, orgID uuid.UUID, from, to time.Time) ([]DocumentRow, error) {
	rows, err := q.Query(ctx, `SELECT id, sale_id, point_of_sale_id, kind, series, number, customer_document, customer_name,
			total_amount, currency, issued_at, status, rejection_reason
		FROM fiscal_documents WHERE organization_id = $1 AND issued_at >= $2 AND issued_at < $3
		ORDER BY issued_at DESC, series, number DESC`, orgID, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[DocumentRow])
}
