# Operación de transporte, ventas y caja Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Repositorio objetivo:** `https://github.com/ARamosA0/Sistema_Facturacion.git`

**Goal:** Permitir que un trabajador autorizado en su único punto de venta abra caja, venda cupos de una salida sin exceder la capacidad y produzca un cierre diario consistente.

**Architecture:** `transport` es propietario de rutas y salidas; `salescash` es propietario de la sesión, venta y movimiento de efectivo. La reserva de cupo se realiza mediante una operación condicional en PostgreSQL dentro de la transacción de confirmación, no mediante un contador en React. `reporting` lee proyecciones y genera el documento de cierre sin alterar ventas ni caja.

**Tech Stack:** Go 1.26, PostgreSQL 18, `pgx`, `chi`, PDF server-side; React 19 + TypeScript, React Hook Form/Zod, TanStack Query, Playwright; MinIO/S3-compatible storage local.

**Spec:** `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`

## Global Constraints

- Requiere completar `2026-11-05-foundation-local-development-implementation-plan.md`.
- Rutas, salidas, tarifas y capacidad son obligatorias; no existe plano ni reserva de asiento individual.
- Una venta se confirma con cupos atómicos y jamás puede reducir la disponibilidad por debajo de cero.
- Una venta de pasaje solo puede iniciar desde una caja abierta del punto de venta asignado al trabajador.
- En esta ola solo se registra efectivo manual; Yape/Plin se confirma automáticamente en la ola de integraciones.
- Cada venta, apertura/cierre y documento de cierre pertenece a una organización y conserva auditoría.

## Review Focus

- Dos ventas simultáneas por el último cupo: una debe confirmar y la otra recibir conflicto; se prueba en la tarea 2.
- Venta desde una caja cerrada o de otra agencia: no debe reservar cupo ni crear movimiento; se prueba en la tarea 3.
- Cierre con efectivo declarado distinto: debe persistir diferencia y no modificar ventas previas; se prueba en la tarea 4.
- Salida pasada o con capacidad cero: la API debe rechazarla antes de vender; se prueba en la tarea 2.
- Reintento HTTP con la misma clave de idempotencia: debe devolver la misma venta, sin duplicar cupos/efectivo; se prueba en la tarea 3.

---

## Estructura que quedará creada

| Ruta | Responsabilidad |
| --- | --- |
| `backend/internal/transport/` | rutas, salidas, precios, capacidad y reserva condicional |
| `backend/internal/salescash/` | cajas, sesiones, ventas y movimientos de efectivo |
| `backend/internal/reporting/` | proyección de cierre, PDF y almacenamiento de documento |
| `backend/migrations/000002_transport_sales*.sql` | tablas, índices y restricciones operativas |
| `frontend/src/features/{routes,departures,cash,sales,reports}/` | pantallas de propietario y trabajador |
| `frontend/e2e/cash-sale-close.spec.ts` | recorrido de operación de agencia |

### Task 1: Administración de rutas, agencias, salidas y capacidad

**Files:**
- Create: `backend/migrations/000002_transport.up.sql`, `backend/migrations/000002_transport.down.sql`
- Create: `backend/internal/transport/{model.go,repository.go,service.go,http.go}`
- Modify: `api/openapi/v1.yaml`, `frontend/src/app/routes.tsx`
- Test: `backend/internal/transport/{service_test.go,repository_integration_test.go}`, `frontend/src/features/departures/DepartureForm.test.tsx`

**Interfaces:**
- Consumes `contracts.Principal` (shared from identity; a domain cannot import identity) and `audit.Service`.
- Produces `transport.Departure{ID, RouteID, DepartureAt, FareAmount, Currency, Capacity, SoldCount, Status}`.
- Produces `transport.Service.CreateDeparture(ctx context.Context, principal contracts.Principal, orgID uuid.UUID, input CreateDepartureInput) (Departure, error)`.
- Produces owner/admin endpoints (admin audited, like identity) `GET|POST /v1/organizations/{orgID}/routes`, `GET|POST /v1/organizations/{orgID}/departures?from=&to=`.
- Decided 2026-11-23: routes belong to the whole organization (any agency sells any departure), so there is no `point_of_sale_id` filter. Implemented as migration `000004_transport` in `internal/transport/{model,repository,service,handler}`.

- [ ] **Step 1: Write failing tests for owner-only administration, future date and positive capacity/fare**

```go
func TestCreateDepartureRejectsPastDateOrZeroCapacity(t *testing.T) { /* validation error */ }
func TestWorkerCannotCreateRoute(t *testing.T) { /* want 403 */ }
```

- [ ] **Step 2: Run transport tests**

Run: `cd backend && go test ./internal/transport -run 'Test(CreateDeparture|Worker)'`  
Expected: FAIL because transport types/routes do not exist.

- [ ] **Step 3: Implement tables, validation and owner UI**

Persist money in integer minor units plus ISO currency. A departure is tied to one organization; its sellable status is `scheduled`. The owner interface creates routes and departures and displays capacity/sold/available. Do not add a seat map or passenger self-service route.

- [ ] **Step 4: Verify transport API and UI validation**

Run: `cd backend && go test -tags=integration ./internal/transport/... && cd ../frontend && pnpm test --run src/features/departures`  
Expected: PASS; workers cannot reach write endpoints.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/transport backend/migrations api/openapi/v1.yaml frontend/src/features/departures
git commit -m "feat: manage transport routes and departures"
```

### Task 2: Reserva transaccional de cupos

**Files:**
- Create: `backend/internal/transport/capacity.go`
- Modify: `backend/internal/transport/{repository.go,service.go}`
- Test: `backend/internal/transport/{capacity_test.go,capacity_concurrency_integration_test.go}`

**Interfaces:**
- Produces `type CapacityGateway interface { Reserve(ctx context.Context, tx pgx.Tx, departureID, saleID uuid.UUID, passengers int) (transport.CapacityReservation, error); Release(ctx context.Context, tx pgx.Tx, saleID uuid.UUID) error }`.
- Produces `ErrInsufficientCapacity`, `ErrDepartureNotSellable` and an idempotent reservation indexed by `sale_id`.
- Implemented 2026-11-23: the interface, `CapacityReservation` (with the departure's `UnitFareAmount`/`Currency`) and both errors live in `internal/contracts` because salescash cannot import transport; `Reserve`/`Release` also take `orgID` so every query is tenant-scoped. Migration `000005_capacity_reservations`; a released reservation is kept (`released_at`) and its `sale_id` cannot reserve again.

- [ ] **Step 1: Write failing concurrency and release tests**

```go
func TestConcurrentReservationNeverExceedsCapacity(t *testing.T) { /* 10 capacity; total confirmed == 10 */ }
func TestReleaseRestoresOnlyTheSaleReservation(t *testing.T) { /* unrelated reservation untouched */ }
```

- [ ] **Step 2: Run the PostgreSQL concurrency test**

Run: `cd backend && go test -tags=integration -race ./internal/transport -run TestConcurrentReservationNeverExceedsCapacity`  
Expected: FAIL because the capacity gateway is missing.

- [ ] **Step 3: Implement conditional reservation in the same transaction**

Use a single conditional `UPDATE`/`RETURNING` guarded by `sold_count + passengers <= capacity`, then persist a unique `capacity_reservations.sale_id`. Treat a repeated `sale_id` as the original success. Only an authorized future `cancelled` workflow may call `Release`; this release function is not exposed until the cancellation/credit-note policy is approved.

- [ ] **Step 4: Verify capacity invariants**

Run: `cd backend && go test -tags=integration -race ./internal/transport/...`  
Expected: PASS; no execution observes `sold_count > capacity`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/transport
git commit -m "feat: reserve departure capacity atomically"
```

### Task 3: Apertura de caja y venta de efectivo idempotente

**Files:**
- Create: `backend/migrations/000003_cash_sales.up.sql`, `backend/migrations/000003_cash_sales.down.sql`
- Create: `backend/internal/salescash/{model.go,repository.go,service.go,http.go}`
- Modify: `backend/internal/transport/capacity.go`, `api/openapi/v1.yaml`
- Test: `backend/internal/salescash/{service_test.go,repository_integration_test.go,http_test.go}`

**Interfaces:**
- Consumes `transport.CapacityGateway` from task 2 and `outbox.Repository` from the foundation plan.
- Produces `salescash.Service.OpenSession(ctx context.Context, principal identity.Principal, input OpenSessionInput) (CashSession, error)`.
- Produces `salescash.Service.RecordCashSale(ctx context.Context, principal identity.Principal, key string, input CreateSaleInput) (Sale, error)`.
- `CreateSaleInput` contains `CashSessionID`, `DepartureID`, `PassengerCount`, `UnitFareAmount`, `PassengerData`; the server calculates total and records `PaymentMethodCash`.
- Produces `POST /v1/cash-sessions`, `POST /v1/sales`, `GET /v1/cash-sessions/current`.
- Implemented 2026-11-23 with the user's decisions: one logical register per point of sale (one open session per point, operated only by the worker who opened it); no passenger data yet (only `PassengerCount`); no `UnitFareAmount` from the client, the server takes the departure's fare. Paths live under `/v1/organizations/{orgID}/…`; the `Idempotency-Key` is unique per organization (only `POST /sales` uses it) and concurrent retries are serialized with a transaction-scoped advisory lock. Migration `000006_cash_sales`; cross-module HTTP tests live in `cmd/api/sales_integration_test.go` because a domain cannot import another.

- [ ] **Step 1: Write failing tests for closed/wrong-point sale, idempotency and atomic capacity rollback**

```go
func TestRecordCashSaleRequiresOpenSessionAtWorkersPoint(t *testing.T) { /* no sale/reservation */ }
func TestRecordCashSaleWithSameIdempotencyKeyCreatesOneSale(t *testing.T) { /* same sale ID and one cash movement */ }
func TestFailedSaleDoesNotConsumeCapacity(t *testing.T) { /* capacity unchanged */ }
```

- [ ] **Step 2: Run sales/cash tests**

Run: `cd backend && go test -tags=integration ./internal/salescash -run 'TestRecordCashSale'`  
Expected: FAIL because sessions, sales and movements do not exist.

- [ ] **Step 3: Implement cash-session and sale transaction**

Allow one `open` session per logical cash register. On sale, lock/check the session belongs to the authenticated worker and its point, reserve capacity, insert the confirmed cash sale and cash movement, enqueue `sale_confirmed`, then commit as one transaction. An `Idempotency-Key` request header is mandatory for `POST /v1/sales` and has a unique scope of organization + route + key.

- [ ] **Step 4: Verify HTTP/API and database behavior**

Run: `cd backend && go test -tags=integration ./internal/salescash/... && go test ./...`  
Expected: PASS; retry response returns 200/201 with the original sale, never a second movement.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/salescash backend/migrations backend/internal/transport api/openapi/v1.yaml
git commit -m "feat: add cash sessions and idempotent cash sales"
```

### Task 4: Arqueo, cierre y documento diario

**Files:**
- Create: `backend/internal/reporting/{cash_report.go,pdf.go,storage.go,http.go}`
- Modify: `backend/internal/salescash/{model.go,service.go,http.go}`, `backend/cmd/worker/main.go`
- Test: `backend/internal/reporting/{cash_report_test.go,pdf_test.go,storage_integration_test.go}`, `backend/internal/salescash/close_test.go`

**Interfaces:**
- Produces `salescash.Service.CloseSession(ctx context.Context, principal identity.Principal, sessionID uuid.UUID, declaredCash int64) (CashClose, error)`.
- Produces `reporting.BuildCashClose(ctx context.Context, sessionID uuid.UUID) (CashCloseReport, error)` and `storage.Put(ctx context.Context, key string, data []byte, mediaType string) (string, error)`.
- Produces `reporting.QueryDailySales(ctx context.Context, principal identity.Principal, filter DailySalesFilter) (DailySalesReport, error)` grouped by point, route, departure and payment method.
- Produces `POST /v1/cash-sessions/{id}/close`, `GET /v1/cash-sessions/{id}/report`, `GET /v1/reports/daily-sales`, `GET /v1/documents/{id}/download`.
- Implemented 2026-11-23 under `/v1/organizations/{orgID}/…`: `CloseSession(ctx, principal, orgID, sessionID, declared)` returns the closed `CashSession` (expected, declared, difference = declared − expected; migration 000007); `reporting` keeps `daily_sales` (000008) from `sale_confirmed` via in-process, idempotent consumers in the worker; the worker renders the PDF from the `cash_session_closed` snapshot (IDs, not names, for now) with `internal/platform/pdf`, stores it through `internal/platform/storage` (aws-sdk-go-v2) and records it in `cash_close_documents` (000009); downloads redirect to a 5-minute signed link. Only the worker who opened a session closes it.

- [ ] **Step 1: Write failing tests for expected cash, difference, immutable closure and generated PDF**

```go
func TestCloseSessionPersistsExpectedDeclaredAndDifference(t *testing.T) { /* expected - declared */ }
func TestClosedSessionRejectsNewSaleAndSecondClose(t *testing.T) { /* conflict */ }
func TestCashReportPDFContainsSessionAndTotals(t *testing.T) { /* parseable non-empty PDF */ }
func TestDailySalesLimitsWorkerToOwnPointAndLetsOwnerFilterAllPoints(t *testing.T) { /* isolated projection */ }
```

- [ ] **Step 2: Run close/report tests**

Run: `cd backend && go test -tags=integration ./internal/salescash ./internal/reporting`  
Expected: FAIL because close/report types do not exist.

- [ ] **Step 3: Implement close transaction and asynchronous document generation**

Calculate expected cash solely from persisted opening balance and cash movements. Persist declared cash/difference and block future sales in the same transaction. Enqueue `cash_session_closed`; the worker builds a PDF from immutable snapshot data and stores it under `organizations/<id>/cash-closes/<id>.pdf` in MinIO/S3-compatible storage. Maintain a read projection for daily sales/cash totals by point, route, departure and payment method; workers can query only their point and owners can filter their organization. Return report status until the file is ready.

- [ ] **Step 4: Verify report integrity**

Run: `cd backend && go test -tags=integration ./internal/salescash ./internal/reporting && go test ./...`  
Expected: PASS; a downloaded report matches closed totals, daily projections preserve organization/point scope and neither can alter sales.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/salescash backend/internal/reporting backend/cmd/worker
git commit -m "feat: close cash sessions and generate daily reports"
```

### Task 5: Flujo React de agencia y prueba extremo a extremo

**Files:**
- Create: `frontend/src/features/{cash,sales,reports}/**/*`
- Modify: `frontend/src/features/departures/DepartureList.tsx`, `frontend/src/app/routes.tsx`
- Test: `frontend/src/features/{cash,sales}/**/*.test.tsx`, `frontend/e2e/cash-sale-close.spec.ts`

**Interfaces:**
- Consumes the cash/sales/report endpoints from tasks 3–4.
- Produces worker routes `/cash`, `/sales/new`, `/sales/history`, `/reports/daily`; owner routes retain read-only history of every point.
- Implemented 2026-11-23: worker routes `/cash`, `/sales/new`, `/reports/daily` (the existing `/sales` landing links to them); `/sales/history` (one row per sale) was not built: owners and workers read history through the daily report by date, with point of sale (owner), route and departure filters. Workers choose from `GET /departures/sellable` (route names included) since the departure list stays owner-only.

- [ ] **Step 1: Write failing UI/e2e tests for open → sell → close and capacity conflict**

```tsx
it("disables sale confirmation when there is no open session", async () => { /* server remains authority */ })
```

```ts
test("worker sells remaining capacity then closes a cash session", async ({ page }) => { /* PDF link and totals */ })
```

- [ ] **Step 2: Run the frontend tests**

Run: `cd frontend && pnpm test --run && pnpm exec playwright test e2e/cash-sale-close.spec.ts`  
Expected: FAIL because operational screens do not exist.

- [ ] **Step 3: Implement role-aware operational screens**

Display live availability from the server, force a cash-session check before sale, generate a UUID idempotency key per submit and retain it across a transient retry. Show server conflicts (capacity/cash) verbatim as business messages; do not decrement counts optimistically. Surface closure totals/difference, the worker's daily report and a signed download link only after document generation; owners get organization-wide historical sales filtered by agency, route and departure.

- [ ] **Step 4: Verify the full agency workflow using Docker Compose**

Run: `docker compose --profile development up -d && cd frontend && pnpm exec playwright test e2e/cash-sale-close.spec.ts`  
Expected: PASS; the same worker cannot operate a different point of sale.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/features frontend/e2e
git commit -m "feat: add worker sales and cash operation screens"
```
