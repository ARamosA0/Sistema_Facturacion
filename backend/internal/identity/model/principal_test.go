package model

import (
	"testing"

	"github.com/google/uuid"
)

func TestPrincipalOrganizationAccess(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	owner := Principal{Role: RoleOwner, OrganizationID: uuid.NullUUID{UUID: orgA, Valid: true}}
	admin := Principal{Role: RoleAdmin}

	if !owner.CanAccessOrganization(orgA) || owner.CanAccessOrganization(orgB) {
		t.Fatal("owner must access only its own organization")
	}
	if !admin.CanAccessOrganization(orgA) || !admin.CanAccessOrganization(orgB) {
		t.Fatal("admin must access every organization")
	}
}
