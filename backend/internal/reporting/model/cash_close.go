package model

import "github.com/google/uuid"

// CashCloseDocument is an X close (CashSessionID set) or a Z close document.
// Field order matches the repository's column order.
type CashCloseDocument struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	CashSessionID  uuid.NullUUID
	PointOfSaleID  uuid.UUID
	ObjectKey      string
	ClosedBy       uuid.NullUUID // null on documents stored before it was kept
}

const (
	DocumentPending = "pending"
	DocumentReady   = "ready"
)

// CashCloseStatus is "pending" until the worker stores the closing document (X or Z).
type CashCloseStatus struct {
	Status     string     `json:"status"`
	DocumentID *uuid.UUID `json:"document_id"`
}
