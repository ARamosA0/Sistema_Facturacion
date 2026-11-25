// Package secrets keeps integration credentials encrypted at rest with envelope
// encryption: each secret gets its own data key, which the master key wraps.
// Plaintext and keys are never printed, logged or returned to clients.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"

	"github.com/google/uuid"
)

// Reference names one organization's secret, e.g. "fiscal/sunat". It is bound
// into the ciphertext, so a sealed secret does not open under another reference.
type Reference struct {
	OrganizationID uuid.UUID
	Name           string
}

func (r Reference) String() string { return r.OrganizationID.String() + "/" + r.Name }

// Sealed is a secret as stored: its data key wrapped by the master key, and the
// secret under that data key. Each starts with its nonce.
type Sealed struct {
	WrappedKey []byte
	Ciphertext []byte
}

type Envelope struct {
	master cipher.AEAD
}

var errUnreadable = errors.New("secrets: the secret does not open with this master key and reference")

// NewEnvelope takes the 32-byte master key (AES-256-GCM).
func NewEnvelope(masterKey []byte) (*Envelope, error) {
	if len(masterKey) != 32 {
		return nil, errors.New("secrets: the master key must be 32 bytes")
	}
	return &Envelope{master: newAEAD(masterKey)}, nil
}

func (e *Envelope) Seal(ref Reference, plaintext []byte) (Sealed, error) {
	dataKey := make([]byte, 32)
	rand.Read(dataKey) // crypto/rand never returns an error: it aborts the program instead
	ad := []byte(ref.String())
	return Sealed{WrappedKey: seal(e.master, dataKey, ad), Ciphertext: seal(newAEAD(dataKey), plaintext, ad)}, nil
}

func (e *Envelope) Open(ref Reference, s Sealed) ([]byte, error) {
	ad := []byte(ref.String())
	dataKey, err := open(e.master, s.WrappedKey, ad)
	if err != nil || len(dataKey) != 32 {
		return nil, errUnreadable
	}
	plaintext, err := open(newAEAD(dataKey), s.Ciphertext, ad)
	if err != nil {
		return nil, errUnreadable
	}
	return plaintext, nil
}

// newAEAD is only called with 32-byte keys, which AES and GCM always accept.
func newAEAD(key []byte) cipher.AEAD {
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(block)
	return aead
}

func seal(a cipher.AEAD, plaintext, ad []byte) []byte {
	nonce := make([]byte, a.NonceSize())
	rand.Read(nonce)
	return a.Seal(nonce, nonce, plaintext, ad)
}

func open(a cipher.AEAD, sealed, ad []byte) ([]byte, error) {
	n := a.NonceSize()
	if len(sealed) < n {
		return nil, errUnreadable
	}
	return a.Open(nil, sealed[:n], sealed[n:], ad)
}
