package service

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validateCredentials(email, password string) (string, error) {
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return "", model.ValidationError{Field: "email"}
	}
	if n := len([]rune(password)); n < minPasswordLen || n > maxPasswordLen {
		return "", model.ValidationError{Field: "password"}
	}
	hash, err := hashPassword(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}
