package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

func (s *Service) CreateWorker(ctx context.Context, p model.Principal, orgID uuid.UUID, in model.CreateWorkerInput) (model.User, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return model.User{}, err
	}
	if in.PointOfSaleID == uuid.Nil {
		return model.User{}, model.ValidationError{Field: "point_of_sale_id"}
	}
	w := model.User{Email: normalizeEmail(in.Email), Role: model.RoleWorker, PointOfSaleID: some(in.PointOfSaleID)}
	return s.createUser(ctx, p, orgID, w, in.Password, in.Profile, "worker.created")
}
