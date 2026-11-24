package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

// ListUsers lists the organization's users, or one point's, for owners and admins.
func (s *Service) ListUsers(ctx context.Context, p model.Principal, orgID, pointID uuid.UUID) ([]model.User, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return nil, err
	}
	return repository.ListUsers(ctx, s.pool, orgID, pointID)
}

// GetUser adds whether a worker has an open register, asked to salescash.
func (s *Service) GetUser(ctx context.Context, p model.Principal, orgID, userID uuid.UUID) (model.UserDetail, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return model.UserDetail{}, err
	}
	u, err := repository.FindUser(ctx, s.pool, orgID, userID)
	if err != nil {
		return model.UserDetail{}, err
	}
	d := model.UserDetail{User: u}
	if u.Role == model.RoleWorker {
		d.HasOpenCashSession, err = s.hasOpenCashSession(ctx, orgID, userID)
	}
	return d, err
}

// UpdateUser replaces the user's profile and may move a worker to another
// point, unless it has a register open.
// shortcut: a register opened between the check and the commit stays at the old point; lock through salescash if it happens.
func (s *Service) UpdateUser(ctx context.Context, p model.Principal, orgID, userID uuid.UUID, in model.UpdateUserInput) (model.User, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return model.User{}, err
	}
	profile, err := validateProfile(in.Profile)
	if err != nil {
		return model.User{}, err
	}
	var after model.User
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		before, err := s.userToManage(ctx, tx, p, orgID, userID)
		if err != nil {
			return err
		}
		after = before
		after.FirstName, after.LastName, after.DNI, after.Phone = profile.FirstName, profile.LastName, profile.DNI, profile.Phone
		if in.PointOfSaleID != nil && *in.PointOfSaleID != before.PointOfSaleID.UUID {
			if before.Role != model.RoleWorker {
				return model.ValidationError{Field: "point_of_sale_id"}
			}
			open, err := s.hasOpenCashSession(ctx, orgID, userID)
			if err != nil {
				return err
			}
			if open {
				return model.ErrCashSessionOpen
			}
			after.PointOfSaleID = some(*in.PointOfSaleID)
		}
		if after, err = repository.UpdateUser(ctx, tx, after); err != nil {
			return err
		}
		return a.Record(ctx, changed(ctx, p, some(orgID), "user.updated", "user", userID, before, after))
	})
	return after, err
}

// DeactivateUser revokes the user's sessions in the same transaction; it can
// no longer sign in.
func (s *Service) DeactivateUser(ctx context.Context, p model.Principal, orgID, userID uuid.UUID) (model.User, error) {
	return s.setStatus(ctx, p, orgID, userID, model.UserInactive, "user.deactivated")
}

func (s *Service) ReactivateUser(ctx context.Context, p model.Principal, orgID, userID uuid.UUID) (model.User, error) {
	return s.setStatus(ctx, p, orgID, userID, model.UserActive, "user.reactivated")
}

func (s *Service) setStatus(ctx context.Context, p model.Principal, orgID, userID uuid.UUID, status, action string) (model.User, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin, model.RoleOwner); err != nil {
		return model.User{}, err
	}
	var after model.User
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		before, err := s.userToManage(ctx, tx, p, orgID, userID)
		if err != nil {
			return err
		}
		if after, err = repository.SetUserStatus(ctx, tx, orgID, userID, status); err != nil {
			return err
		}
		if status == model.UserInactive {
			if err := repository.RevokeUserSessions(ctx, tx, userID); err != nil {
				return err
			}
		}
		return a.Record(ctx, changed(ctx, p, some(orgID), action, "user", userID,
			map[string]any{"status": before.Status}, map[string]any{"status": after.Status}))
	})
	return after, err
}

// CreateOwner adds another owner to an organization; only an admin may.
func (s *Service) CreateOwner(ctx context.Context, p model.Principal, orgID uuid.UUID, in model.CreateOwnerInput) (model.User, error) {
	if err := p.AuthorizeOrganization(orgID, model.RoleAdmin); err != nil {
		return model.User{}, err
	}
	return s.createUser(ctx, p, orgID, model.User{Email: normalizeEmail(in.Email), Role: model.RoleOwner}, in.Password, in.Profile, "owner.created")
}

// createUser validates the profile and credentials, inserts the user in orgID and audits it.
func (s *Service) createUser(ctx context.Context, p model.Principal, orgID uuid.UUID, u model.User, password string, in model.Profile, action string) (model.User, error) {
	profile, err := validateProfile(in)
	if err != nil {
		return model.User{}, err
	}
	hash, err := validateCredentials(u.Email, password)
	if err != nil {
		return model.User{}, err
	}
	u.OrganizationID = some(orgID)
	u.FirstName, u.LastName, u.DNI, u.Phone = profile.FirstName, profile.LastName, profile.DNI, profile.Phone
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if u, err = repository.InsertUser(ctx, tx, u, hash); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, some(orgID), action, "user", u.ID,
			map[string]any{"email": u.Email, "role": u.Role, "point_of_sale_id": u.PointOfSaleID}))
	})
	return u, err
}

// userToManage locks the user; an owner manages workers only, an admin anyone.
func (s *Service) userToManage(ctx context.Context, tx pgx.Tx, p model.Principal, orgID, userID uuid.UUID) (model.User, error) {
	u, err := repository.FindUserForUpdate(ctx, tx, orgID, userID)
	if err != nil {
		return model.User{}, err
	}
	if p.Role != model.RoleAdmin && u.Role != model.RoleWorker {
		return model.User{}, model.ErrForbidden
	}
	return u, nil
}

func (s *Service) hasOpenCashSession(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	if s.CashRegisters == nil {
		return false, errors.New("identity: CashRegisters is not wired") // never report "no register" by default
	}
	return s.CashRegisters.HasOpenCashSession(ctx, orgID, userID)
}
