# Operación de transporte, ventas y caja Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Repositorio objetivo:** `https://github.com/ARamosA0/Sistema_Facturacion.git`

**Goal:** Permitir que un trabajador autorizado en su único punto de venta abra caja, venda cupos de una salida sin exceder la capacidad y produzca un cierre diario consistente.

**Architecture:** `transport` es propietario de rutas y salidas; `salescash` es propietario de la sesión, venta y movimiento de efectivo. La reserva de cupo se realiza mediante una operación condicional en PostgreSQL dentro de la transacción de confirmación, no mediante un contador en React. `reporting` lee proyecciones y genera el documento de cierre sin alterar ventas ni caja.

**Tech Stack:** Go 1.26, PostgreSQL 18, `pgx`, `chi`, PDF server-side; React 19 + TypeScript, React Hook Form/Zod, TanStack Query, Playwright; MinIO/S3-compatible storage local.

**Spec:** `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`; la tarea 6 implementa
`docs/superpowers/specs/2026-11-23-cierre-x-z-dia-operativo-design.md`.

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
- Cierre Z en carrera con una apertura de caja: nunca debe quedar una caja abierta en un día cerrado; se prueba en la tarea 6.1.
- Caja abierta antes de la migración (sin día): debe poder cerrarse, pero no vender; se prueba en la tarea 6.1.
- Segundo turno después de medianoche: sus ventas cuentan en el día abierto, no en la fecha; se prueba en la tarea 6.2.
- Día con más salidas de las que caben en una página: el PDF del Z se corta con aviso y no bloquea la cola del worker; se prueba en la tarea 6.2.
- Evento de venta pendiente sin `business_day_id` (anterior a la migración): se ignora sin bloquear la entrega; se prueba en la tarea 6.2.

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

### Task 6: Día operativo, cierre X y cierre Z

**Diseño:** `docs/superpowers/specs/2026-11-23-cierre-x-z-dia-operativo-design.md` (aprobado 2026-11-23). Se entrega en
tres partes, cada una con su commit: 6.1 reglas en `salescash`, 6.2 reportes y PDF del Z, 6.3 pantallas y E2E.

**Cambios a pruebas existentes.** Cada fila requiere aprobación explícita antes de editar la prueba; la aprobación
se registra en el commit de la parte que la toca.

| Parte | Archivo · prueba | Por qué falla | Cambio propuesto |
| --- | --- | --- | --- |
| 6.1 | `backend/cmd/api/sales_integration_test.go` · helper `openSession` | abrir caja exige un día abierto (409 `business_day_not_open`) | abrir antes el día con `POST /business-days`, aceptando 201 o 409 `business_day_open` |
| 6.1 | ídem · `TestFailedSaleDoesNotConsumeCapacity` | cuenta todos los `outbox_events` (= 1) y abrir el día agrega `business_day_opened` | contar solo `WHERE name = 'sale_confirmed'` |
| 6.2 | `backend/cmd/api/daily_sales_integration_test.go` · `TestDailySalesLimitsWorkerToOwnPointAndLetsOwnerFilterAllPoints` | el propietario sin filtro recibe un solo día (el más reciente) y `date` deja de existir | propietario sin filtro → `?point_of_sale_id=<B>` (1 fila, 4500); `?date=2020-01-01` → `?business_day_id=<uuid desconocido>` → 404 |
| 6.2 | `backend/internal/reporting/service/daily_sales_test.go` · `TestWorkerSeesOnlyItsOwnPointOfSale` | `DailySalesFilter.Date` desaparece (no compila) | quitar `Date` del caso prohibido y borrar el caso de fecha inválida |
| 6.2 | ídem · `TestBusinessDateUsesPeruTime` | `BusinessDate` queda sin uso | borrar la prueba junto con la función |
| 6.3 | `frontend/src/features/cash/CashPage.test.tsx` | la página consulta `GET …/business-days/current` y el mock rechaza lo no declarado | agregar ese mock con un día abierto |
| 6.3 | `frontend/src/features/reports/DailyReportPage.test.tsx` · ambas | la página carga `GET …/reports/business-days` para elegir el día | agregar ese mock con un día abierto |
| 6.3 | `frontend/e2e/cash-sale-close.spec.ts` | el trabajador debe abrir el día antes que la caja | clic en "Abrir día" antes de abrir caja; después del PDF del X, cierre Z con su PDF |

Implementado el 2026-11-23 (commits de 6.1, 6.2 y 6.3), con las 8 filas aprobadas por el usuario. Diferencias con
el plan: `pdf.MaxLines` se agregó como constante exportada que reutiliza `maxLines`, porque `pdf_test.go` usa esa
constante; los PDF del Z usan la tabla `cash_close_documents` (ahora X o Z); el selector "Día operativo" se oculta
mientras no hay días.

Textos de UI que se conservan porque las pruebas los buscan: "Abrir caja", "Caja abierta", "Efectivo contado", región
"Cierre de caja", "Descargar cierre (PDF)". El botón del X pasa a "Cerrar caja (cierre X)" (sigue coincidiendo con
`/cerrar caja/i`). Ningún texto nuevo debe contener "caja abierta" ni "descargar cierre".

#### Task 6.1: Día operativo y cierre Z en `salescash`

**Files:**
- Create: `backend/migrations/000011_business_days.{up,down}.sql`, `backend/internal/contracts/business_day.go`,
  `backend/internal/salescash/{model,repository,service}/business_day.go`, `backend/internal/salescash/handler/business_days.go`
- Modify: `backend/internal/contracts/{sales.go,cash.go}`, `backend/internal/salescash/model/cash_session.go`,
  `backend/internal/salescash/repository/cash_session.go`, `backend/internal/salescash/service/{cash_session.go,sale.go}`,
  `backend/internal/salescash/handler/handler.go`, `api/openapi/v1.yaml`
- Test: `backend/cmd/api/business_day_integration_test.go` (nuevo), pruebas nuevas en
  `backend/internal/salescash/service/service_test.go`; filas 6.1 de la tabla (con aprobación)

**Interfaces:**
- Produces in `contracts` (JSON en snake_case, como el resto):
  ```go
  const EventBusinessDayOpened = "business_day_opened"
  const EventBusinessDayClosed = "business_day_closed"
  type BusinessDayOpened struct { BusinessDayID, PointOfSaleID, OpenedBy uuid.UUID; OpenedAt time.Time }
  // BusinessDayClosed is the Z snapshot: the day's X closes by opening time and their sums.
  type BusinessDayClosed struct {
      BusinessDayID, PointOfSaleID, OpenedBy, ClosedBy uuid.UUID
      OpenedAt, ClosedAt                                time.Time
      Shifts                                            []CashSessionClosed
      CashSalesAmount, ExpectedAmount, DeclaredAmount, DifferenceAmount int64
      SalesCount, PassengerCount                        int
      Currency                                          string
  }
  ```
  `SaleConfirmed.BusinessDayID uuid.UUID` y `CashSessionClosed.BusinessDayID uuid.NullUUID` (`business_day_id`;
  null en cajas anteriores a la migración).
- Produces `model.BusinessDay{ID, OrganizationID, PointOfSaleID uuid.UUID; Status string; OpenedBy uuid.UUID;
  OpenedAt time.Time; ClosedBy *uuid.UUID; ClosedAt *time.Time}`, `model.DayOpen = "open"`,
  `CashSession.BusinessDayID *uuid.UUID` (última columna) y los errores `ErrBusinessDayOpen`, `ErrBusinessDayNotOpen`,
  `ErrBusinessDayClosed`, `ErrCashSessionOpen` → 409 `business_day_open`, `business_day_not_open`,
  `business_day_closed`, `cash_session_open`.
- Produces `Service.OpenBusinessDay(ctx, p contracts.Principal, orgID uuid.UUID) (model.BusinessDay, error)`,
  `Service.CurrentBusinessDay(ctx, p, orgID) (model.BusinessDay, error)` (`ErrNotFound` sin día) y
  `Service.CloseBusinessDay(ctx, p, orgID, dayID uuid.UUID) (contracts.BusinessDayClosed, error)`.
- Produces `POST /business-days` (201), `GET /business-days/current` (200/404) y `POST /business-days/{dayID}/close`
  (sin cuerpo; 200 con el resumen del Z) bajo `/v1/organizations/{orgID}`. El parámetro se llama `{dayID}` también en
  reporting: chi exige el mismo nombre en el mismo nodo de la ruta.

- [ ] **Step 1: Write the failing tests** (y aplicar las filas 6.1 aprobadas)

```go
func TestBusinessDayGatesRegistersAndClosesWithZ(t *testing.T) {
	// sin día: POST cash-sessions → 409 business_day_not_open
	// a1 POST business-days → 201; de nuevo → 409 business_day_open; owner → 403; a2 GET business-days/current → el mismo día
	// turno 1: a1 abre (5000) y vende 2 (9000); Z → 409 cash_session_open; b1 (otra agencia) Z → 403; a1 cierra X declarando 13500
	// turno 2: a2 abre (0), vende 1 (4500) y cierra X declarando 4500
	// a2 Z → 200: 2 shifts en orden de apertura, cash_sales_amount 13500, expected 18500, declared 18000,
	//   difference -500, sales_count 2, passenger_count 3
	// Z de nuevo → 409 business_day_closed; POST cash-sessions → 409 business_day_not_open; GET business-days/current → 404
	// 1 evento business_day_closed; auditoría business_day.opened = 1 y business_day.closed = 1
	// un día nuevo abre → 201 y, sin turnos, su Z → 200 con 0 shifts y totales en cero
}
func TestZRacingARegisterOpeningNeverLeavesARegisterInAClosedDay(t *testing.T) {
	// 20 rondas: abrir día; a la vez a1 abre caja y a2 hace el Z
	// cada ronda: (caja 201 y Z 409 cash_session_open) o (Z 200 y caja 409 business_day_not_open);
	//   si la caja abrió, a1 la cierra y a2 hace el Z antes de la siguiente ronda
	// al final: cajas 'open' en días 'closed' = 0
}
func TestRegisterWithoutBusinessDayClosesButCannotSell(t *testing.T) {
	// caja previa a la migración (INSERT sin business_day_id): venta → 409 business_day_not_open, sin venta ni reserva;
	// cierre X → 200 y su cash_session_closed lleva business_day_id null
}
func TestOnlyWorkersOperateBusinessDays(t *testing.T) { /* owner y admin → ErrForbidden en los tres métodos, pool nil */ }
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `cd backend && go test ./internal/salescash/... && TEST_DATABASE_URL=… go test -tags=integration ./cmd/api -run 'BusinessDay|ZRacing'`
Expected: FAIL: `OpenBusinessDay` no existe y `POST /business-days` responde 404.

- [ ] **Step 3: Add migration `000011_business_days`**

```sql
CREATE TABLE business_days (
    id uuid PRIMARY KEY DEFAULT uuidv7(), organization_id uuid NOT NULL, point_of_sale_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    opened_by uuid NOT NULL, opened_at timestamptz NOT NULL DEFAULT now(), closed_by uuid, closed_at timestamptz,
    UNIQUE (organization_id, point_of_sale_id, id),
    CHECK ((status = 'closed') = (closed_at IS NOT NULL)), CHECK ((closed_at IS NULL) = (closed_by IS NULL))
);
CREATE UNIQUE INDEX business_days_one_open_per_point ON business_days (organization_id, point_of_sale_id) WHERE status = 'open';
-- MATCH SIMPLE: las cajas anteriores quedan sin día; las nuevas, en un día del mismo punto.
ALTER TABLE cash_sessions ADD COLUMN business_day_id uuid,
    ADD CONSTRAINT cash_sessions_business_day_same_point FOREIGN KEY (organization_id, point_of_sale_id, business_day_id)
        REFERENCES business_days (organization_id, point_of_sale_id, id);
```

- [ ] **Step 4: Implement the rules**

- `OpenBusinessDay`: `sellerPoint`; insert (violación única → `ErrBusinessDayOpen`); encola `business_day_opened`; audita `business_day.opened`.
- `OpenSession`: dentro de la transacción, `repository.LockOpenDay(ctx, tx, orgID, posID)` (`… WHERE status = 'open' FOR SHARE`;
  sin fila → `ErrBusinessDayNotOpen`) y luego `InsertSession` con ese `business_day_id`.
- `CloseBusinessDay`: `sellerPoint`; `LockDayForClose` (`FOR UPDATE`, espera aperturas en curso; inexistente → 404);
  día de otro punto → `ErrForbidden`; cerrado → `ErrBusinessDayClosed`; alguna caja abierta del día → `ErrCashSessionOpen`;
  `DayShifts` arma un `CashSessionClosed` por caja (montos guardados al cerrar + conteos de ventas), ordenados por
  `opened_at, id`; cierra el día, encola `business_day_closed` con las sumas y audita `business_day.closed`.
- `RecordCashSale`: caja sin día → `ErrBusinessDayNotOpen` (después de los chequeos de dueño y estado); `CloseSession`
  y `RecordCashSale` copian `business_day_id` a sus eventos.
- Handler `business_days.go`, mapeo de los cuatro errores en `fail` y `api/openapi/v1.yaml`.

- [ ] **Step 5: Verify**

Run: `cd backend && go vet ./... && go test ./... && TEST_DATABASE_URL=… TEST_S3_…=… go test -tags=integration -race ./...`
Expected: PASS. Quitar temporalmente el `FOR SHARE` de `LockOpenDay` debe hacer fallar `TestZRacing…`; restaurarlo.

- [ ] **Step 6: Commit**

```bash
git add backend api/openapi/v1.yaml
git commit -m "feat: open business days and close them with a Z"   # + línea con la aprobación de las filas 6.1
```

#### Task 6.2: Reporte por día operativo y PDF del Z

**Files:**
- Create: `backend/migrations/000012_business_day_reports.{up,down}.sql`,
  `backend/internal/reporting/{model,repository,service}/business_day.go`, `backend/internal/reporting/service/z_close.go`
- Modify: `backend/internal/reporting/model/{daily_sales.go,cash_close.go}`,
  `backend/internal/reporting/repository/{daily_sales.go,cash_close.go}`,
  `backend/internal/reporting/service/{service.go,daily_sales.go,cash_close.go}`, `backend/internal/reporting/handler/handler.go`,
  `backend/internal/platform/pdf/pdf.go` (exportar `MaxLines`), `api/openapi/v1.yaml`
- Test: `backend/internal/reporting/service/z_close_test.go`, `backend/cmd/api/business_day_report_integration_test.go`
  (nuevos), una prueba nueva en `backend/internal/reporting/service/cash_close_test.go`; filas 6.2 de la tabla (con aprobación)

**Interfaces:**
- Consumes the 6.1 events.
- Migration `000012`: tabla `reported_business_days` (organization_id, id PK, point_of_sale_id, status, opened_by,
  opened_at, closed_by, closed_at); `daily_sales` se borra y se recrea con PK
  `(organization_id, business_day_id, departure_id, payment_method)` y las mismas columnas (la proyección por fecha de
  calendario no se migra, como dice el diseño); `cash_close_documents.cash_session_id` pasa a admitir null, gana
  `business_day_id uuid UNIQUE` y `CHECK (num_nonnulls(cash_session_id, business_day_id) = 1)`.
- Produces `model.BusinessDaySummary{ID, PointOfSaleID uuid.UUID; Status string; OpenedBy uuid.UUID; OpenedAt time.Time;
  ClosedBy *uuid.UUID; ClosedAt *time.Time}`, `model.DailySalesFilter{BusinessDayID, PointOfSaleID uuid.UUID}`,
  `model.DailySalesReport{BusinessDayID *uuid.UUID; Rows; Totals}` (sin `date`) y `CashCloseDocument.CashSessionID uuid.NullUUID`.
- Produces `Service.BusinessDays(ctx, p, orgID, pointID uuid.UUID) ([]model.BusinessDaySummary, error)`: del más
  reciente al más antiguo; el trabajador solo ve su punto (otro punto → 403).
- `Service.DailySales(ctx, p, orgID, f)`: sin `BusinessDayID`, el día más reciente de `PointOfSaleID` (trabajador: el
  suyo; propietario/admin sin punto: el más reciente de la organización); sin días → reporte vacío con
  `business_day_id: null`; día inexistente → 404; día de otro punto para un trabajador → 403.
- Produces `Documents.DayStatus(ctx, p, orgID, dayID uuid.UUID) (model.CashCloseStatus, error)` y
  `ZClosePDF(c contracts.BusinessDayClosed, rows []model.DailySalesRow) ([]byte, error)`; la descarga no cambia.
- Produces `GET /reports/business-days?point_of_sale_id=`, `GET /reports/daily-sales?business_day_id=&point_of_sale_id=`
  y `GET /business-days/{dayID}/report`.

- [ ] **Step 1: Write the failing tests** (y aplicar las filas 6.2 aprobadas)

```go
func TestZClosePDFListsShiftsTotalsAndSales(t *testing.T) {
	// 2 turnos y una fila Lima → Ica (2 ventas, 3 pasajeros, 13500). Contiene: "Cierre Z", el ID del día y del punto,
	// "Turno 1:", "Turno 2:", "Ventas del d", "Ventas en efectivo: S/ 135.00", "Diferencia: -S/ 5.00 \\(faltante\\)",
	// "Total por salidas: S/ 135.00", "Lima - Ica"
}
func TestZClosePDFFitsOnePageWithManyDepartures(t *testing.T) { /* 60 filas: sin error y termina con "ver Reporte diario" */ }
func TestCashReportPDFNamesItsBusinessDay(t *testing.T) { /* en cash_close_test.go: "D\xeda operativo: <id>" (í en WinAnsi) */ }
func TestDailySalesFollowsTheBusinessDayAcrossShifts(t *testing.T) {
	// A, día 1: 1 pasajero (4500), X, Z. A, día 2: turno a1, 1 pasajero, X; turno a2, 2 pasajeros, X (día abierto).
	// B: día propio, 1 pasajero
	// proyectar dos veces (reentrega) sin duplicar
	// a1 sin parámetro → día 2: business_day_id = día 2, 2 ventas, 3 pasajeros, 13500 (ambos turnos)
	// a1 ?business_day_id=día1 → 4500; b1 ?business_day_id=día2 → 403; uuid desconocido → 404
	// a1 GET reports/business-days → [día 2 open, día 1 closed]; ?point_of_sale_id=B → 403
	// owner: 3 días; ?point_of_sale_id=B → 1; daily-sales ?point_of_sale_id=B → 4500
}
func TestZCloseDocumentMatchesTheDailyReport(t *testing.T) {
	// dos turnos en A y Z; entregar dos veces por reporting.Consume y luego documents.Consume (como cmd/worker)
	// GET business-days/{día}/report → ready; un documento; PDF en organizations/<org>/z-closes/<día>.pdf
	// el PDF contiene "Ventas en efectivo: S/ X" y "Total por salidas: S/ X", con X = totals.total_amount del reporte del día
	// el owner descarga (302); b1 → 403 en el estado y en la descarga
}
func TestSaleEventWithoutBusinessDayDoesNotBlockDelivery(t *testing.T) {
	// un sale_confirmed sin business_day_id (anterior a la migración) se publica y no crea filas
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `cd backend && go test ./internal/reporting/... && TEST_DATABASE_URL=… go test -tags=integration ./cmd/api -run 'ZClose|BusinessDay|WithoutBusinessDay'`
Expected: FAIL: `ZClosePDF` no existe y `GET /reports/business-days` responde 404.

- [ ] **Step 3: Implement projections, report and Z PDF**

- `Service.Consume`: `sale_confirmed` → `FirstDelivery` y suma por día (sin `business_day_id`, se ignora);
  `business_day_opened` → insert `ON CONFLICT DO NOTHING`; `business_day_closed` → marca cerrado (repetible).
  Se borra `BusinessDate`.
- `Documents.Consume`: `business_day_closed` → filas del día de `daily_sales` → `ZClosePDF` → `organizations/<org>/z-closes/<día>.pdf`
  → documento con `ON CONFLICT (business_day_id) DO NOTHING`. El worker entrega en orden (`occurred_at, id`) y se
  detiene ante un error, así que las ventas del día ya están proyectadas cuando llega el Z.
- `ZClosePDF`, hora de Perú; título "Cierre Z del día operativo"; líneas en este orden: "Día operativo: <id>",
  "Punto de venta: <id>", "Apertura: dd/mm/aaaa hh:mm (hora de Perú) por <id>", "Cierre: … por <id>", "", por turno
  "Turno N: <cajero>, dd/mm hh:mm a dd/mm hh:mm" y "  Inicial S/ … · Ventas S/ … · Esperado S/ … · Declarado S/ … ·
  Diferencia S/ …", "", "Ventas del día: N (P pasajeros)", "Ventas en efectivo: S/ …", "Efectivo esperado: S/ …",
  "Efectivo declarado: S/ …", "Diferencia: … (faltante|sobrante)", "Total por salidas: S/ …" (suma de las filas), "",
  "Ventas por salida:" y por fila "Origen - Destino · dd/mm/aaaa hh:mm · N ventas, P pasajeros, S/ …" ("→" no existe
  en WinAnsi). Si no cabe en `pdf.MaxLines`, se corta y la última línea es "… y N líneas más: ver Reporte diario"
  (un error aquí bloquearía la cola del worker).
- `CashClosePDF` (X): agrega "Día operativo: <id>" bajo "Caja: …" cuando el evento trae día.

- [ ] **Step 4: Verify**

Run: las mismas suites de 6.1.
Expected: PASS. Quitar temporalmente el chequeo de punto del trabajador en `DailySales` debe hacer fallar
`TestDailySalesFollowsTheBusinessDayAcrossShifts`; restaurarlo.

- [ ] **Step 5: Commit**

```bash
git add backend api/openapi/v1.yaml
git commit -m "feat: report sales by business day and generate Z close PDFs"   # + aprobación de las filas 6.2
```

#### Task 6.3: Pantallas de día operativo y E2E

**Files:**
- Create: `frontend/src/features/cash/{businessDay.ts,BusinessDayCard.tsx}`
- Modify: `frontend/src/shared/api/{schemas.ts,client.ts}`, `frontend/src/features/cash/CashPage.tsx`,
  `frontend/src/features/reports/DailyReportPage.tsx`, `CLAUDE.md`
- Test: `frontend/src/features/cash/BusinessDay.test.tsx`, `frontend/src/features/reports/DailyReportDays.test.tsx`
  (nuevos); filas 6.3 de la tabla (con aprobación)

**Interfaces:**
- Consumes the 6.1 and 6.2 endpoints.
- Produces in `api`: `currentBusinessDay(orgId)` (404 → `null`), `openBusinessDay(orgId)`, `closeBusinessDay(orgId, dayId)`,
  `businessDayReportStatus(orgId, dayId)` (`cashCloseStatusSchema`), `businessDays(orgId, pointOfSaleId?)` y
  `dailySales(orgId, businessDayId)`, que reemplaza `(orgId, date, pointOfSaleId?)`.
- Produces `businessDaySchema`, `businessDayCloseSchema` (con `shifts`) y `businessDaySummarySchema`;
  `dailySalesReportSchema` pierde `date`.
- `errorMessage`: `business_day_open` "Ya hay un día operativo abierto en tu punto de venta.", `business_day_not_open`
  "Abre el día operativo antes de abrir caja.", `business_day_closed` "El día operativo ya está cerrado.",
  `cash_session_open` "Cierra la caja con el cierre X antes del cierre Z."

- [ ] **Step 1: Write the failing tests** (y aplicar las filas 6.3 aprobadas en las pruebas unitarias)

```tsx
it("asks to open the day before the register can open") // día 404: sin "Monto inicial"; "Abrir día" → POST business-days → aparece "Monto inicial"
it("disables the Z close while a register is open")     // día y caja abiertos → botón "Cierre Z" deshabilitado
it("closes the day with a Z and links its PDF once generated") // región "Cierre Z" con "Diferencia: -S/ 5.00 (faltante)";
  // enlace "Descargar reporte Z (PDF)" → …/documents/<id>/download; vuelve "Abrir día"
it("loads the most recent operational day and switches to an older one") // business-days [día 2 abierto, día 1 cerrado]:
  // pide business_day_id=día2; las opciones dicen "abierto"/"cerrado"; elegir día 1 pide business_day_id=día1
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `cd frontend && npx -y pnpm@12.18.0 test --run src/features/cash src/features/reports`
Expected: FAIL: no existe "Abrir día" ni la lista de días.

- [ ] **Step 3: Implement the screens**

- Caja: arriba, la tarjeta "Día operativo". Sin día: "No hay un día operativo abierto en tu punto de venta." y botón
  "Abrir día". Con día: "Abierto desde <fecha y hora>." y botón "Cierre Z", deshabilitado con una caja abierta y la
  nota "Cierra la caja con el cierre X antes del cierre Z.". El formulario de apertura solo aparece con día abierto;
  el de cierre aparece con cualquier caja abierta (también una anterior a la migración).
- Tras el Z, una región "Cierre Z": "Turnos: N", "Ventas: N (P pasajeros)", efectivo esperado y declarado, diferencia
  con faltante/sobrante, y "Descargar reporte Z (PDF)" cuando esté listo ("Generando el reporte Z…" mientras tanto).
- Reporte diario: el campo "Fecha" pasa a ser el selector "Día operativo", con opciones
  `[<punto> · ]<fecha y hora de apertura> · abierto|cerrado` (el punto solo para el propietario). Por defecto, el
  primero (el más reciente); cambiar de punto reinicia la elección; sin días: "Todavía no hay días operativos.".
- E2E (fila aprobada): "Abrir día" antes de "Abrir caja"; tras el PDF del X, "Cierre Z", la región "Cierre Z" con
  "-S/ 5.00 (faltante)" y el PDF del Z descargable (200, `application/pdf`, `%PDF-`).

- [ ] **Step 4: Verify the whole stack**

Run: `docker compose --profile development up --build -d` (aplica las migraciones), luego
`cd frontend && npx -y pnpm@12.18.0 test --run && npx -y pnpm@12.18.0 build`, y el E2E con `E2E_ADMIN_*`.
Expected: PASS en todo; también las suites de backend de 6.1.

- [ ] **Step 5: Update docs and commit**

`CLAUDE.md`: Tarea 6 completa y "Siguiente: Ola 2". Anotar aquí lo implementado, como en las tareas anteriores.

```bash
git add frontend CLAUDE.md docs
git commit -m "feat: add business day and Z close screens"   # + aprobación de las filas 6.3
```
