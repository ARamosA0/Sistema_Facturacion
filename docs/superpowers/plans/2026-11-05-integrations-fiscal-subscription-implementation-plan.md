# Cobros, comprobantes SUNAT y suscripciones Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Repositorio objetivo:** `https://github.com/ARamosA0/Sistema_Facturacion.git`

**Goal:** Integrar cobros digitales de pasajes, comprobantes electrónicos con conmutación segura de proveedor y suscripciones recurrentes, sin que las credenciales ni fondos de una empresa transiten por la plataforma.

**Architecture:** Los módulos `passengerpayments`, `fiscal` y `subscription` exponen puertos de proveedor; los adaptadores se registran en fábricas, se configuran por organización y se prueban contra simuladores de contrato. Eventos del outbox disparan trabajo asíncrono: una venta confirmada crea/actualiza su CPE, y un webhook autenticado confirma una orden de pago. La emisión CPE conserva serie, número e idempotencia antes de intentar un canal y consulta el estado del proveedor antes de conmutar.

**Tech Stack:** Go 1.26, PostgreSQL 18, `pgx`, MinIO/S3-compatible storage, cola SQS-compatible local, React 19/TypeScript, Webhook HMAC/RSA verification supplied by provider, XMLDSig/XAdES library selected by the certified issuer.

**Spec:** `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`

## Global Constraints

- Requiere las olas de fundación y de ventas/caja.
- Pasajes: solo efectivo manual o Yape/Plin confirmado automáticamente; efectivo ya está cubierto por la ola de ventas.
- Cada organización registra sus propias credenciales de cobro; la plataforma no custodia fondos de pasajes.
- El propietario configura si corresponde emitir CPE y el trabajador elige boleta o factura en una venta configurada para emitir.
- Un CPE se considera válido únicamente tras aceptación aplicable; XML, CDR, PDF y respuestas se conservan en S3 y no se sobrescriben.
- Si falla un proveedor, se consulta primero su estado; se reutiliza la misma identidad/numeración/idempotencia y recién entonces se intenta el siguiente proveedor habilitado.
- Si todos fallan, la venta permanece confirmada y el CPE queda `pending_issue` para reintento asíncrono; jamás se presenta como válido.
- Tarjetas se tokenizan con el proveedor de suscripciones; no se guardan números completos, CVV ni datos equivalentes.

## Review Focus

- Webhook falso, repetido o con importe/moneda distintos: no confirma una venta; se prueba en la tarea 2.
- Dos proveedores fiscales responden tras una desconexión: la consulta previa/idempotencia debe evitar dos CPE; se prueba en la tarea 4.
- Todos los emisores caídos: la venta/caja sigue confirmada pero el comprobante queda pendiente y reintentable; se prueba en la tarea 4.
- Factura sin datos tributarios requeridos: el trabajador no puede confirmar esa opción; se prueba en la tarea 3.
- Suscripción vencida o webhook de renovación duplicado: se aplica una sola transición y se restringe el acceso conforme a la política aprobada; se prueba en la tarea 6.

---

## Puertas comerciales antes de activar producción

1. Seleccionar proveedor(es) de pago Yape/Plin que ofrezcan QR/enlace, consulta y webhook por comercio; obtener sandbox, secreto de firma y certificación.
2. Seleccionar canal SUNAT directo y/o PSE/OSE, al menos un primario y uno de respaldo si el contrato lo permite; obtener ambiente de homologación, certificado digital y reglas de serie/numeración.
3. Seleccionar proveedores que soporten cobro recurrente por PayPal, tarjeta y el método Yape/Plin disponible; validar tokenización, renovaciones, webhooks y reintentos.
4. Aprobar por escrito la política de anulación/devolución y nota de crédito (cupo, caja y CPE) antes de exponer esa operación.

Estas puertas no impiden implementar fábricas, simuladores y pruebas. Sí impiden conectar credenciales reales o declarar una integración como productiva.

## Estructura que quedará creada

| Ruta | Responsabilidad |
| --- | --- |
| `backend/internal/platform/secrets/` | referencias a secretos y cifrado envelope, nunca valores de UI/log |
| `backend/internal/passengerpayments/` | orden de pago, fábrica, webhook, conciliación y adaptadores de prueba |
| `backend/internal/fiscal/` | configuración CPE, numeración, documento, fábrica de emisores, failover y nota de crédito |
| `backend/internal/subscription/` | planes, suscripciones, cobro recurrente y restricciones de acceso |
| `backend/internal/jobs/` | handlers reintentables de pago, CPE, PDF y suscripción |
| `backend/migrations/000004_integrations*.sql` | estado auditable de pagos, CPE y suscripciones |
| `frontend/src/features/{payments,fiscal,subscription}/` | pantallas exclusivas del propietario y elección de CPE en venta |
| `docs/adr/` | elección certificada de proveedores y política de anulación aprobada |

### Task 1: Secretos por organización y registro de adaptadores

**Files:**
- Create: `backend/internal/platform/secrets/{store.go,envelope.go,fake_store.go}`
- Create: `backend/internal/passengerpayments/registry.go`, `backend/internal/fiscal/registry.go`, `backend/internal/subscription/registry.go`
- Test: `backend/internal/platform/secrets/envelope_test.go`, `backend/internal/{passengerpayments,fiscal,subscription}/registry_test.go`

**Interfaces:**
- Produces `secrets.Store.Put(ctx context.Context, reference secrets.Reference, plaintext []byte) error` and `Get(ctx context.Context, reference secrets.Reference) ([]byte, error)`.
- Produces `payment.ProviderFactory.For(organizationID, pointOfSaleID uuid.UUID) (payment.Provider, error)`.
- Produces `fiscal.IssuerFactory.OrderedFor(organizationID uuid.UUID) ([]fiscal.Issuer, error)`.
- Produces `subscription.GatewayFactory.For(method subscription.PaymentMethod) (subscription.Gateway, error)`.
- Produces owner-only endpoints `PUT /v1/passenger-payment-providers/{provider}` and `PUT /v1/fiscal-issuers/{provider}` that write credential payloads into `secrets.Store` and return only provider status/reference metadata.

> **Hecho (2026-11-25), adaptado al código actual:**
> - `internal/platform/secrets` (`envelope.go`, `store.go`): AES-256-GCM con una clave de datos por secreto, envuelta
>   por la clave maestra `INTEGRATIONS_KEY` (32 bytes en base64; solo la lee la API, aparte de `config.Load`). La
>   referencia (organización + nombre) va atada al cifrado. El almacén escribe en la misma transacción que la
>   configuración que lo nombra.
> - Módulos `passengerpayments` y `fiscal` con la estructura `model/repository/service/handler`; migración
>   `000019_integration_credentials` (las del plan ya estaban ocupadas).
> - Endpoints bajo `/v1/organizations/{orgID}`: `PUT .../passenger-payment-providers/{provider}` (cuenta de la
>   organización o de un punto; el punto usa la suya habilitada o la de la organización, como pide la spec) y
>   `PUT .../fiscal-issuers/{provider}` (habilitado y prioridad). Solo el propietario; auditados sin credenciales.
>   Sin `credentials` se conservan las guardadas, para reordenar o deshabilitar.
> - `ProviderFor(org, punto)` e `IssuersFor(org)` (las fábricas del plan) rechazan un adaptador no registrado en
>   vez de saltarlo.
> - No hecho: el registro de pasarelas de suscripción pasa a la tarea 6, donde existe la primera; `fake_store.go`
>   no hizo falta (las pruebas usan PostgreSQL). La API no registra adaptadores todavía: configurar uno responde
>   422 en `provider` hasta que llegue el primero (tarea 2 y tarea 4).

- [x] **Step 1: Write failing tests for encryption, secret redaction and provider registration**

```go
func TestSecretStoreRoundTripsWithoutLoggingPlaintext(t *testing.T) { /* log lacks secret */ }
func TestIssuerFactoryReturnsOnlyEnabledProvidersInConfiguredOrder(t *testing.T) { /* deterministic order */ }
```

- [x] **Step 2: Run platform and registry tests**

Run: `cd backend && go test ./internal/platform/secrets ./internal/passengerpayments ./internal/fiscal ./internal/subscription`  
Expected: FAIL because the store and factories do not exist.

- [x] **Step 3: Implement secret references and adapter registries**

Persist encrypted payloads locally with a development key only; store a reference in domain tables. Production wiring will resolve the same references from Secrets Manager using task IAM roles. Registries accept named adapters and reject unknown/disabled names without falling back silently. The owner credential endpoints record an audit event and accept secrets only over authenticated TLS; the frontend receives only provider label/status, never a credential.

- [x] **Step 4: Verify no credential is rendered or logged**

Run: `cd backend && go test ./internal/platform/secrets ./internal/passengerpayments ./internal/fiscal ./internal/subscription && rg -n '(secret|token|password)' .env.example frontend/src`  
Expected: tests PASS; search returns names/placeholders only.

- [x] **Step 5: Commit**

```bash
git add backend/internal/platform/secrets backend/internal/passengerpayments backend/internal/fiscal backend/internal/subscription
git commit -m "feat: add encrypted integration credentials and provider registries"
```

### Task 2: Orden Yape/Plin y confirmación verificable por webhook

**Files:**
- Create: `backend/migrations/000004_passenger_payments.up.sql`, `backend/migrations/000004_passenger_payments.down.sql`
- Create: `backend/internal/passengerpayments/{model.go,provider.go,service.go,repository.go,http.go,fake_provider.go}`
- Modify: `backend/internal/salescash/{model.go,service.go,http.go}`, `api/openapi/v1.yaml`
- Test: `backend/internal/passengerpayments/{service_test.go,webhook_test.go,repository_integration_test.go}`

**Interfaces:**
- Produces `payment.Provider.CreateOrder(ctx context.Context, input CreateOrderInput) (Checkout, error)`, `VerifyWebhook(ctx context.Context, headers http.Header, body []byte) (ProviderEvent, error)` and `GetStatus(ctx context.Context, providerReference string) (PaymentStatus, error)`.
- Produces `payment.Service.StartSalePayment(ctx context.Context, principal identity.Principal, saleID uuid.UUID) (Checkout, error)` and `HandleWebhook(ctx context.Context, providerName string, headers http.Header, body []byte) error`.
- Produces `POST /v1/sales/{id}/payment-order` and `POST /v1/webhooks/passenger-payments/{provider}`.

> **Decisiones del usuario (2026-11-25):** una venta Yape/Plin reserva sus cupos **10 minutos** mientras espera el
> pago; cuenta en la caja del trabajador pero **aparte**: sale como «Yape/Plin» en el reporte y en el cierre X y no
> suma al efectivo esperado.
>
> **Avance — 2a (venta digital pendiente), hecho:** `POST .../sales` con `payment_method: yape_plin` crea la venta
> `pending_payment` con sus cupos reservados hasta `payment_expires_at`, sin movimiento de caja ni `sale_confirmed`
> (migración 000020). `salescash.ConfirmPaidSale` la confirma una sola vez (importe y moneda exactos; fuera de plazo
> es `contracts.ErrPaymentWindowClosed`, aunque el vencimiento aún no haya corrido) y publica `sale_confirmed` con su
> medio de pago. El worker corre `ExpirePendingSales` cada 30 s: vence las impagas y libera sus cupos. Una caja con
> un cobro en curso no cierra (409 `payments_pending`). Los reportes y el frontend aceptan `yape_plin`.
>
> **Avance — 2b (orden y aviso del proveedor), hecho:** `POST .../sales/{saleID}/payment-order` crea la orden con la
> cuenta del punto (una por venta; repetir devuelve la misma) y `POST /v1/webhooks/passenger-payments/{provider}/{orderID}`
> recibe el aviso sin sesión (migración 000021). El aviso se verifica con las credenciales de la cuenta que creó la
> orden: uno falso responde 401 y no se guarda; cada evento verificado se guarda una vez como evidencia; solo un pago
> con la referencia, el importe y la moneda de la orden confirma la venta (vía `contracts.SalePayments`, que implementa
> `salescash`), una sola vez. Un pago fuera de plazo deja la orden `paid_after_expiry`, auditada, para devolver el
> dinero. El adaptador simulado `passengerpayments/fake` firma con HMAC-SHA256; la API todavía no registra ninguno.
> No hecho: `GetStatus` (conciliación de estados dudosos), que llega con el primer proveedor real.
>
> **Avance — 2c (cierre X), hecho:** el cierre guarda y publica el total Yape/Plin de la caja
> (`digital_sales_amount`, migración 000022); el talón X y su PDF lo muestran aparte («no es efectivo») y el efectivo
> esperado no cambia. Se corrigió que los turnos del Z contaran ventas digitales vencidas.
> No hecho: el total Yape/Plin del día en el PDF del Z (sus filas por salida ya lo incluyen en el total); las
> pantallas de cobro del trabajador (QR, pendiente/pagado) son de la tarea 6.

- [x] **Step 1: Write failing tests for valid, duplicate, forged and amount-mismatched webhooks**

```go
func TestValidWebhookConfirmsExactlyOnePendingDigitalSale(t *testing.T) { /* sale/payment confirmed */ }
func TestForgedOrMismatchedWebhookDoesNotConfirmSale(t *testing.T) { /* state stays pending */ }
func TestDuplicateWebhookIsIdempotent(t *testing.T) { /* one movement/event */ }
```

- [x] **Step 2: Run payment tests**

Run: `cd backend && go test -tags=integration ./internal/passengerpayments -run 'Test(Valid|Forged|Duplicate)'`  
Expected: FAIL because orders/webhook processing do not exist.

- [x] **Step 3: Implement pending digital sales and verified confirmation**

Create a pending sale and capacity reservation only while its provider order is live; use expiry/job release on abandonment. Verify the exact signature, event ID, organization credentials, amount and currency before confirmation. Persist raw protected webhook evidence, provider reference and processed event ID before producing `payment_confirmed`/`sale_confirmed`. The fake adapter signs deterministic test payloads; a real adapter is introduced only after its selected provider contract is documented in `docs/adr`.

- [x] **Step 4: Verify webhook and reconciliation behavior**

Run: `cd backend && go test -tags=integration ./internal/passengerpayments/... && go test ./...`  
Expected: PASS; replays and invalid callbacks do not alter cash, capacity or CPE state.

- [x] **Step 5: Commit**

```bash
git add backend/internal/passengerpayments backend/internal/salescash backend/migrations api/openapi/v1.yaml
git commit -m "feat: add verified digital passenger payment orders"
```

### Task 3: Configuración de emisión CPE y datos de cliente

**Files:**
- Create: `backend/migrations/000005_fiscal_config.up.sql`, `backend/migrations/000005_fiscal_config.down.sql`
- Create: `backend/internal/fiscal/{model.go,config_service.go,customer_validation.go,http.go}`
- Modify: `backend/internal/salescash/{model.go,service.go}`, `frontend/src/features/sales/SaleForm.tsx`
- Test: `backend/internal/fiscal/customer_validation_test.go`, `backend/internal/salescash/fiscal_choice_test.go`, `frontend/src/features/sales/SaleForm.test.tsx`

**Interfaces:**
- Produces `fiscal.DocumentKind` values `boleta` and `factura`, and `fiscal.IssueChoice{Enabled bool, Kind *DocumentKind, Customer fiscal.Customer}`.
- Produces owner endpoint `PUT /v1/fiscal-settings` and sale field `fiscal_issue_choice`.
- Produces `fiscal.ValidateCustomer(kind DocumentKind, customer Customer) error`.

> **Hecho (2026-11-25), con una decisión del usuario y un cambio de dueño:**
> - Decisión del usuario: la boleta pide **siempre** el DNI del pasajero (8 dígitos); la factura, RUC (11 dígitos) y
>   razón social. Las reglas exactas de SUNAT llegan con la especificación del emisor elegido.
> - La configuración «emitir» vive en `salescash` (tabla `fiscal_settings`, migración 000023), no en `fiscal`: es
>   quien valida la venta y así no consulta a otro módulo al vender. `fiscal` recibirá la elección en el evento
>   `sale_confirmed` (`fiscal_issue_choice`) para crear el comprobante (tarea 4).
> - `PUT .../fiscal-settings` (solo owner, auditado; la organización o un punto, que prevalece) y
>   `GET .../fiscal-settings/effective`. Con la emisión activa la venta exige `fiscal_issue_choice`; sin ella la
>   rechaza. La elección queda fija en la venta (un trigger impide cambiarla).
> - Vender muestra Boleta/Factura y sus campos solo si el punto emite.

- [x] **Step 1: Write failing tests for disabled issuance, boleta, invoice data and worker authorization**

```go
func TestInvoiceRequiresTaxIDAndLegalName(t *testing.T) { /* validation error */ }
func TestWorkerMayChooseKindOnlyWhenOwnerEnabledIssuance(t *testing.T) { /* policy error */ }
```

- [x] **Step 2: Run fiscal-choice tests**

Run: `cd backend && go test ./internal/fiscal ./internal/salescash -run 'Test(Invoice|Worker)'`  
Expected: FAIL because fiscal settings and choice are missing.

- [x] **Step 3: Implement organization/point settings and immutable sale snapshot**

Owners set `issue_enabled` at organization level and optional point override. The worker sees a boleta/factura selector only when enabled; the backend validates customer fields and copies the selected fiscal/customer data into an immutable sale snapshot. Exact SUNAT catalog rules are implemented after the authorized tax/PSE/OSE integration supplies its versioned specification, not guessed from frontend validation.

- [x] **Step 4: Verify UI and server validation agree**

Run: `cd backend && go test -tags=integration ./internal/fiscal ./internal/salescash && cd ../frontend && pnpm test --run src/features/sales/SaleForm.test.tsx`  
Expected: PASS; a forged browser request cannot bypass invoice data requirements.

- [x] **Step 5: Commit**

```bash
git add backend/internal/fiscal backend/internal/salescash backend/migrations frontend/src/features/sales
git commit -m "feat: add configurable fiscal choice for ticket sales"
```

### Task 4: Fábrica SUNAT/PSE/OSE, numeración y failover seguro

**Files:**
- Create: `backend/migrations/000006_fiscal_documents.up.sql`, `backend/migrations/000006_fiscal_documents.down.sql`
- Create: `backend/internal/fiscal/{issuer.go,factory.go,orchestrator.go,numbering.go,repository.go,fake_issuer.go}`
- Create: `backend/internal/jobs/issue_fiscal_document.go`
- Modify: `backend/cmd/worker/main.go`, `backend/internal/salescash/service.go`
- Test: `backend/internal/fiscal/{orchestrator_test.go,numbering_integration_test.go,failover_integration_test.go}`

**Interfaces:**
- Produces `fiscal.Issuer.Submit(ctx context.Context, doc fiscal.Submission) (fiscal.SubmissionResult, error)` and `FindByIdempotencyKey(ctx context.Context, key string) (fiscal.ProviderStatus, error)`.
- Produces `fiscal.Orchestrator.Issue(ctx context.Context, documentID uuid.UUID) error`.
- Produces `fiscal.Document{ID, Series, Number, IdempotencyKey, Status, ProviderTrail}` statuses `pending_issue`, `submitting`, `accepted`, `rejected`, `retry_scheduled`.

> **Hecho (2026-11-25):**
> - Decisión del usuario: **una serie por punto de venta y tipo** (B001/F001 el primer punto que emite, B002/F002 el
>   siguiente), con números consecutivos (migración 000024).
> - `fiscal.Consume` crea el documento al recibir `sale_confirmed` con elección fiscal: serie, número y clave de
>   idempotencia en una transacción (`outbox.FirstDelivery` evita duplicados), `pending_issue`.
> - El worker corre `IssueDue` cada 30 s. Por documento, con un candado propio: el intento se registra como enviado
>   **antes** de salir; si un emisor no responde, se le consulta por la clave; solo si se prueba que no lo tiene se
>   prueba el siguiente con la misma serie, número y clave; si no se puede saber, se reintenta después sin tocar
>   otro emisor. Todos caídos: `retry_scheduled` con espera de 1, 2, 4… minutos (máximo una hora); la venta no cambia.
>   Un comprobante aceptado guarda XML, CDR y PDF una sola vez.
> - No hecho: adaptadores reales y sus pruebas de conformidad (tarea 5); los datos del emisor (RUC y razón social de
>   la organización) en el envío, que define el adaptador certificado; consulta y descarga de comprobantes (tarea 6).

- [x] **Step 1: Write failing tests for number reservation, accepted provider, timeout failover and all-provider outage**

```go
func TestTimeoutChecksFirstIssuerBeforeTryingSecond(t *testing.T) { /* no duplicate Submit */ }
func TestAllIssuerFailuresLeaveConfirmedSaleWithPendingDocument(t *testing.T) { /* sale unchanged; retry job */ }
func TestConcurrentIssueUsesOneSeriesNumber(t *testing.T) { /* unique pair */ }
```

- [x] **Step 2: Run fiscal orchestrator tests**

Run: `cd backend && go test -tags=integration ./internal/fiscal -run 'Test(Timeout|AllIssuer|Concurrent)'`  
Expected: FAIL because documents, issuers and worker handler do not exist.

- [x] **Step 3: Implement immutable CPE document lifecycle and ordered failover**

Upon confirmed sale with fiscal choice, reserve series/number and common idempotency key in one transaction, create `pending_issue`, and enqueue the job. For each enabled issuer in order: submit; on indeterminate error call `FindByIdempotencyKey`; only continue when it proves no acceptance. Store request/result hashes and provider trail; accepted result triggers XML/CDR/PDF persistence under versioned S3 keys. A retryable all-provider outage schedules a bounded backoff without touching the sale/cash state. `FakeSUNATIssuer` and `FakePSEIssuer` certify the factory behavior; replace/add adapters only with the selected provider's conformance tests and homologation evidence.

- [x] **Step 4: Verify failure recovery and files**

Run: `cd backend && go test -tags=integration ./internal/fiscal/... ./internal/jobs/... && go test ./...`  
Expected: PASS; test storage contains XML, CDR and PDF only for accepted simulated CPE.

- [x] **Step 5: Commit**

```bash
git add backend/internal/fiscal backend/internal/jobs backend/migrations backend/cmd/worker
git commit -m "feat: add fiscal issuer factory and safe CPE failover"
```

### Task 5: Nota de crédito y certificación de adaptadores reales

**Files:**
- Create: `docs/adr/0001-fiscal-providers.md`, `docs/adr/0002-ticket-cancellation-policy.md`
- Create: `backend/internal/fiscal/credit_note.go`, `backend/internal/fiscal/*_contract_test.go`
- Test: `backend/internal/fiscal/credit_note_test.go`, provider sandbox contract suites

**Interfaces:**
- Consumes a signed cancellation policy and provider selection ADRs.
- Produces `fiscal.Service.RequestCreditNote(ctx context.Context, principal identity.Principal, input CreditNoteInput) (fiscal.Document, error)` only after the policy is approved.

- [ ] **Step 1: Write failing contract tests from the chosen provider sandbox and policy tests for cancellation**

```go
func TestCreditNoteReferencesAcceptedDocumentAndApprovedReason(t *testing.T) { /* valid relation */ }
```

- [ ] **Step 2: Run provider contract suite in its sandbox**

Run: `cd backend && go test -tags=provider_contract ./internal/fiscal/...`  
Expected: FAIL until the selected adapter, credentials and approved policy are supplied.

- [ ] **Step 3: Record the irreversible decisions and implement only the approved path**

The ADR names primary/secondary issuers, their API version, signature method, configured order, test evidence, rotation owner and incident contact. The cancellation ADR fixes whether it releases capacity, adjusts cash and creates a note of credit. Implement the real adapter and credit-note flow exactly to those records; retain fake adapters as regression tests.

- [ ] **Step 4: Execute homologation and regression suite**

Run: `cd backend && go test -tags=provider_contract ./internal/fiscal/... && go test ./...`  
Expected: PASS in provider sandbox; attached evidence identifies accepted test CPE without recording secret data.

- [ ] **Step 5: Commit**

```bash
git add docs/adr backend/internal/fiscal
git commit -m "feat: certify fiscal providers and credit notes"
```

### Task 6: Suscripción de plataforma y pantallas de integración

**Files:**
- Create: `backend/migrations/000007_subscriptions.up.sql`, `backend/migrations/000007_subscriptions.down.sql`
- Create: `backend/internal/subscription/{model.go,gateway.go,service.go,repository.go,http.go,fake_gateway.go}`
- Create: `backend/internal/jobs/renew_subscription.go`
- Create: `frontend/src/features/{payments,fiscal,subscription}/**/*`
- Test: `backend/internal/subscription/{service_test.go,webhook_test.go}`, `frontend/src/features/subscription/**/*.test.tsx`, `frontend/e2e/digital-payment-and-cpe.spec.ts`

**Interfaces:**
- Produces `subscription.Gateway.CreateMandate(ctx context.Context, input CreateMandateInput) (Checkout, error)`, `VerifyWebhook(...)` and `CancelMandate(...)`.
- Produces `subscription.Service.StartCheckout(ctx context.Context, owner identity.Principal, planID uuid.UUID, method PaymentMethod) (Checkout, error)`.
- Produces `subscription.Service.ApplyProviderEvent(ctx context.Context, event ProviderEvent) error` and organization access status `active`, `grace`, `past_due`, `suspended`.
- Produces owner endpoints under `/v1/subscription/*`; no worker route can read or mutate them.

> **Avance (2026-11-25): pantallas hechas; la suscripción espera su política.** El usuario eligió hacer primero lo que
> no depende de terceros:
> - Lecturas para las pantallas y simuladores de desarrollo (`INTEGRATIONS_FAKE=true`): `fakepay`, cuyo enlace de
>   pago entrega el aviso «pagado» ya firmado, y el emisor `fakesunat`.
> - «Integraciones» del propietario (`/integrations`): emisión, emisores de CPE y cuentas Yape/Plin.
> - Vender: Efectivo o Yape/Plin cuando el punto puede cobrar; enlace de pago (el QR como imagen espera al proveedor
>   real), seguimiento de la orden hasta pagada y del comprobante en el boleto.
> - E2E `frontend/e2e/digital-payment-and-cpe.spec.ts` contra el stack de desarrollo.
> - «Cobros y comprobantes» del propietario (`/history`): los comprobantes y los cobros Yape/Plin de un día en Perú
>   (`GET .../fiscal-documents?date=` y `GET .../passenger-payment-orders?date=`, solo owner; índices en 000025), con
>   el rechazo y su motivo, el pago fuera de plazo a devolver y la orden vencida sin pago.
> - **Suscripción hecha (2026-11-26)** con la política de abajo: `internal/subscription` (migración 000026), planes
>   del admin (`/plans`), «Suscripción» del propietario (`/subscription`: estado, plan, medio de pago vía el checkout del
>   gateway, facturas) y su aviso en todas sus páginas en gracia o suspendida; el worker cobra las renovaciones; E2E
>   `frontend/e2e/subscription.spec.ts`. Sin gateway real: `fakebill` solo en desarrollo.

> **Política aprobada por el usuario (2026-11-26)** — manda sobre los pasos de abajo:
> - **Planes con límite de puntos de venta**: el admin define cada plan (nombre, precio mensual, máximo de puntos o sin
>   límite) y puede retirarlo; un plan no se edita: otro precio es otro plan.
> - **Sin plan**: toda organización empieza con **14 días de prueba** completa (las existentes, desde la migración).
>   Si la prueba termina sin plan y sin medio de pago, queda suspendida sin gracia.
> - **Renovación**: se cobra el medio de pago guardado (mandato del gateway) al vencer el periodo pagado. Si se rechaza,
>   **7 días de gracia** con todo funcionando y aviso al propietario; **reintentos los días 1, 3 y 5**.
> - **Suspendida («solo leer y pagar»)**: ninguna escritura salvo cerrar cajas y días abiertos y lo de la suscripción
>   (elegir plan, registrar medio de pago). Al cobrar, reactiva al instante con un mes desde el pago; si se paga en la
>   gracia, el mes cuenta desde el fin del periodo anterior. El admin no queda restringido.
> - **Cambio de plan**: su precio rige desde la próxima renovación, sin prorrateo; su límite de puntos rige al instante
>   y no se puede elegir un plan con menos puntos de los que ya tiene la organización.
> - Estados: `trial`, `active`, `grace`, `suspended` (se deja `past_due`: la política no tiene un tramo restringido
>   antes de suspender). Se derivan en una función pura de hechos guardados (fin del periodo pagado, prueba o no,
>   mandato), no de transiciones guardadas.
> - Sin gateway real todavía (como la tarea 5): el simulado `fakebill` solo con `INTEGRATIONS_FAKE=true`. **Puerta de
>   salida a producción**: sin gateway real, toda organización quedaría suspendida al terminar su prueba.

- [x] **Step 1: Write failing tests for owner-only checkout, duplicate renewal and past-due restriction**

```go
func TestDuplicateRenewalWebhookIsAppliedOnce(t *testing.T) { /* one invoice/event */ }
func TestWorkerCannotManageOrganizationSubscription(t *testing.T) { /* want 403 */ }
```

- [x] **Step 2: Run subscription and frontend tests**

Run: `cd backend && go test ./internal/subscription && cd ../frontend && pnpm test --run src/features/subscription`  
Expected: FAIL because plans, gateway and pages do not exist.

- [x] **Step 3: Implement plan catalog, tokenized mandate and access policy**

Platform operators manage plans; owners choose only the methods available from selected recurring-capable gateways. Store provider customer/mandate references, renewal evidence and invoices—not card data. Implement the approved grace/retry/suspension policy in one pure transition function and test every state. Build owner pages for merchant credential status, payment history, CPE provider order/document history and subscription invoices; build worker sale checkout showing QR/link, payment pending/confirmed and CPE status.

- [x] **Step 4: Verify end-to-end simulated integrations**

Run: `cd backend && go test -tags=integration ./internal/subscription/... ./internal/passengerpayments/... ./internal/fiscal/... && cd ../frontend && pnpm test --run && pnpm exec playwright test e2e/digital-payment-and-cpe.spec.ts`  
Expected: PASS; worker cannot see subscription screens, and a payment/CPE retry is idempotent.

- [x] **Step 5: Commit**

```bash
git add backend/internal/subscription backend/internal/jobs backend/migrations frontend/src/features frontend/e2e
git commit -m "feat: add platform subscriptions and fiscal payment UI"
```
