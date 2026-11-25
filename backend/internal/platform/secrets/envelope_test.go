package secrets

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func newKey(t *testing.T) []byte {
	t.Helper()
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		t.Fatal(err)
	}
	return k
}

func TestEnvelopeRoundTripsAndBindsEachSecretToItsReference(t *testing.T) {
	env, err := NewEnvelope(newKey(t))
	if err != nil {
		t.Fatal(err)
	}
	ref := Reference{OrganizationID: uuid.New(), Name: "fiscal/fake"}
	plaintext := []byte(`{"api_key":"sk_live_very_secret"}`)

	sealed, err := env.Seal(ref, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed.Ciphertext, plaintext) || bytes.Contains(sealed.WrappedKey, plaintext) {
		t.Fatal("sealed bytes contain the plaintext")
	}
	if s := fmt.Sprintf("%v %+v %#v", sealed, sealed, sealed); strings.Contains(s, "sk_live") {
		t.Fatalf("printing a sealed secret reveals it: %s", s)
	}
	got, err := env.Open(ref, sealed)
	if err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("Open = %q, %v", got, err)
	}

	// A sealed secret copied under another reference, or tampered with, does not open.
	other := Reference{OrganizationID: uuid.New(), Name: ref.Name}
	if _, err := env.Open(other, sealed); err == nil {
		t.Fatal("opened under another organization's reference")
	}
	tampered := Sealed{WrappedKey: sealed.WrappedKey, Ciphertext: bytes.Clone(sealed.Ciphertext)}
	tampered.Ciphertext[len(tampered.Ciphertext)-1] ^= 1
	if _, err := env.Open(ref, tampered); err == nil {
		t.Fatal("opened a tampered ciphertext")
	}
	// Another master key cannot unwrap it, and the error does not echo the secret.
	stranger, _ := NewEnvelope(newKey(t))
	_, err = stranger.Open(ref, sealed)
	if err == nil || strings.Contains(err.Error(), "sk_live") {
		t.Fatalf("Open with another master key: %v", err)
	}
}

func TestEnvelopeSealsTheSameSecretDifferentlyEachTime(t *testing.T) {
	env, _ := NewEnvelope(newKey(t))
	ref := Reference{OrganizationID: uuid.New(), Name: "fiscal/fake"}
	a, _ := env.Seal(ref, []byte("same"))
	b, _ := env.Seal(ref, []byte("same"))
	if bytes.Equal(a.Ciphertext, b.Ciphertext) || bytes.Equal(a.WrappedKey, b.WrappedKey) {
		t.Fatal("two seals of one secret are identical: a fresh data key and nonce are expected")
	}
}

func TestNewEnvelopeNeedsA32ByteMasterKey(t *testing.T) {
	for _, n := range []int{0, 16, 31, 33} {
		if _, err := NewEnvelope(make([]byte, n)); err == nil {
			t.Errorf("a %d-byte master key was accepted", n)
		}
	}
}
