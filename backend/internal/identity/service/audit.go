package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

func event(ctx context.Context, actor model.Principal, org uuid.NullUUID, action, resourceType string, resourceID uuid.UUID, after any) audit.Event {
	m := audit.RequestMetaFrom(ctx)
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

// changed is an audit event that records the value before and after.
func changed(ctx context.Context, actor model.Principal, org uuid.NullUUID, action, resourceType string, resourceID uuid.UUID, before, after any) audit.Event {
	e := event(ctx, actor, org, action, resourceType, resourceID, after)
	e.Before, _ = json.Marshal(before)
	return e
}
