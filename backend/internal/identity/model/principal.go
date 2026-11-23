// Package model holds the identity domain types and errors. The principal and
// its access policy live in contracts because every domain reads them.
package model

import "github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"

type (
	Role      = contracts.Role
	Principal = contracts.Principal
)

const (
	RoleAdmin  = contracts.RoleAdmin
	RoleOwner  = contracts.RoleOwner
	RoleWorker = contracts.RoleWorker
)
