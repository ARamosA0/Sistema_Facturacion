package service

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/repository"
)

var (
	dniPattern   = regexp.MustCompile(`^[0-9]{8}$`)
	phonePattern = regexp.MustCompile(`^\+?[0-9]{6,15}$`)
	// lima is Peru's time zone (UTC-5, no daylight saving): a license is checked against the departure's local date.
	lima = time.FixedZone("America/Lima", -5*60*60)
)

const maxTextLen = 200

func validateDriver(in model.DriverInput) (model.DriverInput, error) {
	in.FirstName, in.LastName = strings.TrimSpace(in.FirstName), strings.TrimSpace(in.LastName)
	in.LicenseNumber, in.Phone = strings.ToUpper(strings.TrimSpace(in.LicenseNumber)), strings.TrimSpace(in.Phone)
	text := func(v string) bool { return v != "" && len([]rune(v)) <= maxTextLen }
	switch {
	case !text(in.FirstName):
		return in, contracts.ValidationError{Field: "first_name"}
	case !text(in.LastName):
		return in, contracts.ValidationError{Field: "last_name"}
	case !dniPattern.MatchString(in.DNI):
		return in, contracts.ValidationError{Field: "dni"}
	case !text(in.LicenseNumber) || len(in.LicenseNumber) > 20:
		return in, contracts.ValidationError{Field: "license_number"}
	case !slices.Contains(model.LicenseCategories, in.LicenseCategory):
		return in, contracts.ValidationError{Field: "license_category"}
	case !phonePattern.MatchString(in.Phone):
		return in, contracts.ValidationError{Field: "phone"}
	}
	if _, err := time.Parse(time.DateOnly, in.LicenseExpiresOn); err != nil {
		return in, contracts.ValidationError{Field: "license_expires_on"}
	}
	return in, nil
}

func (s *Service) ListDrivers(ctx context.Context, p contracts.Principal, orgID uuid.UUID) ([]model.Driver, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return nil, err
	}
	return repository.ListDrivers(ctx, s.pool, orgID)
}

func (s *Service) CreateDriver(ctx context.Context, p contracts.Principal, orgID uuid.UUID, in model.DriverInput) (model.Driver, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return model.Driver{}, err
	}
	in, err := validateDriver(in)
	if err != nil {
		return model.Driver{}, err
	}
	var d model.Driver
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		if d, err = repository.InsertDriver(ctx, tx, orgID, in); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "driver.created", "driver", d.ID, d))
	})
	return d, err
}

// UpdateDriver replaces the driver; deactivating it keeps its past assignments.
func (s *Service) UpdateDriver(ctx context.Context, p contracts.Principal, orgID, driverID uuid.UUID, in model.UpdateDriverInput) (model.Driver, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return model.Driver{}, err
	}
	var err error
	if in.DriverInput, err = validateDriver(in.DriverInput); err != nil {
		return model.Driver{}, err
	}
	var after model.Driver
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		before, err := repository.FindDriverForUpdate(ctx, tx, orgID, driverID)
		if err != nil {
			return err
		}
		if after, err = repository.UpdateDriver(ctx, tx, orgID, driverID, in); err != nil {
			return err
		}
		e := event(ctx, p, orgID, "driver.updated", "driver", driverID, after)
		e.Before = marshal(before)
		return a.Record(ctx, e)
	})
	return after, err
}

func (s *Service) DepartureDrivers(ctx context.Context, p contracts.Principal, orgID, departureID uuid.UUID) ([]model.Driver, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return nil, err
	}
	if _, err := repository.FindDeparture(ctx, s.pool, orgID, departureID); err != nil {
		return nil, err
	}
	return repository.DepartureDrivers(ctx, s.pool, orgID, departureID)
}

// AssignDriver adds a driver to a scheduled departure that has not left. The
// driver must be active and its license valid on the departure's date in Peru.
func (s *Service) AssignDriver(ctx context.Context, p contracts.Principal, orgID, departureID, driverID uuid.UUID) error {
	return s.changeDrivers(ctx, p, orgID, departureID, driverID, "departure.driver_assigned", func(tx pgx.Tx, dep model.Departure) (bool, error) {
		d, err := repository.LockDriver(ctx, tx, orgID, driverID)
		if err != nil {
			return false, err
		}
		if !d.Active || d.LicenseExpiresOn < dep.DepartureAt.In(lima).Format(time.DateOnly) { // ISO dates compare as text
			return false, model.ErrDriverNotAssignable
		}
		return repository.AssignDriver(ctx, tx, orgID, departureID, driverID)
	})
}

// UnassignDriver removes a driver under the same departure conditions.
func (s *Service) UnassignDriver(ctx context.Context, p contracts.Principal, orgID, departureID, driverID uuid.UUID) error {
	return s.changeDrivers(ctx, p, orgID, departureID, driverID, "departure.driver_unassigned", func(tx pgx.Tx, _ model.Departure) (bool, error) {
		if _, err := repository.LockDriver(ctx, tx, orgID, driverID); err != nil {
			return false, err
		}
		return repository.UnassignDriver(ctx, tx, orgID, departureID, driverID)
	})
}

// changeDrivers runs change on an editable departure (scheduled, not left)
// and audits it when it changed something.
func (s *Service) changeDrivers(ctx context.Context, p contracts.Principal, orgID, departureID, driverID uuid.UUID, action string,
	change func(pgx.Tx, model.Departure) (bool, error)) error {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		dep, err := repository.FindDeparture(ctx, tx, orgID, departureID)
		if err != nil {
			return err
		}
		if dep.Status != "scheduled" || !dep.DepartureAt.After(time.Now()) {
			return model.ErrDepartureNotEditable
		}
		changed, err := change(tx, dep)
		if err != nil || !changed {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, action, "departure", departureID, map[string]uuid.UUID{"driver_id": driverID}))
	})
}
