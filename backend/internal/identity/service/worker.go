package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

func (s *Service) CreateWorker(ctx context.Context, p model.Principal, orgID uuid.UUID, in model.CreateWorkerInput) (model.User, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return model.User{}, err
	}
	w := model.User{Email: normalizeEmail(in.Email), Role: model.RoleWorker, OrganizationID: some(orgID), PointOfSaleID: some(in.PointOfSaleID)}
	if in.PointOfSaleID == uuid.Nil {
		return model.User{}, model.ValidationError{Field: "point_of_sale_id"}
	}
	hash, err := validateCredentials(w.Email, in.Password)
	if err != nil {
		return model.User{}, err
	}
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if w, err = repository.InsertUser(ctx, tx, w, hash); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, some(orgID), "worker.created", "user", w.ID,
			map[string]any{"email": w.Email, "role": w.Role, "point_of_sale_id": w.PointOfSaleID}))
	})
	return w, err
}
