package model

import (
	"errors"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("unauthenticated")
	ErrForbidden          = contracts.ErrForbidden
	ErrNotFound           = contracts.ErrNotFound
	ErrConflict           = contracts.ErrConflict
)

type ValidationError = contracts.ValidationError
