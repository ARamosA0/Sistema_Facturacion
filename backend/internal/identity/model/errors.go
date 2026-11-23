package model

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("unauthenticated")
	ErrForbidden          = errors.New("forbidden")
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
)

// ValidationError names the request field that is invalid.
type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid field: " + e.Field }
