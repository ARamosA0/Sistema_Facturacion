# Fundación local y acceso multiempresa Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Repositorio objetivo:** `https://github.com/ARamosA0/Sistema_Facturacion.git`

**Goal:** Construir la base ejecutable local: monolito Go modular, interfaz React, PostgreSQL y acceso seguro multiempresa en Docker.

**Architecture:** El backend será un monolito modular HTTP con límites `internal/<dominio>` y contratos de aplicación que se conservarán al extraer servicios. PostgreSQL es transaccional y las rutas HTTP derivan la organización y el punto de venta desde una sesión opaca, nunca del cuerpo enviado por el navegador. React consume solamente `/v1` mediante el proxy de desarrollo.

**Tech Stack:** Go 1.26, `net/http` + `chi`, `pgx`, `golang-migrate`; React 19 + TypeScript + Vite, React Router, TanStack Query, React Hook Form y Zod; PostgreSQL 18; Docker Compose; MinIO local.

**Spec:** `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`

## Global Constraints

- Backend Go, frontend React y PostgreSQL son obligatorios; los tres se ejecutan en Docker durante desarrollo.
- Desarrollo usa un monolito modular; producción extraerá servicios sin cambiar contratos de dominio.
- Todo acceso se aísla por `organization_id`; cada trabajador está asignado a exactamente un punto de venta.
- El frontend no accede a PostgreSQL, S3 ni credenciales de cobro.
- Secretos y credenciales no se versionan ni se escriben en logs.
- Las acciones sensibles conservan actor, instante, origen y valores antes/después en auditoría inmutable.

## Review Focus

- Sesión expirada o revocada: la API debe responder 401, borrar la cookie y no aceptar la organización recibida del cliente; se prueba en la tarea 3.
- Trabajador con un `point_of_sale_id` distinto: debe recibir 403 aunque conozca un identificador válido; se prueba en la tarea 3.
- Usuario de otra organización: las búsquedas y mutaciones no deben revelar existencia de recursos; se prueba en la tarea 3.
- Credencial o contraseña en logs/configuración: los sanitizadores y archivos de ejemplo nunca incluyen su valor; se prueba en la tarea 1.
- Migración aplicada sobre una base vacía: debe crear el esquema y permitir el alta del primer propietario; se prueba en la tarea 2.

---

## Estructura que quedará creada

| Ruta | Responsabilidad |
| --- | --- |
| `backend/cmd/api/main.go` | configuración, router HTTP, apagado ordenado |
| `backend/cmd/worker/main.go` | consumidor local de tareas; sin reglas de venta |
| `backend/internal/platform/{config,db,httpx,auth,audit}/` | capacidades transversales sin lógica de negocio |
| `backend/internal/identity/` | organizaciones, usuarios, puntos de venta, sesiones y autorización |
| `backend/migrations/` | migraciones SQL versionadas y reversibles cuando sea seguro |
| `api/openapi/v1.yaml` | contrato HTTP público versionado |
| `frontend/src/{app,features,shared}/` | rutas, funcionalidades y cliente de API tipado |
| `compose.yaml`, `compose.dev.yaml` | entorno reproducible: `web`, `api`, `worker`, `db`, `minio` |
| `.env.example`, `backend/.env.example` | nombres de variables sin secretos reales |
| `backend/Dockerfile`, `frontend/Dockerfile` | imágenes de desarrollo y producción multi-stage |

### Task 1: Repositorio ejecutable y entorno Docker local

**Files:**
- Create: `compose.yaml`, `compose.dev.yaml`, `.env.example`, `.gitignore`, `README.md`
- Create: `backend/{go.mod,go.sum,Dockerfile,cmd/api/main.go,cmd/worker/main.go}`
- Create: `frontend/{package.json,pnpm-lock.yaml,vite.config.ts,Dockerfile,src/main.tsx}`
- Test: `backend/internal/platform/config/config_test.go`, `frontend/src/app/App.test.tsx`

**Interfaces:**
- Produces: `docker compose --profile development up --build` exposes web `:5173`, API `:8080`, PostgreSQL `:5432` y MinIO `:9000`.
- Produces: `config.Load() (config.Config, error)`; no devuelve ni registra valores secretos.

- [ ] **Step 1: Write failing tests for required configuration and initial React render**

```go
func TestLoadRejectsMissingDatabaseURL(t *testing.T) { /* error mentions DATABASE_URL only */ }
```

```tsx
it("renders the sign-in route", () => expect(screen.getByRole("heading", {name: /iniciar sesión/i})).toBeVisible())
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `cd backend && go test ./internal/platform/config` and `cd frontend && pnpm test --run src/app/App.test.tsx`  
Expected: FAIL because the packages and routes do not exist.

- [ ] **Step 3: Create the pinned Go/React projects, Dockerfiles and Compose services**

Use non-root runtime images, named volume `postgres_data` only for local data, health checks for `db` and `api`, and `depends_on` conditions. `config.Load` validates host/port/URLs but logs only variable names. `README.md` documents `cp .env.example .env` and the single startup command.

- [ ] **Step 4: Verify containers and test suites**

Run: `docker compose --profile development up --build -d && docker compose ps && cd backend && go test ./... && cd ../frontend && pnpm test --run`  
Expected: all declared services healthy; both suites PASS.

- [ ] **Step 5: Commit**

```bash
git add compose.yaml compose.dev.yaml .env.example README.md backend frontend .gitignore
git commit -m "chore: bootstrap local Go React and PostgreSQL stack"
```

### Task 2: Esquema, migraciones y auditoría inmutable

**Files:**
- Create: `backend/migrations/000001_identity.up.sql`, `backend/migrations/000001_identity.down.sql`
- Create: `backend/internal/platform/db/migrate.go`, `backend/internal/platform/audit/{service.go,repository.go}`
- Test: `backend/internal/platform/db/migrate_integration_test.go`, `backend/internal/platform/audit/service_test.go`

**Interfaces:**
- Produces tables `organizations`, `points_of_sale`, `users`, `sessions`, `audit_events` with UUID primary keys and mandatory `organization_id` where applicable.
- Produces: `audit.Service.Record(ctx context.Context, event audit.Event) error`, where `Event` contains actor, action, resource, request ID, before JSON and after JSON.

- [ ] **Step 1: Write failing migration and append-only audit tests**

```go
func TestMigrateEmptyDatabaseCreatesFirstOwnerPrerequisites(t *testing.T) { /* tables and constraints exist */ }
func TestAuditEventCannotBeUpdatedOrDeleted(t *testing.T) { /* database rejects both */ }
```

- [ ] **Step 2: Run integration tests against the Compose PostgreSQL database**

Run: `cd backend && DATABASE_URL="$TEST_DATABASE_URL" go test -tags=integration ./internal/platform/...`  
Expected: FAIL because no migrations or audit schema exist.

- [ ] **Step 3: Implement migration runner and first SQL migration**

Create database constraints for one organization per point/user relation, a unique non-null `users.point_of_sale_id` only for worker role, timestamps in UTC and triggers that reject `UPDATE`/`DELETE` on `audit_events`. The down migration may remove the whole initial schema only in a disposable environment.

- [ ] **Step 4: Re-run migration, audit and full backend tests**

Run: `cd backend && go test -tags=integration ./internal/platform/... && go test ./...`  
Expected: PASS; a second migration execution is a no-op.

- [ ] **Step 5: Commit**

```bash
git add backend/migrations backend/internal/platform/db backend/internal/platform/audit
git commit -m "feat: add tenant identity schema and immutable audit log"
```

### Task 3: Identidad, sesión y autorización por organización/punto de venta

**Files:**
- Create: `backend/internal/identity/{model.go,service.go,repository.go,http.go,policy.go}`
- Modify: `backend/cmd/api/main.go`, `api/openapi/v1.yaml`
- Test: `backend/internal/identity/{service_test.go,http_test.go,repository_integration_test.go}`

**Interfaces:**
- Consumes: `audit.Service.Record`, PostgreSQL migrated in task 2.
- Produces: `identity.Principal{UserID, OrganizationID, Role, PointOfSaleID}`.
- Roles: `admin` (plataforma, sin organización; accede a todas con auditoría obligatoria — migración `000002_admin_role`), `owner`, `worker`. Para `admin`, `OrganizationID` del principal es nulo y la organización objetivo se toma de la ruta, siempre auditada.
- Produces: `identity.Service.SignIn(ctx context.Context, email, password string) (identity.Session, error)` and `Require(role ...identity.Role) func(http.Handler) http.Handler`.
- Produces endpoints `POST /v1/auth/sign-in`, `POST /v1/auth/sign-out`, `GET /v1/me`, `POST /v1/organizations`, `POST /v1/organizations/{id}/workers`.

- [ ] **Step 1: Write failing tests for password sign-in, revoked session, cross-tenant access and single assignment**

```go
func TestWorkerCannotReadAnotherPointOfSale(t *testing.T) { /* want 403 */ }
func TestCreateWorkerRejectsSecondPointOfSaleAssignment(t *testing.T) { /* constraint error */ }
func TestRevokedSessionReturnsUnauthorized(t *testing.T) { /* want 401 */ }
```

- [ ] **Step 2: Run identity tests**

Run: `cd backend && go test ./internal/identity -run 'Test(Worker|CreateWorker|Revoked)'`  
Expected: FAIL because service and routes do not exist.

- [ ] **Step 3: Implement opaque session authentication and policies**

Hash passwords with Argon2id, store only a session digest and send its opaque ID in a `Secure`, `HttpOnly`, `SameSite=Lax` cookie. Derive the principal in middleware; repositories require it as their first domain argument. Owners can create workers and points; workers receive no administration route. Write audit entries for sign-in/out, worker creation, organization updates and point assignment.

- [ ] **Step 4: Verify API contract and authorization tests**

Run: `cd backend && go test -tags=integration ./internal/identity/... && go test ./...`  
Expected: PASS; responses to cross-tenant resources are 404/403 according to the contract and contain no foreign data.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/identity backend/cmd/api/main.go api/openapi/v1.yaml
git commit -m "feat: add multi-tenant identity and point-of-sale authorization"
```

### Task 4: Aplicación React autenticada y administración inicial

**Files:**
- Create: `frontend/src/shared/api/{client.ts,schemas.ts}`, `frontend/src/shared/auth/{session.tsx,guards.tsx}`
- Create: `frontend/src/features/{auth,organization,points-of-sale,workers}/`
- Modify: `frontend/src/app/{App.tsx,routes.tsx}`
- Test: `frontend/src/features/{auth,workers}/**/*.test.tsx`, `frontend/e2e/auth-and-worker.spec.ts`

**Interfaces:**
- Consumes the v1 auth/organization endpoints from task 3.
- Produces owner routes `/organization`, `/points-of-sale`, `/workers`; worker landing route `/sales` is guarded by the principal returned by `GET /v1/me`.

- [ ] **Step 1: Write failing UI tests for sign-in, role redirect and worker creation form validation**

```tsx
it("sends an owner to organization administration", async () => { /* mock GET /v1/me role owner */ })
it("requires one point of sale before submitting a worker", async () => { /* form blocks submit */ })
```

- [ ] **Step 2: Run frontend unit and browser tests**

Run: `cd frontend && pnpm test --run && pnpm exec playwright test e2e/auth-and-worker.spec.ts`  
Expected: FAIL until the routes and API client exist.

- [ ] **Step 3: Implement typed API client, session provider and owner/worker screens**

Validate all API payloads with Zod at the edge. Render server authorization failures without assuming browser state is authoritative. Do not display or accept payment/fiscal credentials in this phase.

- [ ] **Step 4: Verify the complete local sign-in flow**

Run: `cd frontend && pnpm test --run && pnpm exec playwright test e2e/auth-and-worker.spec.ts`  
Expected: PASS against the Compose API; owner-only navigation is absent for workers.

- [ ] **Step 5: Commit**

```bash
git add frontend/src frontend/e2e
git commit -m "feat: add authenticated organization administration UI"
```

### Task 5: Contratos internos y preparación para extracción de servicios

**Files:**
- Create: `backend/internal/contracts/{events.go,ids.go}`, `backend/internal/platform/outbox/{repository.go,dispatcher.go}`
- Create: `docs/architecture/module-boundaries.md`
- Test: `backend/internal/platform/outbox/repository_integration_test.go`, `backend/internal/contracts/contracts_test.go`

**Interfaces:**
- Produces `contracts.Event{ID, Name, OrganizationID, AggregateID, OccurredAt, Payload, CorrelationID}`.
- Produces `outbox.Repository.Enqueue(ctx context.Context, tx pgx.Tx, event contracts.Event) error`.

- [ ] **Step 1: Write failing tests for atomic outbox persistence and event JSON compatibility**

```go
func TestEventIsNotPersistedWhenDomainTransactionRollsBack(t *testing.T) { /* outbox count is zero */ }
func TestEventPayloadRoundTripsWithoutUntypedIDs(t *testing.T) { /* exact schema */ }
```

- [ ] **Step 2: Run outbox tests**

Run: `cd backend && go test -tags=integration ./internal/platform/outbox ./internal/contracts`  
Expected: FAIL because the event schema and table do not exist.

- [ ] **Step 3: Add the outbox migration, contracts and boundary document**

Document allowed imports: domains can import `platform` and `contracts`, never another domain's repository. The initial dispatcher can log/mark delivery locally; it must not fabricate business events.

- [ ] **Step 4: Verify transaction and package boundaries**

Run: `cd backend && go test -tags=integration ./internal/platform/outbox ./internal/contracts && go test ./...`  
Expected: PASS; static import check rejects direct cross-domain repository import.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/contracts backend/internal/platform/outbox backend/migrations docs/architecture
git commit -m "feat: establish domain event contracts and transactional outbox"
```
