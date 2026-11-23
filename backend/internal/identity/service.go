package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

const SessionTTL = 12 * time.Hour

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// inTx runs fn and its audit events atomically.
func (s *Service) inTx(ctx context.Context, fn func(tx pgx.Tx, a *audit.Service) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(tx, audit.NewService(tx)) })
}

func event(ctx context.Context, actor Principal, org uuid.NullUUID, action, resourceType string, resourceID uuid.UUID, after any) audit.Event {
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

func some(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: true} }

// SignIn verifies credentials and opens a session. Unknown emails and wrong
// passwords are indistinguishable to the caller.
func (s *Service) SignIn(ctx context.Context, email, password string) (Session, error) {
	email = normalizeEmail(email)
	c, err := findCredentials(ctx, s.pool, email)
	if err == ErrNotFound {
		verifyPassword(dummyHash, password)
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, err
	}
	if !verifyPassword(c.passwordHash, password) {
		return Session{}, ErrInvalidCredentials
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Session{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expiresAt := time.Now().Add(SessionTTL)
	p := c.principal
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if p.SessionID, err = insertSession(ctx, tx, p.UserID, digest(token), expiresAt); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, p.OrganizationID, "session.signed_in", "session", p.SessionID, nil))
	})
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, ExpiresAt: expiresAt, Principal: p}, nil
}

// Authenticate resolves an opaque session token into its principal.
func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	if token == "" || len(token) > 128 {
		return Principal{}, ErrUnauthenticated
	}
	return findActiveSession(ctx, s.pool, digest(token))
}

func (s *Service) SignOut(ctx context.Context, p Principal) error {
	return s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if err := revokeSession(ctx, tx, p.SessionID); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, p.OrganizationID, "session.signed_out", "session", p.SessionID, nil))
	})
}

// CreateAdmin creates a platform admin. It is only reachable from the
// internal command line, never from the public API.
func (s *Service) CreateAdmin(ctx context.Context, email, password string) (User, error) {
	u := User{Email: normalizeEmail(email), Role: RoleAdmin}
	hash, err := validateCredentials(u.Email, password)
	if err != nil {
		return User{}, err
	}
	ctx = WithRequestMeta(ctx, RequestMeta{Origin: "cli"})
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if u, err = insertUser(ctx, tx, u, hash); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, Principal{}, uuid.NullUUID{}, "admin.created", "user", u.ID,
			map[string]any{"email": u.Email, "role": u.Role}))
	})
	return u, err
}

func (s *Service) ListOrganizations(ctx context.Context, p Principal) ([]Organization, error) {
	if p.Role != RoleAdmin {
		return nil, ErrForbidden
	}
	return listOrganizations(ctx, s.pool)
}

func (s *Service) GetOrganization(ctx context.Context, p Principal, orgID uuid.UUID) (Organization, error) {
	if err := p.authorizeOrganization(orgID); err != nil {
		return Organization{}, err
	}
	return findOrganization(ctx, s.pool, orgID)
}

// CreateOrganization registers a company together with its first owner.
func (s *Service) CreateOrganization(ctx context.Context, p Principal, in CreateOrganizationInput) (Organization, User, error) {
	if p.Role != RoleAdmin {
		return Organization{}, User{}, ErrForbidden
	}
	legalName := strings.TrimSpace(in.LegalName)
	if legalName == "" {
		return Organization{}, User{}, ValidationError{Field: "legal_name"}
	}
	if in.TaxID != nil && !rucPattern.MatchString(*in.TaxID) {
		return Organization{}, User{}, ValidationError{Field: "tax_id"}
	}
	owner := User{Email: normalizeEmail(in.OwnerEmail), Role: RoleOwner}
	hash, err := validateCredentials(owner.Email, in.OwnerPassword)
	if err != nil {
		if v, ok := err.(ValidationError); ok {
			err = ValidationError{Field: "owner." + v.Field}
		}
		return Organization{}, User{}, err
	}

	var org Organization
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if org, err = insertOrganization(ctx, tx, legalName, in.TaxID); err != nil {
			return err
		}
		owner.OrganizationID = some(org.ID)
		if owner, err = insertUser(ctx, tx, owner, hash); err != nil {
			return err
		}
		if err := a.Record(ctx, event(ctx, p, some(org.ID), "organization.created", "organization", org.ID, org)); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, some(org.ID), "owner.created", "user", owner.ID,
			map[string]any{"email": owner.Email, "role": owner.Role}))
	})
	return org, owner, err
}

func (s *Service) CreatePointOfSale(ctx context.Context, p Principal, orgID uuid.UUID, name string) (PointOfSale, error) {
	if err := p.authorizeOrganization(orgID, RoleAdmin, RoleOwner); err != nil {
		return PointOfSale{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return PointOfSale{}, ValidationError{Field: "name"}
	}
	var pos PointOfSale
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		var err error
		if pos, err = insertPointOfSale(ctx, tx, orgID, name); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, some(orgID), "point_of_sale.created", "point_of_sale", pos.ID, pos))
	})
	return pos, err
}

func (s *Service) ListPointsOfSale(ctx context.Context, p Principal, orgID uuid.UUID) ([]PointOfSale, error) {
	if err := p.authorizeOrganization(orgID, RoleAdmin, RoleOwner); err != nil {
		return nil, err
	}
	return listPointsOfSale(ctx, s.pool, orgID)
}

// GetPointOfSale: a worker may read only its own point of sale; any other ID
// is forbidden whether or not it exists.
func (s *Service) GetPointOfSale(ctx context.Context, p Principal, orgID, posID uuid.UUID) (PointOfSale, error) {
	if err := p.authorizeOrganization(orgID); err != nil {
		return PointOfSale{}, err
	}
	if p.Role == RoleWorker && (!p.PointOfSaleID.Valid || p.PointOfSaleID.UUID != posID) {
		return PointOfSale{}, ErrForbidden
	}
	return findPointOfSale(ctx, s.pool, orgID, posID)
}

func (s *Service) CreateWorker(ctx context.Context, p Principal, orgID uuid.UUID, in CreateWorkerInput) (User, error) {
	if err := p.authorizeOrganization(orgID, RoleAdmin, RoleOwner); err != nil {
		return User{}, err
	}
	w := User{Email: normalizeEmail(in.Email), Role: RoleWorker, OrganizationID: some(orgID), PointOfSaleID: some(in.PointOfSaleID)}
	if in.PointOfSaleID == uuid.Nil {
		return User{}, ValidationError{Field: "point_of_sale_id"}
	}
	hash, err := validateCredentials(w.Email, in.Password)
	if err != nil {
		return User{}, err
	}
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if w, err = insertUser(ctx, tx, w, hash); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, some(orgID), "worker.created", "user", w.ID,
			map[string]any{"email": w.Email, "role": w.Role, "point_of_sale_id": w.PointOfSaleID}))
	})
	return w, err
}

// RecordAdminAccess audits an admin reading data of an organization.
func (s *Service) RecordAdminAccess(ctx context.Context, p Principal, orgID uuid.UUID, method, path string) error {
	return audit.NewService(s.pool).Record(ctx, event(ctx, p, some(orgID), "admin.organization_accessed", "http_request",
		orgID, map[string]string{"method": method, "path": path}))
}

var rucPattern = regexp.MustCompile(`^[0-9]{11}$`)

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validateCredentials(email, password string) (string, error) {
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return "", ValidationError{Field: "email"}
	}
	if n := len([]rune(password)); n < minPasswordLen || n > maxPasswordLen {
		return "", ValidationError{Field: "password"}
	}
	hash, err := hashPassword(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

func digest(token string) []byte {
	d := sha256.Sum256([]byte(token))
	return d[:]
}
