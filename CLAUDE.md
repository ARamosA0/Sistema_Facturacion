# CLAUDE.md

Plataforma SaaS multiempresa para transporte interprovincial en Perú: venta de cupos, caja y CPE (SUNAT).
Backend Go (monolito modular), frontend React, PostgreSQL; todo en Docker para desarrollo.

## Fuentes de verdad

- Diseño: `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`
- Orden de entrega: `docs/superpowers/plans/2026-11-05-delivery-roadmap.md` (olas 0→3, orden obligatorio)
- Ola 0 completa (`2026-11-05-foundation-local-development-implementation-plan.md`): stack Docker, migraciones +
  auditoría, identidad/sesión/autorización, rol `admin`, UI React por rol, contratos de eventos + outbox.
- Ola 1 completa (`2026-11-05-transport-sales-implementation-plan.md`):
  - Tarea 1 completa: rutas y salidas (`internal/transport`, migración 000004, pantallas Rutas/Salidas del owner).
  - Tarea 2 completa: reserva de cupos (`contracts.CapacityGateway`, migración 000005, prueba concurrente).
  - Tarea 3 completa: caja y venta en efectivo idempotente (`internal/salescash`, migración 000006).
  - Tarea 4 completa: cierre con arqueo (000007), reporte diario como proyección de eventos (`internal/reporting`,
    000008) y PDF de cierre en S3 con enlace firmado (000009).
  - Tarea 5 completa: pantallas del trabajador Caja/Vender/Reporte diario (owner: reporte con filtros),
    `GET /departures/sellable`, E2E `cash-sale-close` (necesita el worker corriendo para el PDF).
  - Tarea 6 completa: día operativo por punto de venta (000011), cierre X por caja y cierre Z del día con su PDF;
    el reporte diario es por día operativo, no por fecha (000012, índice en 000013). Abrir caja exige un día abierto.
  - Pruebas HTTP que cruzan módulos van en `cmd/api/*_integration_test.go` contra `newAPI(pool, store)`.
  - El worker entrega los eventos en proceso a los consumidores (`reporting`); cada consumidor es idempotente
    por `event.ID` (`outbox.FirstDelivery` o efectos que se pueden repetir).
  - Las migraciones del plan (`000002_*`, `000003_*`) ya están ocupadas: usar el siguiente número libre.
- Ola 1.5 completa (`2026-11-24-roles-administration-implementation-plan.md`, migraciones 000014–000018):
  - X y Z piden la contraseña de quien cierra (`contracts.CheckPassword`, que `identity` deja en el contexto);
    el admin confirma la suya (`POST /v1/auth/reauthenticate`, 15 minutos) para leer ventas y cierres.
  - El trabajador solo ve su caja (`/reports/my-cash-session`) y descarga su último X y el Z que hizo.
  - `reporting` proyecta cajas y ventas por caja; el propietario ve días con sus cajas y cierra una abandonada.
  - Usuarios con ficha y baja; `identity` pregunta a `salescash` por cajas abiertas vía `contracts.CashRegisters`
    (se asigna en `newAPI`). Conductores en `transport`. El admin actúa en `/organizations/:orgId/...`
    (`useOrganizationId()` toma primero la organización de la ruta).
- Ola 1.6 completa: rediseño visual «Talonario» con la skill impeccable. `PRODUCT.md` (contexto del producto) y
  `DESIGN.md` (sistema visual, con `.impeccable/design.json`) mandan sobre el aspecto; el contrato de dirección está en
  `.impeccable/surfaces/frontend-src.md`.
- Ola 1.7 completa (`2026-11-24-ux-restructure-plan.md`): reestructuración de la experiencia con los estilos de la 1.6.
  El trabajador vende desde `/sales` y abre ahí el día y la caja; el propietario entra a `/today` (Hoy); el
  propietario y el admin tienen barra lateral; altas y ediciones se abren en un panel junto a su lista.
- Ola 2 en curso — `docs/superpowers/plans/2026-11-05-integrations-fiscal-subscription-implementation-plan.md`:
  - Tarea 1 completa: credenciales cifradas (`platform/secrets`, clave maestra `INTEGRATIONS_KEY`) y los módulos
    `passengerpayments` y `fiscal` (migración 000019). La API aún no registra adaptadores (`newAPI(..., more...)`).
  - Tarea 2 completa: ventas Yape/Plin pendientes 10 min (`ConfirmPaidSale`, vencimiento en el worker), orden de
    pago y aviso firmado del proveedor en `/v1/webhooks/...` fuera de la sesión (`passengerpayments/fake` para
    pruebas) y el total Yape/Plin aparte en el cierre X (migraciones 000020–000022). Una venta digital es de la caja
    pero no es efectivo: el esperado suma solo `cash_movements` y las consultas de ventas filtran `status = 'confirmed'`.
  - Tarea 3 completa: el propietario activa la emisión (organización o punto; `salescash`, migración 000023) y la
    venta lleva una elección boleta (DNI) o factura (RUC y razón social), fija, que viaja en `sale_confirmed`.
  - Tarea 4 completa: `fiscal` crea el comprobante de cada venta con elección (serie por punto y tipo, migración
    000024) y el worker lo emite con respaldo seguro: intento registrado antes de enviar, consulta al emisor que no
    respondió y paso al siguiente solo si se prueba que no lo tiene. Sin adaptadores reales todavía (tarea 5).
  - Tarea 6 completa: 6a hecha, las lecturas que usan las pantallas y
    los simuladores de desarrollo (`INTEGRATIONS_FAKE=true` en `compose.dev.yaml`: `fakepay`, cuyo enlace de pago
    entrega el aviso firmado en `/v1/webhooks/dev/fakepay/pay`, y el emisor `fakesunat`). Nunca en producción.
    6b hecha: pantalla «Integraciones» del propietario (`/integrations`): emisión, emisores y cuentas Yape/Plin; las
    credenciales se escriben como objeto JSON y nunca se leen de vuelta. 6c/6d hechas: Vender ofrece Yape/Plin si el
    punto puede cobrar (enlace de pago, sigue la orden hasta pagada) y el boleto sigue su comprobante; E2E
    `digital-payment-and-cpe` (necesita el stack de desarrollo con los simuladores). Historial del propietario
    «Cobros y comprobantes» (`/history`, por día en Perú; migración 000025). Suscripción (política del usuario en el
    plan; `internal/subscription`, migración 000026): prueba de 14 días (trigger al crear la organización), planes con
    límite de puntos que crea el admin (`/v1/subscription-plans`), mandato del gateway y renovación mensual que cobra
    el worker (7 días de gracia, reintentos días 1, 3 y 5). Suspendida, `identity` responde 402 a toda escritura salvo
    cerrar cajas y días y `/subscription`; el estado se deriva en `model.Access`. Gateway simulado `fakebill`.
    Pantallas: «Planes» del admin (`/plans`), «Suscripción» del propietario (`/subscription`) y su aviso en el layout;
    E2E `subscription` (stack de desarrollo). Tarea 6 completa; de la Ola 2 queda la tarea 5 (proveedores reales).
  - Las migraciones del plan (000004–000007) ya están ocupadas: usar el siguiente número libre.
- Contrato HTTP: `api/openapi/v1.yaml` — actualizarlo junto con cualquier cambio de endpoint.
- Si un cambio altera un requisito, actualizar spec/plan en el mismo commit.

## Política de pruebas (obligatoria) — `docs/testing/test-governance.md`

- TDD: escribir la prueba, verla fallar por la razón esperada, implementar lo mínimo, correr la suite.
- **Nunca** editar, borrar, saltar ni debilitar una prueba existente sin aprobación explícita del usuario.
  Si hace falta, detenerse y preguntar indicando archivo, test, fallo y cambio propuesto. Registrar la
  aprobación en el mensaje de commit.
- No declarar una suite en verde si se omitieron pruebas. Con controles de seguridad, conviene verificar
  que la prueba detecta el fallo (romper temporalmente el control y restaurarlo).

## Comandos

```bash
cp .env.example .env                              # una vez; COMPOSE_FILE une compose.yaml + compose.dev.yaml
docker compose --profile development up --build -d
docker compose restart api worker                 # Go no recarga en caliente; el frontend sí (Vite)
docker compose run --rm migrate go run ./cmd/api -migrate   # aplica migraciones nuevas (restart no las corre)

cd backend && go vet ./... && go test ./...       # unitarias
cd backend && TEST_DATABASE_URL='postgres://facturacion:change-me-local-only@localhost:5432/postgres?sslmode=disable' \
  TEST_S3_ENDPOINT=http://localhost:9000 TEST_S3_ACCESS_KEY=local-access-key TEST_S3_SECRET_KEY=change-me-local-only \
  go test -tags=integration ./...                 # integración: requiere el stack levantado

cd frontend && npx -y pnpm@12.18.0 test --run     # pnpm no está instalado globalmente; usar npx
cd frontend && npx -y pnpm@12.18.0 build
cd frontend && E2E_ADMIN_EMAIL=... E2E_ADMIN_PASSWORD=... PLAYWRIGHT_CHROMIUM_PATH=/usr/bin/chromium \
  npx -y pnpm@12.18.0 e2e                         # Playwright contra el stack de Compose (:5173)
docker compose up --build -V -d web               # tras cambiar dependencias del frontend (-V renueva node_modules)

docker compose run --rm -e ADMIN_EMAIL=... -e ADMIN_PASSWORD=... migrate go run ./cmd/api -create-admin
```

Servicios: `web` :5173 (proxy `/v1` → api), `api` :8080, `db` :5432, `storage` :9000, `migrate` (one-shot), `worker`.
Puertos ligados solo a 127.0.0.1.

## Arquitectura y reglas del backend (`backend/`)

- Módulos en `internal/<dominio>` (`identity`, luego `transport`, `salescash`, …). Un dominio solo importa
  `internal/platform/*` y `internal/contracts`, nunca otro dominio (`internal/boundaries_test.go` lo verifica).
  Detalle en `docs/architecture/module-boundaries.md`; carpetas y archivos en `docs/architecture/backend-structure.md`.
- **Eventos:** `contracts.NewEvent(...)` + `outbox.Enqueue(ctx, tx, e)` dentro de la transacción del cambio;
  el worker publica con `outbox.DispatchPending` (al menos una vez: consumidores idempotentes por `event.ID`).
- **Estructura de un módulo** (ver `internal/identity`), con un archivo por funcionalidad en cada carpeta:
  `model/` (tipos, errores, política de acceso), `repository/` (SQL; solo lo llama `service`),
  `service/` (casos de uso: validación, autorización, auditoría en la transacción) y `handler/` (`handler.go`
  con `Routes(chi.Router)`, un archivo por recurso, `middleware.go`, `request.go`, `response.go`).
  Dependencias: `handler → service → repository → model`. Los planes listan `{model,repository,service,http}.go`:
  usar esta estructura en su lugar. Se monta en `cmd/api/main.go` vía `newRouter(<modulo>handler.New(svc).Routes)`.
- **Tenancy:** la organización y el punto de venta salen del `Principal` de la sesión, jamás del cliente.
  Los cuerpos JSON usan `DisallowUnknownFields` (un `organization_id` en el body → 400).
  Organización ajena → **404** (no revelar existencia); rol sin permiso en la propia organización → **403**.
  Toda query de datos de tenant filtra por `organization_id` además del chequeo de política en el servicio.
  Piezas compartidas (no copiar por módulo): `contracts.Principal` + `AuthorizeOrganization`/`PrincipalFrom`,
  `contracts.Err{NotFound,Forbidden,Conflict}`/`ValidationError`, `platform/httpx`, `audit.RequestMetaFrom`.
- **Roles:** `admin` (plataforma, `organization_id` NULL, accede a todas las organizaciones; toda acción suya
  sobre una organización se audita, incluidas las lecturas), `owner`, `worker` (exactamente un punto de venta).
- **Auditoría:** las acciones sensibles se registran con `audit.NewService(tx).Record(...)` **en la misma
  transacción** que el cambio (`Service.inTx`). Nunca incluir contraseñas, hashes ni credenciales en `Before/After`.
  `audit_events` es append-only por triggers.
- **Credenciales de integración** (cobros, CPE): se guardan con `platform/secrets` en la misma transacción que su
  configuración; ninguna respuesta, log ni evento de auditoría las lleva (solo `credentials_replaced`).
- **Secretos:** valores sensibles de config usan `config.Secret` (redactado en fmt/slog/JSON; `.Reveal()` solo
  donde se necesita). Los errores nombran la variable, nunca su valor. No loguear tokens ni contraseñas.
- **Sesiones:** cookie opaca `sf_session` (HttpOnly, Secure, SameSite=Lax); en BD solo el SHA-256.
  Contraseñas con Argon2id (`internal/identity/service/password.go`).

## Migraciones (`backend/migrations/`)

- golang-migrate, embebidas en el binario (`api -migrate`). Numeración `00000N_nombre.{up,down}.sql`.
- **No modificar migraciones ya committeadas**: crear una nueva. Las `down` son solo para entornos desechables.
- Preferir restricciones en BD (CHECK, FK compuestas `(organization_id, id)`) para invariantes de tenant.
- Las pruebas de integración crean una base desechable por prueba con `dbtest.EmptyDatabase(t)`; nunca
  usar la base de desarrollo. Si falta `TEST_DATABASE_URL` fallan (no se saltan).

## Dependencias e imágenes

- Fijar versiones exactas. Elegir versiones publicadas hace **al menos dos semanas** (cadena de suministro).
- MinIO ya no publica imágenes Docker: el emulador S3 local es **RustFS** (`rustfs/rustfs:1.0.4`).
  Cliente S3: `aws-sdk-go-v2` (`internal/platform/storage`); los enlaces firmados usan `S3_PUBLIC_ENDPOINT`
  (el que alcanza el navegador). PDFs: `internal/platform/pdf` (texto de una página, sin dependencia).
- Imágenes runtime sin root: distroless `static-debian12:nonroot` (api/worker) y `nginx-unprivileged` (web).
  Los targets `dev` corren como uid 1000.

## Frontend (`frontend/`)

React 19 + TypeScript 7 + Vite 8 + React Router 8 + TanStack Query + React Hook Form + Zod 4;
Vitest + Testing Library (jsdom); Playwright para E2E (`e2e/`, excluido de Vitest). Estructura
`src/{app,features,shared}`. La autorización real es la del servidor; los guards de la UI solo orientan.

- Aspecto: `DESIGN.md`. Una tinta azul sobre papel, rojo solo para turnos, faltantes, la letra X/Z y errores; una
  sola familia (Archivo, autoalojada en `src/app/fonts` con su licencia OFL); todo plano y sin modo oscuro. Los
  estilos viven en `src/app/styles.css` (tokens en `:root`); no agregar colores, sombras ni fuentes fuera de él.
- Patrones de página (`DESIGN.md`): encabezado `.page-head` (título, contexto y acción principal); altas y
  ediciones en `shared/ui/Panel.tsx` (se abre con un botón del encabezado, así que una prueba que llena un alta
  lo pulsa antes); tablas de datos con `className="cards"` y `data-label` en cada celda salvo la primera, para
  leerse como fichas en el celular.
- Toda llamada pasa por `shared/api/client.ts` (`api.*`), que valida cada respuesta con los esquemas Zod de
  `shared/api/schemas.ts` (espejo de `api/openapi/v1.yaml`) y lanza `ApiError` / `ContractError`.
- La organización sale de la sesión (`useOrganizationId()`), nunca de un formulario.
- Las rutas protegidas van bajo `RequireRole`, que entrega el principal por `PrincipalContext`; usar
  `usePrincipal()` dentro de ellas. Un 401 en cualquier query/mutación pone la sesión a `null` (`app/queryClient.ts`).
- Pruebas: `renderApp(path)` y `mockApi({...})` de `src/test/`; cada archivo llama `useTestCleanup()`
  (Vitest corre sin globals, así que la limpieza automática de Testing Library no se registra).
- Textos de UI en español; los tests buscan por rol y etiqueta accesible, así que cambiar un texto puede
  romper pruebas existentes (pedir aprobación antes de editarlas).

## Convenciones

- Código, identificadores y mensajes de commit en inglés; documentación y UI en español.
- Commits estilo conventional (`feat:`, `chore:`, `docs:`); no hacer push sin que el usuario lo pida.
- Cambio mínimo que cumpla contrato y prueba (enfoque "Ponytail"), sin omitir validación, autorización,
  idempotencia ni auditoría.
