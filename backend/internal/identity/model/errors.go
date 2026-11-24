package model

import (
	"errors"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("unauthenticated")
	ErrDNITaken           = errors.New("dni already used in the organization")
	ErrCashSessionOpen    = errors.New("worker has an open cash session")
	ErrForbidden          = contracts.ErrForbidden
	ErrNotFound           = contracts.ErrNotFound
	ErrConflict           = contracts.ErrConflict
)

type ValidationError = contracts.ValidationError
