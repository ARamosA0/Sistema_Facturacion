// Package service holds the identity use cases: each one validates input,
// applies the access policy and audits in the same transaction as the change.
package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
)

type Service struct {
	pool *pgxpool.Pool
	// CashRegisters answers whether a worker has an open register; cmd/api
	// wires salescash here. Unset, those questions fail.
	CashRegisters contracts.CashRegisters
	// Subscriptions limits the points of sale to the organization's plan;
	// cmd/api wires the subscription module here. Unset, there is no limit.
	Subscriptions contracts.Subscriptions
}

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// inTx runs fn and its audit events atomically.
func (s *Service) inTx(ctx context.Context, fn func(tx pgx.Tx, a *audit.Service) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(tx, audit.NewService(tx)) })
}

func some(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: true} }
