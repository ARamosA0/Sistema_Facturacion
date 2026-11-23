// Package contracts holds the messages modules exchange. It is the only
// coupling allowed between domains, so it stays free of domain logic.
package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Event is a domain event as stored in the outbox and published to consumers.
type Event struct {
	ID             uuid.UUID       `json:"id"`
	Name           string          `json:"name"`
	OrganizationID uuid.UUID       `json:"organization_id"`
	AggregateID    uuid.UUID       `json:"aggregate_id"`
	OccurredAt     time.Time       `json:"occurred_at"`
	Payload        json.RawMessage `json:"payload"`
	CorrelationID  string          `json:"correlation_id"`
}

// NewEvent builds an event whose payload is a typed struct marshalled to a
// JSON object; IDs belong in typed uuid fields, never as loose strings.
func NewEvent(name string, organizationID, aggregateID uuid.UUID, correlationID string, payload any) (Event, error) {
	if name == "" || organizationID == uuid.Nil || aggregateID == uuid.Nil {
		return Event{}, errors.New("contracts: event name, organization and aggregate are required")
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	if !bytes.HasPrefix(raw, []byte("{")) {
		return Event{}, errors.New("contracts: event payload must be a JSON object")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Event{}, err
	}
	return Event{
		ID: id, Name: name, OrganizationID: organizationID, AggregateID: aggregateID,
		OccurredAt: time.Now().UTC().Truncate(time.Microsecond), // PostgreSQL precision
		Payload:    raw, CorrelationID: correlationID,
	}, nil
}
