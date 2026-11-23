// Package service holds the reporting use cases: read projections fed by
// domain events. Reporting never reads or writes another module's tables.
package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Consume is the worker's entry point for every published event (at least
// once); events reporting does not project are ignored.
func (s *Service) Consume(ctx context.Context, e contracts.Event) error {
	if e.Name == contracts.EventSaleConfirmed {
		return s.projectSale(ctx, e)
	}
	return nil
}

// lima is Peru's time zone: UTC-5 without daylight saving since 1994.
// shortcut: one zone for every organization; store a zone per organization if the platform leaves Peru.
var lima = time.FixedZone("America/Lima", -5*60*60)

// BusinessDate is the Peru calendar day of t (YYYY-MM-DD).
func BusinessDate(t time.Time) string { return t.In(lima).Format(time.DateOnly) }
