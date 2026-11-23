package service

import (
	"strings"
	"testing"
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
