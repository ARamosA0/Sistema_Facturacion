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
	fiscalfake "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/fake"
	fiscalmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
	fiscalservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/config"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/storage"
	reportingservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
	salescashservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/service"
	subscriptionfake "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/fake"
	subscriptionmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	subscriptionservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/service"
	transportservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/service"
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

	key, err := config.IntegrationsKey()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	env, err := secrets.NewEnvelope([]byte(key.Reveal()))
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	// No real issuer adapters yet (see cmd/api): documents wait, retried, until one
	// is certified. Development may run the simulated issuer.
	issuers := map[string]fiscalmodel.Adapter{}
	var gateway subscriptionmodel.Gateway // no real subscription gateway yet: renewals wait for one
	if os.Getenv("INTEGRATIONS_FAKE") == "true" {
		logger.Warn("simulated fiscal issuer and subscription gateway enabled: development only")
		issuers["fakesunat"] = fiscalfake.New
		gateway = subscriptionfake.New()
	}
	subscriptions := subscriptionservice.New(pool, gateway)
	fiscal := fiscalservice.New(pool, env, issuers)
	fiscal.Files = store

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
		if err := fiscal.Consume(ctx, e); err != nil {
			return err
		}
		logger.Info("event published", "event_id", e.ID, "name", e.Name, "organization_id", e.OrganizationID)
		return nil
	}

	// Unpaid Yape/Plin sales give their seats back once their window closes (at most this late).
	sales := salescashservice.New(pool, transportservice.New(pool))
	expiry := time.NewTicker(30 * time.Second)
	defer expiry.Stop()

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
		case <-expiry.C:
			n, err := sales.ExpirePendingSales(ctx)
			if err != nil && ctx.Err() == nil {
				logger.Error("expiring unpaid sales failed", "error", err)
			} else if n > 0 {
				logger.Info("unpaid sales expired", "sales", n)
			}
			// Fiscal documents whose turn came (first issue or a scheduled retry).
			if _, err := fiscal.IssueDue(ctx); err != nil && ctx.Err() == nil {
				logger.Error("issuing fiscal documents failed", "error", err)
			}
			// Subscription renewals and their retries whose day came.
			if _, err := subscriptions.ChargeDue(ctx); err != nil && ctx.Err() == nil {
				logger.Error("charging subscriptions failed", "error", err)
			}
		}
	}
}
