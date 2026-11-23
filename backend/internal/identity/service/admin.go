package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

// CreateAdmin creates a platform admin. It is only reachable from the
// internal command line, never from the public API.
func (s *Service) CreateAdmin(ctx context.Context, email, password string) (model.User, error) {
	u := model.User{Email: normalizeEmail(email), Role: model.RoleAdmin}
	hash, err := validateCredentials(u.Email, password)
	if err != nil {
		return model.User{}, err
	}
	ctx = audit.WithRequestMeta(ctx, audit.RequestMeta{Origin: "cli"})
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if u, err = repository.InsertUser(ctx, tx, u, hash); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, model.Principal{}, uuid.NullUUID{}, "admin.created", "user", u.ID,
			map[string]any{"email": u.Email, "role": u.Role}))
	})
	return u, err
}

// RecordAdminAccess audits an admin reading data of an organization.
func (s *Service) RecordAdminAccess(ctx context.Context, p model.Principal, orgID uuid.UUID, method, path string) error {
	return audit.NewService(s.pool).Record(ctx, event(ctx, p, some(orgID), "admin.organization_accessed", "http_request",
		orgID, map[string]string{"method": method, "path": path}))
}
