package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

// RequestMeta carries audit context for the current request.
type RequestMeta struct {
	RequestID string
	Origin    string
}

type metaKey struct{}

func WithRequestMeta(ctx context.Context, m RequestMeta) context.Context {
	return context.WithValue(ctx, metaKey{}, m)
}

func requestMeta(ctx context.Context) RequestMeta {
	m, _ := ctx.Value(metaKey{}).(RequestMeta)
	if m.Origin == "" {
		m.Origin = "internal"
	}
	return m
}

func event(ctx context.Context, actor model.Principal, org uuid.NullUUID, action, resourceType string, resourceID uuid.UUID, after any) audit.Event {
	m := requestMeta(ctx)
	e := audit.Event{
		ActorID: actor.UserID, Action: action, ResourceType: resourceType,
		ResourceID: resourceID.String(), RequestID: m.RequestID, Origin: m.Origin,
	}
	if org.Valid {
		e.OrganizationID = org.UUID
	}
	if after != nil {
		e.After, _ = json.Marshal(after)
	}
	return e
}
