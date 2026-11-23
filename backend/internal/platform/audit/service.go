// Package audit records sensitive actions in an append-only log.
package audit

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
)

// Event describes one sensitive action. Nil UUIDs and empty optional strings
// are stored as NULL (e.g. a system actor or an action without organization).
// Before/After must never contain secrets such as passwords or credentials.
type Event struct {
	OrganizationID uuid.UUID
	ActorID        uuid.UUID
	Action         string
	ResourceType   string
	ResourceID     string
	RequestID      string
	Origin         string // client IP or internal component name
	Before         json.RawMessage
	After          json.RawMessage
}

type Service struct {
	db Execer
}

// NewService accepts a pool or a transaction, so callers can record the event
// atomically with the change it describes.
func NewService(db Execer) *Service { return &Service{db: db} }

func (s *Service) Record(ctx context.Context, e Event) error {
	if err := e.validate(); err != nil {
		return err
	}
	return insert(ctx, s.db, e)
}

func (e Event) validate() error {
	var errs []error
	if e.Action == "" {
		errs = append(errs, errors.New("audit: action is required"))
	}
	if e.ResourceType == "" {
		errs = append(errs, errors.New("audit: resource type is required"))
	}
	if e.Origin == "" {
		errs = append(errs, errors.New("audit: origin is required"))
	}
	if len(e.Before) > 0 && !json.Valid(e.Before) {
		errs = append(errs, errors.New("audit: before is not valid JSON"))
	}
	if len(e.After) > 0 && !json.Valid(e.After) {
		errs = append(errs, errors.New("audit: after is not valid JSON"))
	}
	return errors.Join(errs...)
}
