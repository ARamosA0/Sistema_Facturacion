# Ola 1.5 — Cambios por rol Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Que cada rol vea y haga lo que le corresponde: el trabajador solo lo suyo y con contraseña en los cierres; el propietario administra trabajadores, conductores, su ficha y los días con sus cajas; el admin administra organizaciones y consulta sus ventas tras volver a identificarse.

**Architecture:** La contraseña de los cierres viaja en la misma petición y `salescash` la verifica con una función que `identity` deja en el contexto, como el `Principal`. La verificación del admin marca la sesión por 15 minutos y `reporting` la exige. Las cajas del día y las ventas por caja son proyecciones de `reporting` alimentadas por eventos. `identity` consulta a `salescash` si un trabajador tiene caja abierta mediante una interfaz de `contracts` conectada en `cmd/api`.

**Tech Stack:** Go 1.26, PostgreSQL 18, `pgx`, `chi`; React 19 + TypeScript, TanStack Query, React Hook Form + Zod; Vitest, Playwright.

**Spec:** `docs/superpowers/specs/2026-11-24-ola-1-5-roles-design.md`

## Global Constraints

- Requiere la Ola 1 completa (`2026-11-05-transport-sales-implementation-plan.md`, tareas 1–6).
- Migraciones nuevas desde `000014`; no se modifican las existentes.
- Pantallas con el estilo actual: el rediseño visual es la Ola 1.6.
- Ventana de verificación del admin: **15 minutos**. **5** intentos fallidos de reautenticación en una sesión la revocan.
- Contraseña incorrecta → 403 `invalid_password`; admin sin verificación vigente → 403 `reauthentication_required`. Nunca 401 `unauthenticated` (el frontend cierra la sesión con ese código).
- DNI: 8 dígitos, único por organización (en usuarios y en conductores). Categorías de licencia: `A-I`, `A-IIa`, `A-IIb`, `A-IIIa`, `A-IIIb`, `A-IIIc`.
- Datos personales opcionales en la API (formato validado si vienen) y obligatorios en los formularios.
- La razón social y el RUC solo los cambia el admin. El propietario no abre días ni cajas, no vende y no hace el Z.
- Límites de módulo: nadie lee tablas ajenas; las consultas entre módulos van por `contracts`.

## Review Focus

- Un trabajador que pide por la API el X de otra caja, un X suyo anterior o un Z que no hizo: 403; se prueba en la tarea 3.
- Contraseña incorrecta en un cierre: la caja sigue abierta y la sesión sigue viva; se prueba en las tareas 1, 2 y 6.
- Trabajador dado de baja con una sesión abierta: su siguiente petición es 401; se prueba en la tarea 4.
- Caja abandonada cerrada por el propietario: después el trabajador puede hacer el Z; se prueba en la tarea 2.
- Admin con la verificación vencida: los reportes responden `reauthentication_required` y la ficha de la organización sigue accesible; se prueba en la tarea 3.

---

## Estructura que quedará creada

| Ruta | Responsabilidad |
| --- | --- |
| `backend/internal/contracts/{reauthentication.go,cash.go,registers.go}` | ventana y errores de reautenticación, comprobación de contraseña en el contexto, `cash_session_opened`, interfaz de cajas abiertas |
| `backend/internal/identity/…/{reauthentication,user,organization}.go` | reautenticación, ficha de usuarios, baja, alta de propietarios, ficha de la organización |
| `backend/internal/salescash/…` | cierres con contraseña, cierre por el propietario, `closed_by`, `HasOpenCashSession` |
| `backend/internal/reporting/…/{cash_session,day_detail}.go` | cajas proyectadas, ventas por caja, detalle de día, reglas de acceso |
| `backend/internal/transport/…/driver.go` | conductores y su asignación a salidas |
| `frontend/src/features/{cash,reports,points-of-sale,workers,organization,drivers,departures,admin}/` | pantallas por rol |

### Cambios a pruebas existentes

Cada fila requiere aprobación explícita antes de editar la prueba; la aprobación se registra en el commit de la tarea.

| Tarea | Archivo · prueba | Por qué falla | Cambio propuesto |
| --- | --- | --- | --- |
| 2 | `backend/cmd/api/cash_close_integration_test.go` · helper `closeSession` | el X exige `password` | enviar `"password": password` en el cuerpo |
| 2 | `backend/cmd/api/business_day_integration_test.go` · helper `closeDay` | el Z exige `password` | enviar `{"password": password}` |
| 2 | `backend/internal/salescash/service/service_test.go` · `TestCloseSessionRejectsNegativeDeclaredAmountAndNonWorkers` | `CloseSession` gana el parámetro `password` y el propietario ya puede cerrar | pasar `"pw"`; el caso de rol sin permiso usa un admin en lugar del propietario |
| 2 | ídem · `TestOnlyWorkersOperateBusinessDays` | `CloseBusinessDay` gana el parámetro `password` | pasar `"pw"` |
| 3 | `backend/cmd/api/daily_sales_integration_test.go` · `TestDailySalesLimitsWorkerToOwnPointAndLetsOwnerFilterAllPoints` | el trabajador ya no lee `daily-sales` | la lectura `mine` del trabajador pasa a `GET /reports/my-cash-session` con las mismas aserciones; el resto igual |
| 3 | `backend/cmd/api/daily_sales_labels_integration_test.go` · `TestDailySalesRowsCarryRouteAndDepartureTime` | ídem | leer el reporte como el propietario |
| 3 | `backend/cmd/api/business_day_report_integration_test.go` · `TestDailySalesFollowsTheBusinessDayAcrossShifts` | el trabajador ya no lee días ni reportes por día | las lecturas de a1/b1 las hace el propietario con `?point_of_sale_id=<A>`; se agrega que a1 recibe 403 en `daily-sales` y `business-days` |
| 3 | ídem · `TestZCloseDocumentMatchesTheDailyReport` | a1 no hizo el Z: ya no ve su estado ni el reporte | el estado lo lee a2 (quien hizo el Z) y el reporte el propietario; se agrega que a1 recibe 403 |
| 4 | `frontend/src/features/workers/WorkersPage.test.tsx` · `creates the worker…`, `explains a conflict…` | el formulario exige nombres, apellidos, DNI y teléfono | llenarlos; el cuerpo esperado los incluye |
| 4 | `frontend/e2e/auth-and-worker.spec.ts` | ídem | llenar esos campos al crear el trabajador |
| 4 | `frontend/e2e/cash-sale-close.spec.ts` | ídem (fila agregada al implementar) | llenar esos campos al crear el trabajador |
| 6 | `frontend/src/features/cash/CashPage.test.tsx` | el X pide contraseña | escribirla antes de "Cerrar caja"; el cuerpo esperado la incluye |
| 6 | `frontend/src/features/cash/BusinessDay.test.tsx` · `closes the day with a Z…`, `refreshes the day when another worker already closed it` | el Z pide contraseña | escribirla antes de "Cierre Z" |
| 6 | `frontend/src/features/reports/DailyReportPage.test.tsx` · `shows the worker's day by route…` | el trabajador ve su caja (`GET /reports/my-cash-session`) | cambiar los mocks a ese endpoint; las aserciones de rutas y totales igual |
| 6 | `frontend/src/features/reports/DailyReportDays.test.tsx` · ambas | el selector de días ya no es del trabajador | usar `ownerPrincipal` y el mock de puntos de venta |
| 6 | `frontend/e2e/cash-sale-close.spec.ts` | X y Z piden contraseña | escribirla en ambos cierres |

### Task 1: Reautenticación

**Files:**
- Create: `backend/migrations/000014_session_reauthentication.{up,down}.sql`, `backend/internal/contracts/reauthentication.go`,
  `backend/internal/identity/service/reauthentication.go`, `backend/internal/identity/handler/reauthentication.go`
- Modify: `backend/internal/contracts/principal.go`, `backend/internal/platform/httpx/response.go`,
  `backend/internal/identity/{repository/session.go,handler/handler.go,handler/middleware.go}`, `api/openapi/v1.yaml`
- Test: `backend/internal/contracts/contracts_test.go` (pruebas nuevas), `backend/internal/identity/handler/reauthentication_integration_test.go`

**Interfaces:**
- Produces in `contracts`: `const ReauthenticationWindow = 15 * time.Minute`; `ErrInvalidPassword`, `ErrReauthenticationRequired`;
  `Principal.ReauthenticatedAt time.Time` (`json:"-"`, cero si nunca); `func (p Principal) RecentlyReauthenticated(now time.Time) bool`;
  `type PasswordCheck func(ctx context.Context, password string) error`; `WithPasswordCheck(ctx, PasswordCheck) context.Context`;
  `CheckPassword(ctx, password string) error` (sin función en el contexto → error, nunca éxito).
- `httpx.Fail`: `ErrInvalidPassword` → 403 `invalid_password`; `ErrReauthenticationRequired` → 403 `reauthentication_required`.
- Produces `identity.Service.Reauthenticate(ctx, p model.Principal, password string) error` y `POST /v1/auth/reauthenticate`
  (`{password}` → 204). El middleware `authenticate` deja en el contexto un `PasswordCheck` que llama a `Reauthenticate` con
  el principal de la sesión.

- [x] **Step 1: Write the failing tests**

```go
func TestRecentlyReauthenticatedHonorsTheWindow(t *testing.T) { /* cero → false; hace 14 min → true; hace 15 min → false */ }
func TestCheckPasswordWithoutACheckInContextFails(t *testing.T) { /* error distinto de nil */ }
func TestReauthenticateStampsTheSessionAndAudits(t *testing.T) {
	// contraseña correcta → 204; sessions.reauthenticated_at no nulo; audit session.reauthenticated
	// incorrecta → 403 {"error":"invalid_password"}; GET /me sigue en 200; audit session.reauthentication_failed
}
func TestFiveFailedReauthenticationsRevokeTheSession(t *testing.T) { /* 5 incorrectas → GET /me 401 */ }
```

- [x] **Step 2: Run them and see them fail**

Run: `cd backend && go test ./internal/contracts && TEST_DATABASE_URL=… go test -tags=integration ./internal/identity/handler -run Reauthenticat`
Expected: FAIL: `RecentlyReauthenticated` no existe y `/auth/reauthenticate` responde 404.

- [x] **Step 3: Implement**

Migración: `sessions` gana `reauthenticated_at timestamptz` y `failed_reauthentications integer NOT NULL DEFAULT 0 CHECK (failed_reauthentications >= 0)`.
`Reauthenticate` verifica con `verifyPassword` en su propia transacción (el fallo debe persistir aunque la acción falle):
éxito → marca la hora y pone el contador en 0; fallo → suma 1 y, al llegar a 5, revoca la sesión; audita ambos casos y
devuelve `ErrInvalidPassword`. `FindActiveSession` lee `reauthenticated_at`.

- [x] **Step 4: Verify**

Run: `cd backend && go vet ./... && go test ./... && TEST_DATABASE_URL=… go test -tags=integration -race ./...`
Expected: PASS.

- [x] **Step 5: Commit** — `feat: reauthenticate sessions with the password`

### Task 2: Cierres con contraseña y cierre por el propietario

**Files:**
- Create: `backend/migrations/000015_cash_session_closed_by.{up,down}.sql`, `backend/cmd/api/reauthenticated_close_integration_test.go`
- Modify: `backend/internal/contracts/cash.go`, `backend/internal/salescash/{model/cash_session.go,repository/cash_session.go,service/cash_session.go,service/business_day.go,handler/cash_sessions.go,handler/business_days.go}`, `api/openapi/v1.yaml`
- Test changes (aprobación): filas de la tarea 2.

**Interfaces:**
- Consumes `contracts.CheckPassword` (tarea 1).
- Produces `contracts.EventCashSessionOpened = "cash_session_opened"` y `CashSessionOpened{CashSessionID, BusinessDayID, PointOfSaleID, OpenedBy uuid.UUID; OpenedAt time.Time; OpeningAmount int64; Currency string}`;
  `CashSessionClosed.ClosedBy uuid.UUID` (`closed_by`); `CashSession.ClosedBy *uuid.UUID`.
- `Service.CloseSession(ctx, p, orgID, sessionID uuid.UUID, declared int64, password string) (model.CashSession, error)`:
  la cierra el trabajador que la abrió o un propietario de la organización (cualquier caja); admin → 403.
- `Service.CloseBusinessDay(ctx, p, orgID, dayID uuid.UUID, password string) (contracts.BusinessDayClosed, error)`.
- Cuerpos: X `{declared_amount, password}`, Z `{password}`. Sin contraseña → 422 `password`; incorrecta → 403 `invalid_password`.

- [x] **Step 1: Write the failing tests** (y aplicar las filas aprobadas)

```go
func TestClosingRequiresThePassword(t *testing.T) {
	// X con contraseña errónea → 403 invalid_password; la caja sigue abierta; sin cash_session_closed
	// Z con contraseña errónea → 403 invalid_password; el día sigue abierto
}
func TestOwnerClosesAnAbandonedRegister(t *testing.T) {
	// a1 abre y vende; el propietario cierra con 13500 y su contraseña → 200, closed_by = propietario
	// cash_session_closed lleva closed_by del propietario; a1 cerrando después → 409 cash_session_closed
	// a2 hace el Z → 200; el admin cerrando una caja → 403; el propietario haciendo el Z → 403
}
func TestOpeningARegisterPublishesItsOpening(t *testing.T) { /* un cash_session_opened con caja, día y monto inicial */ }
```

- [x] **Step 2: Run them and see them fail**

Run: `cd backend && TEST_DATABASE_URL=… go test -tags=integration ./cmd/api -run 'ClosingRequires|AbandonedRegister|PublishesItsOpening'`
Expected: FAIL: el cuerpo con `password` se rechaza (campo desconocido) y no existe `cash_session_opened`.

- [x] **Step 3: Implement**

Migración: `cash_sessions.closed_by uuid`; las cerradas antes toman `opened_by` (solo quien abría podía cerrar). Los eventos `cash_session_closed` anteriores traen `closed_by` vacío (`uuid.Nil`): `reporting` lo lee como `opened_by`. Orden en `CloseSession`: rol y punto, validación de
montos y contraseña vacía, `contracts.CheckPassword`, luego la transacción actual con `closed_by = p.UserID`. `OpenSession`
encola `cash_session_opened`. OpenAPI: cuerpos nuevos y códigos.

- [x] **Step 4: Verify** — las suites completas de backend. Expected: PASS.

- [x] **Step 5: Commit** — `feat: confirm closes with the password and let owners close abandoned registers` (+ aprobación de las filas)

### Task 3: Cajas proyectadas, alcance del trabajador y verificación del admin en reportes

**Files:**
- Create: `backend/migrations/000016_cash_session_reports.{up,down}.sql`,
  `backend/internal/reporting/{model,repository,service}/cash_session.go`, `backend/internal/reporting/service/day_detail.go`,
  `backend/cmd/api/report_access_integration_test.go`
- Modify: `backend/internal/reporting/service/{service.go,daily_sales.go,business_day.go,cash_close.go,z_close.go}`,
  `backend/internal/reporting/handler/handler.go`, `api/openapi/v1.yaml`
- Test changes (aprobación): filas de la tarea 3.

**Interfaces:**
- Consumes `cash_session_opened`, `CashSessionClosed.ClosedBy`, `Principal.RecentlyReauthenticated`.
- Migración: `reported_cash_sessions` (id, organization_id, point_of_sale_id, business_day_id nulo, opened_by, opened_at,
  opening_amount, status, closed_at, closed_by, cash_sales_amount, expected_amount, declared_amount, difference_amount,
  sales_count, passenger_count) y `cash_session_sales` (como `daily_sales` pero con PK `(organization_id, cash_session_id, departure_id, payment_method)`).
- Produces `model.CashSessionSummary` (esas columnas más `DocumentID *uuid.UUID` del PDF del X),
  `model.CashSessionReport{CashSession *CashSessionSummary; Rows []DailySalesRow; Totals DailySalesTotals}` y
  `model.DayDetail{Day BusinessDaySummary; CashSessions []CashSessionSummary; ZDocumentID *uuid.UUID; Totals DailySalesTotals}`.
- Produces `Service.MyCashSession(ctx, p, orgID) (model.CashSessionReport, error)` (solo trabajador: su caja abierta o la
  última que abrió) y `Service.DayDetail(ctx, p, orgID, dayID) (model.DayDetail, error)`.
- Produces `GET /reports/my-cash-session` y `GET /reports/business-days/{dayID}` (cajas en orden de apertura).
- `DailySales`, `BusinessDays`, `DayDetail` y los documentos: propietario y admin; el admin necesita `RecentlyReauthenticated`;
  el trabajador → 403, salvo sus documentos: el X si `closed_by` es él y es la última caja que cerró; el Z si `closed_by`
  del día es él y es el último día cerrado de su punto.
  `cash_close_documents` guarda `closed_by` y `closed_at` para aplicar esa regla sin depender de otra proyección
  (los documentos anteriores quedan nulos: el trabajador ya no los descarga). `BusinessDaySummary` gana `total_amount`.

- [x] **Step 1: Write the failing tests** (y aplicar las filas aprobadas)

```go
func TestWorkerSeesOnlyItsOwnRegister(t *testing.T) {
	// a1 vende 2 y cierra; a2 vende 1 en otra caja del mismo día → my-cash-session de a1: su caja, 9000
	// a1 vuelve a abrir → my-cash-session muestra la caja nueva (vacía, open); a1 → 403 en daily-sales y business-days
}
func TestWorkerDownloadsOnlyItsLastXAndTheZItClosed(t *testing.T) {
	// a1 cierra X1 y luego X2: X2 descargable, X1 → 403; X de a2 → 403
	// a2 hace el Z: a2 lo descarga, a1 → 403; tras otro día cerrado por a2, el Z anterior → 403 para a2
}
func TestOwnerSeesEveryRegisterOfTheDay(t *testing.T) {
	// a1 cerrada y a2 abierta → GET business-days/{día}: 2 cajas, estados closed y open, DocumentID del X de a1, Z nulo
}
func TestAdminNeedsARecentReauthenticationForReports(t *testing.T) {
	// sin verificación → 403 reauthentication_required en daily-sales, business-days, detalle y descarga
	// GET /organizations/{org} y points-of-sale → 200; tras POST /auth/reauthenticate → 200
	// reauthenticated_at hace 16 min (UPDATE) → 403 reauthentication_required
}
func TestCashReportPDFSaysWhenTheOwnerClosedIt(t *testing.T) { /* unitaria: ClosedBy != OpenedBy → "Cerrada por el propietario" */ }
```

- [x] **Step 2: Run them and see them fail**

Run: `cd backend && go test ./internal/reporting/... && TEST_DATABASE_URL=… go test -tags=integration ./cmd/api -run 'OwnRegister|LastX|EveryRegister|AdminNeeds'`
Expected: FAIL: `my-cash-session` responde 404 y el admin lee sin verificación.

- [x] **Step 3: Implement**

`Consume`: `cash_session_opened` → upsert abierta; `cash_session_closed` → upsert cerrada (una caja anterior sin
apertura entra cerrada); `sale_confirmed` → además de `daily_sales`, `cash_session_sales` en la misma transacción.
Una función `authorizeReports(p, orgID)` (propietario/admin y verificación del admin) para todas las lecturas por día. El
PDF del X agrega "Cerrada por el propietario: <id>" cuando `ClosedBy != OpenedBy`.

- [x] **Step 4: Verify** — suites completas. Quitar temporalmente la regla "última caja que cerró" debe hacer fallar
`TestWorkerDownloadsOnlyItsLastXAndTheZItClosed`; restaurarla. Expected: PASS.

- [x] **Step 5: Commit** — `feat: scope reports to the worker's register and gate admin reads` (+ aprobación de las filas)

### Task 4: Usuarios con ficha, baja y ficha de la organización

**Files:**
- Create: `backend/migrations/000017_user_and_organization_profiles.{up,down}.sql`, `backend/internal/contracts/registers.go`,
  `backend/internal/identity/{service,repository,handler}/user.go` (lista, detalle, edición, baja), `backend/internal/salescash/service/registers.go`,
  `backend/cmd/api/users_integration_test.go`
- Modify: `backend/internal/identity/{model/user.go,model/organization.go,service/worker.go,service/organization.go,service/auth.go,repository/session.go,repository/user.go,repository/organization.go,handler/handler.go,handler/organizations.go,handler/workers.go}`,
  `backend/cmd/api/main.go`, `api/openapi/v1.yaml`, `frontend/src/features/workers/WorkersPage.tsx`, `frontend/src/shared/api/{schemas.ts,client.ts}`
- Test changes (aprobación): filas de la tarea 4.

**Interfaces:**
- Produces `contracts.CashRegisters interface { HasOpenCashSession(ctx context.Context, orgID, userID uuid.UUID) (bool, error) }`,
  implementada por `salescash.Service`; `identity.Service.CashRegisters contracts.CashRegisters` se asigna en `newAPI` (sin
  asignar → error, nunca "sin caja").
- `User` gana `FirstName, LastName, DNI, Phone *string`, `Status string` (`active`/`inactive`), `CreatedAt time.Time`,
  `DeactivatedAt *time.Time`; `UserDetail{User; HasOpenCashSession bool}`. `Organization` gana `TradeName, FiscalAddress,
  Department, Province, District, Ubigeo, Phone, ContactEmail *string`.
- `model.Profile{FirstName, LastName, DNI, Phone *string}`, incluido en `CreateWorkerInput` y `CreateOwnerInput{Email, Password string; Profile}`;
  `UpdateUserInput{Profile; PointOfSaleID *uuid.UUID}`.
- Produces `ListUsers(ctx, p, orgID, pointID uuid.UUID)`, `GetUser`, `UpdateUser`, `DeactivateUser`, `ReactivateUser`,
  `CreateOwner` y `UpdateOrganization(ctx, p, orgID, in OrganizationProfileInput)`.
- Endpoints bajo `/organizations/{orgID}`: `GET /users?point_of_sale_id=`, `GET|PATCH /users/{userID}`,
  `POST /users/{userID}/deactivate`, `POST /users/{userID}/reactivate`, `POST /owners` (solo admin), `PATCH /` (ficha).
  El propietario actúa solo sobre trabajadores; el admin sobre todos. `PATCH` recibe el perfil completo (nulo borra).
  DNI repetido → 409 `dni_taken`; teléfono `^\+?[0-9]{6,15}$`. En el PATCH de la organización, `legal_name` y `tax_id`
  ausentes conservan su valor.

- [x] **Step 1: Write the failing tests** (y aplicar las filas aprobadas al llegar al frontend)

```go
func TestOwnerEditsAndDeactivatesAWorker(t *testing.T) {
	// PATCH nombres/DNI/teléfono → 200 y GET los devuelve; DNI repetido en la organización → 409; DNI de 7 dígitos → 422
	// deactivate → la sesión abierta de a1 recibe 401 y su inicio de sesión falla como contraseña incorrecta; reactivate → ingresa
	// el propietario sobre otro propietario → 403; b1 (trabajador) sobre usuarios → 403
}
func TestWorkerKeepsItsPointWhileItHasAnOpenRegister(t *testing.T) {
	// a1 con caja abierta: PATCH point_of_sale_id → 409 cash_session_open; GET detalle → has_open_cash_session true; tras el X → 200
}
func TestOnlyTheAdminChangesLegalNameAndTaxID(t *testing.T) {
	// propietario: PATCH con domicilio y teléfono → 200; con legal_name o tax_id distintos → 403; admin → 200; auditoría con antes/después
}
func TestAdminCreatesAnOwner(t *testing.T) { /* POST /owners → 201 rol owner; el propietario → 403 */ }
```

Frontend: `it("sends the worker's profile when creating it")` en una prueba nueva de `WorkersPage`.

- [x] **Step 2: Run them and see them fail** — `go test -tags=integration ./cmd/api -run 'Worker|LegalName|CreatesAnOwner'`
y `pnpm test --run src/features/workers`. Expected: FAIL: los endpoints no existen.

- [x] **Step 3: Implement**

Migración: columnas nuevas (DNI `CHECK (dni ~ '^[0-9]{8}$')` y único parcial por organización; `status` con `CHECK`;
`ubigeo` de 6 dígitos). La baja revoca las sesiones en su transacción; `FindActiveSession` y el inicio de sesión exigen
usuario activo. El formulario de alta de trabajador exige los cuatro datos.

- [x] **Step 4: Verify** — suites de backend y frontend. Quitar temporalmente la revocación de sesiones en la baja debe
hacer fallar `TestOwnerEditsAndDeactivatesAWorker`; restaurarla. Expected: PASS.

- [x] **Step 5: Commit** — `feat: manage user profiles, deactivation and the organization profile` (+ aprobación de las filas)

### Task 5: Conductores

**Files:**
- Create: `backend/migrations/000018_drivers.{up,down}.sql`, `backend/internal/transport/{model,repository,service}/driver.go`,
  `backend/internal/transport/handler/drivers.go`, `backend/internal/transport/handler/drivers_integration_test.go`
- Modify: `backend/internal/transport/handler/handler.go`, `api/openapi/v1.yaml`

**Interfaces:**
- Migración: `drivers` (id, organization_id, first_name, last_name, dni, license_number, license_category, license_expires_on
  `date`, phone, active, `UNIQUE (organization_id, dni)`, `UNIQUE (organization_id, id)`) y `departure_drivers`
  (organization_id, departure_id, driver_id; PK `(departure_id, driver_id)`; FK compuestas a `departures` y `drivers`).
- Produces `model.Driver`, `CreateDriverInput`, `UpdateDriverInput` (incluye `Active`), y `ListDrivers`, `CreateDriver`,
  `UpdateDriver`, `DepartureDrivers(ctx, p, orgID, departureID) ([]model.Driver, error)`, `AssignDriver` y `UnassignDriver`
  `(ctx, p, orgID, departureID, driverID uuid.UUID) error`.
- Endpoints (propietario y admin): `GET|POST /drivers`, `PATCH /drivers/{driverID}`, `GET /departures/{departureID}/drivers`,
  `PUT|DELETE /departures/{departureID}/drivers/{driverID}` (asignar es idempotente).
- Errores: 409 `driver_not_assignable` (inactivo o licencia que vence antes de la fecha de la salida en hora de Perú) y
  409 `departure_not_editable` (no programada o ya partió).

- [x] **Step 1: Write the failing tests**

```go
func TestOwnerRegistersDriversAndAssignsSeveralToADeparture(t *testing.T) { /* dos conductores asignados; GET los devuelve; quitar uno */ }
func TestDriverAssignmentRules(t *testing.T) {
	// inactivo → 409 driver_not_assignable; licencia que vence el día anterior a la salida → 409; el mismo día → 204
	// salida pasada → 409 departure_not_editable; DNI repetido → 409; categoría fuera de la lista → 422
	// trabajador → 403; conductor de otra organización → 404
}
```

- [x] **Step 2–4:** ver fallar (404), implementar y correr las suites. Expected: PASS.

- [x] **Step 5: Commit** — `feat: register drivers and assign them to departures`

### Task 6: Pantallas del trabajador

**Files:**
- Modify: `frontend/src/shared/api/{schemas.ts,client.ts}`, `frontend/src/features/cash/{CashPage.tsx,BusinessDayCard.tsx}`,
  `frontend/src/features/reports/DailyReportPage.tsx`
- Create: `frontend/src/features/reports/MyCashSessionReport.tsx`, `frontend/src/features/cash/ReauthenticatedClose.test.tsx`
- Test changes (aprobación): filas de la tarea 6.

**Interfaces:**
- Consumes tareas 2 y 3. `api.closeCashSession(orgId, sessionId, declaredAmount, password)`,
  `api.closeBusinessDay(orgId, dayId, password)`, `api.myCashSession(orgId)`.
- `errorMessage`: `invalid_password` "La contraseña no es correcta.", `reauthentication_required` "Confirma tu contraseña para continuar."

- [x] **Step 1: Write the failing tests** (y aplicar las filas aprobadas)

```tsx
it("keeps the session and the register open after a wrong password") // X → 403 invalid_password: mensaje, caja abierta, sin volver a /sign-in
it("asks for the password before the Z close") // campo "Contraseña" junto a "Cierre Z"; el cuerpo lleva password
it("shows only the worker's own register") // Reporte diario del trabajador: sin "Día operativo", filas de my-cash-session
```

- [x] **Step 2–4:** ver fallar, implementar (contraseña en el formulario del X y junto al botón del Z; el Reporte diario del
trabajador usa `MyCashSessionReport`, con los filtros de ruta y salida actuales) y correr `pnpm test --run`, `pnpm build` y
el E2E. Expected: PASS.

- [x] **Step 5: Commit** — `feat: confirm worker closes with the password and show only its register` (+ aprobación de las filas)

### Task 7: Pantallas del propietario: personas y organización

**Files:**
- Create: `frontend/src/features/points-of-sale/PointOfSalePage.tsx`, `frontend/src/features/workers/WorkerPage.tsx`, sus pruebas
- Modify: `frontend/src/features/points-of-sale/PointsOfSalePage.tsx` (enlace al detalle), `frontend/src/features/organization/OrganizationPage.tsx`,
  `frontend/src/app/routes.tsx`, `frontend/src/shared/api/{schemas.ts,client.ts}`

**Interfaces:**
- Consumes la tarea 4. Rutas: `/points-of-sale/:posId` (tabla de trabajadores: nombre, DNI, correo, estado) y
  `/workers/:userId` (datos, punto, "Caja abierta: sí/no", editar, dar de baja o reactivar).
- `OrganizationPage` pasa a formulario editable sin razón social ni RUC.

- [x] **Step 1: Write the failing tests**

```tsx
it("lists the workers of a point of sale and opens their detail")
it("edits a worker and deactivates it") // PATCH con el perfil; "Dar de baja" → estado "Inactivo" y botón "Reactivar"
it("explains why a worker with an open register keeps its point") // 409 cash_session_open
it("edits the organization profile without its legal name or RUC")
```

- [x] **Step 2–4:** ver fallar, implementar y correr las suites del frontend. Expected: PASS.

- [x] **Step 5: Commit** — `feat: add owner screens for workers and the organization profile`

### Task 8: Pantallas del propietario: conductores y reportes de días

**Files:**
- Create: `frontend/src/features/drivers/DriversPage.tsx`, `frontend/src/features/departures/DepartureDrivers.tsx`,
  `frontend/src/features/reports/{BusinessDaysPage.tsx,BusinessDayPage.tsx}`, sus pruebas
- Modify: `frontend/src/features/departures/DeparturesPage.tsx` (botón "Conductores" por salida), `frontend/src/app/{routes.tsx,AppLayout.tsx}`,
  `frontend/src/shared/api/{schemas.ts,client.ts}`

**Interfaces:**
- Consumes las tareas 2, 3 y 5. Rutas del propietario: `/drivers`, `/reports/days` (tabla de días: punto, apertura,
  cierre, estado, total) y `/reports/days/:dayId` (cajas con cajero por nombre, estado "En curso"/"Cerrada", montos y
  PDF del X; PDF del Z; enlace al Reporte diario del día; "Cerrar caja" en una caja abierta con efectivo contado y contraseña).
- La pantalla resuelve nombres de cajeros y puntos con `GET /users` y `GET /points-of-sale`.

- [x] **Step 1: Write the failing tests**

```tsx
it("registers a driver and rejects an unknown license category")
it("assigns two drivers to a departure and explains an expired license") // 409 driver_not_assignable
it("lists the days and shows every register of one, open or closed")
it("lets the owner close an open register with the cash count and its password")
```

- [x] **Step 2–4:** ver fallar, implementar y correr las suites del frontend. Expected: PASS.

- [x] **Step 5: Commit** — `feat: add owner screens for drivers and business days`

### Task 9: Panel del admin y cierre de la ola

**Files:**
- Create: `frontend/src/features/admin/{OrganizationAdminPage.tsx,ReauthenticateGate.tsx}`, sus pruebas,
  `frontend/e2e/admin-reports.spec.ts`
- Modify: `frontend/src/features/organization/OrganizationsPage.tsx` (enlace al detalle), `frontend/src/shared/auth/session.ts`,
  `frontend/src/app/routes.tsx`, `CLAUDE.md`

**Interfaces:**
- Consumes las tareas 1, 3, 4 y 7–8. Rutas del admin: `/organizations/:orgId` (ficha editable con razón social y RUC,
  puntos, usuarios, alta de propietario y de trabajador) y `/organizations/:orgId/reports/...` (las pantallas de días,
  detalle y Reporte diario del propietario, solo lectura).
- `useOrganizationId()` usa primero la organización de la ruta (un `OrganizationIdProvider` en las rutas del admin) y si no
  la del principal.
- `ReauthenticateGate` muestra el formulario de contraseña cuando una consulta responde `reauthentication_required`, llama a
  `api.reauthenticate(password)` y reintenta.

- [x] **Step 1: Write the failing tests**

```tsx
it("asks the admin for the password before showing an organization's days, then shows them")
it("lets the admin correct the legal name and create an owner")
```

```ts
test("admin confirms its password to read an organization's business days", async ({ page }) => { /* sin verificación ve el formulario; tras la contraseña, la tabla */ })
```

- [x] **Step 2–4:** ver fallar, implementar, `docker compose --profile development up --build -d`, reiniciar `api worker` y
correr todas las suites, el build y los E2E. Expected: PASS.

- [x] **Step 5: Docs y commit**

`CLAUDE.md`: Ola 1.5 completa, siguiente la Ola 1.6. Anotar aquí lo implementado.

**Implementado (2026-11-24):** tareas 1–9 en commits `37727a1` a `6ae9803` y el de esta tarea. Diferencias con lo planeado:
`cash_close_documents` guarda `closed_by`/`closed_at` para la regla de descarga del trabajador; `BusinessDaySummary`
gana `total_amount`; DNI repetido → 409 `dni_taken`; los conductores de una salida se ven al desplegarla
(`GET /departures/{id}/drivers`), no en la lista de salidas; el admin crea trabajadores en
`/organizations/:orgId/workers` (la misma pantalla del propietario).

```bash
git commit -m "feat: add the admin organization panel with reauthenticated reports"
```
