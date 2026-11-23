package identity

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestHashPasswordProducesVerifiableArgon2idHash(t *testing.T) {
	const password = "correct horse battery"
	h1, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h1, "$argon2id$") || strings.Contains(h1, password) {
		t.Fatalf("unexpected hash format: %q", h1)
	}
	if h1 == h2 {
		t.Fatal("two hashes of the same password must use different salts")
	}
	if !verifyPassword(h1, password) {
		t.Fatal("correct password must verify")
	}
	if verifyPassword(h1, password+"x") || verifyPassword("not-a-hash", password) {
		t.Fatal("wrong password or malformed hash must not verify")
	}
}

func TestPrincipalOrganizationAccess(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	owner := Principal{Role: RoleOwner, OrganizationID: uuid.NullUUID{UUID: orgA, Valid: true}}
	admin := Principal{Role: RoleAdmin}

	if !owner.canAccessOrganization(orgA) || owner.canAccessOrganization(orgB) {
		t.Fatal("owner must access only its own organization")
	}
	if !admin.canAccessOrganization(orgA) || !admin.canAccessOrganization(orgB) {
		t.Fatal("admin must access every organization")
	}
}
