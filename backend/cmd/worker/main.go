// Command worker consumes background jobs. It holds no sales rules.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/config"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/storage"
	reportingservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pool, err := db.Connect(ctx, cfg.DatabaseURL.Reveal())
	if err != nil {
		logger.Error("database unavailable", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	store, err := storage.New(cfg)
	if err != nil {
		logger.Error("invalid storage configuration", "error", err)
		os.Exit(1)
	}
	if err := store.EnsureBucket(ctx); err != nil {
		logger.Error("document storage unavailable", "error", err)
		os.Exit(1)
	}

	reporting := reportingservice.New(pool)
	documents := reportingservice.NewDocuments(pool, store)
	// shortcut: consumers run in-process; publish to the managed queue when modules become services (wave 3).
	publish := func(ctx context.Context, e contracts.Event) error {
		if err := reporting.Consume(ctx, e); err != nil {
			return err
		}
		if err := documents.Consume(ctx, e); err != nil {
			return err
		}
		logger.Info("event published", "event_id", e.ID, "name", e.Name, "organization_id", e.OrganizationID)
		return nil
	}

	logger.Info("worker started; dispatching outbox events")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			logger.Info("worker stopped")
			return
		case <-ticker.C:
			if _, err := outbox.DispatchPending(ctx, pool, publish, 100); err != nil && ctx.Err() == nil {
				logger.Error("outbox dispatch failed", "error", err)
			}
		}
	}
}
