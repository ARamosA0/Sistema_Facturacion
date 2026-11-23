package contracts

import "errors"

// Errors every domain returns for the same situations; platform/httpx maps
// them to the same HTTP status everywhere.
var (
	ErrForbidden = errors.New("forbidden")
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
)

// ValidationError names the request field that is invalid.
type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid field: " + e.Field }
