package model

import "github.com/google/uuid"

// CashCloseDocument field order matches the repository's column order.
type CashCloseDocument struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	CashSessionID  uuid.UUID
	PointOfSaleID  uuid.UUID
	ObjectKey      string
}

const (
	DocumentPending = "pending"
	DocumentReady   = "ready"
)

// CashCloseStatus is "pending" until the worker stores the closing document.
type CashCloseStatus struct {
	Status     string     `json:"status"`
	DocumentID *uuid.UUID `json:"document_id"`
}
