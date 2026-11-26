// Command api serves the versioned HTTP API (/v1).
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	fiscalfake "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/fake"
	fiscalhandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/handler"
	fiscalmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
	fiscalservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/service"
	identityhandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/handler"
	identityservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/service"
	paymentsfake "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/fake"
	paymentshandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/handler"
	paymentsmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
	paymentsservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/config"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/storage"
	reportinghandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/handler"
	reportingservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
	salescashhandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/handler"
	salescashservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/service"
	subscriptionfake "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/fake"
	subscriptionhandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/handler"
	subscriptionmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	subscriptionservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/service"
	transporthandler "github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/handler"
	transportservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/service"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "probe the local /healthz endpoint and exit")
	runMigrations := flag.Bool("migrate", false, "apply pending database migrations and exit")
	createAdmin := flag.Bool("create-admin", false, "create a platform admin from ADMIN_EMAIL and ADMIN_PASSWORD and exit")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	if *healthcheck {
		os.Exit(probe("http://127.0.0.1" + cfg.HTTPAddr + "/healthz"))
	}
	if *runMigrations {
		if err := db.Migrate(cfg.DatabaseURL.Reveal()); err != nil {
			logger.Error("migrations failed", "error", err)
			os.Exit(1)
		}
		logger.Info("migrations applied")
		return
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
	if *createAdmin {
		u, err := identityservice.New(pool).CreateAdmin(ctx, os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD"))
		if err != nil {
			logger.Error("create admin failed", "error", err)
			os.Exit(1)
		}
		logger.Info("admin created", "user_id", u.ID)
		return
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
	// No real provider adapters yet: each is registered once its provider is
	// selected and certified (docs/adr). Development may run the simulated ones.
	paymentAdapters, issuerAdapters := map[string]paymentsmodel.Adapter{}, map[string]fiscalmodel.Adapter{}
	var gateway subscriptionmodel.Gateway // no real subscription gateway yet: none in production
	simulated := os.Getenv("INTEGRATIONS_FAKE") == "true"
	if simulated {
		logger.Warn("simulated payment, fiscal and subscription providers enabled: development only")
		paymentAdapters["fakepay"], issuerAdapters["fakesunat"] = paymentsfake.New, fiscalfake.New
		gateway = subscriptionfake.New()
	}
	subs := subscriptionservice.New(pool, gateway)
	payments := paymentsservice.New(pool, env, paymentAdapters)
	payments.Sales = salescashservice.New(pool, transportservice.New(pool))
	paymentsHTTP := paymentshandler.New(payments)
	webhooks := []func(chi.Router){paymentsHTTP.Webhooks, subscriptionhandler.New(subs).Webhooks}
	if simulated {
		webhooks = append(webhooks, paymentsfake.DevRoutes(payments.HandleWebhook), subscriptionfake.DevRoutes(subs.HandleWebhook))
	}
	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: withWebhooks(newAPIWith(pool, store, subs,
			paymentsHTTP.Routes,
			fiscalhandler.New(fiscalservice.New(pool, env, issuerAdapters)).Routes,
		), webhooks...),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("api listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("api stopped")
}

// newAPI wires every module on one pool. identity mounts the other modules'
// routes under /organizations/{orgID}, behind its session and tenant checks;
// more adds the routes of modules built outside (the integrations, which need the master key).
func newAPI(pool *pgxpool.Pool, store reportingservice.Storage, more ...func(chi.Router)) http.Handler {
	return newAPIWith(pool, store, subscriptionservice.New(pool, nil), more...)
}

// newAPIWith is newAPI with the subscription built outside, with its gateway.
func newAPIWith(pool *pgxpool.Pool, store reportingservice.Storage, subs *subscriptionservice.Service, more ...func(chi.Router)) http.Handler {
	transportSvc := transportservice.New(pool)
	salescashSvc := salescashservice.New(pool, transportSvc)
	identitySvc := identityservice.New(pool)
	identitySvc.CashRegisters = salescashSvc
	identitySvc.Subscriptions = subs
	subsHTTP := subscriptionhandler.New(subs)
	identityHTTP := identityhandler.New(identitySvc, append([]func(chi.Router){
		transporthandler.New(transportSvc).Routes,
		salescashhandler.New(salescashSvc).Routes,
		reportinghandler.New(reportingservice.New(pool), reportingservice.NewDocuments(pool, store)).Routes,
		subsHTTP.Routes,
	}, more...)...)
	identityHTTP.PlatformRoutes = []func(chi.Router){subsHTTP.PlatformRoutes}
	return newRouter(identityHTTP.Routes)
}

// withWebhooks serves the providers' callbacks under /v1/webhooks, outside the
// session-protected API: each module verifies its callbacks itself.
func withWebhooks(api http.Handler, mounts ...func(chi.Router)) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)
	r.Route("/v1/webhooks", func(r chi.Router) {
		for mount := range slices.Values(mounts) {
			mount(r)
		}
	})
	r.Mount("/", api)
	return r
}

// newRouter builds the HTTP router; each v1 function mounts a module's routes.
func newRouter(v1 ...func(chi.Router)) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	r.Route("/v1", func(r chi.Router) {
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found"}`))
		})
		for mount := range slices.Values(v1) {
			mount(r)
		}
	})
	return r
}

func probe(url string) int {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
