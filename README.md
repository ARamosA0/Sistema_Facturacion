# Sistema de Facturación — transporte interprovincial

Plataforma multiempresa para venta de pasajes, caja y comprobantes electrónicos.
Diseño y planes: [`docs/superpowers/`](docs/superpowers/). Política de pruebas: [`docs/testing/test-governance.md`](docs/testing/test-governance.md).

## Desarrollo local

Requisitos: Docker con Compose v2.

```bash
cp .env.example .env
docker compose --profile development up --build
```

| Servicio | URL (solo localhost) | Descripción |
| --- | --- | --- |
| `web` | http://localhost:5173 | React + Vite; `/v1` se reenvía a la API |
| `api` | http://localhost:8080 | Monolito Go modular (`/healthz`, `/v1`) |
| `migrate` | — | Aplica migraciones pendientes y termina; `api` y `worker` esperan a que acabe |
| `worker` | — | Entrega los eventos del outbox en proceso: reporte diario por día operativo y PDF de los cierres X y Z (en S3) |
| `db` | localhost:5432 | PostgreSQL 18 (volumen `postgres_data`) |
| `storage` | http://localhost:9000 | Emulador S3 (RustFS) |

`.env` selecciona `compose.yaml` + `compose.dev.yaml` mediante `COMPOSE_FILE`: el código se monta en
los contenedores; el frontend recarga en caliente y la API/worker se reinician con
`docker compose restart api worker`. Los valores de `.env.example` son marcadores para un entorno
local desechable; nunca versiones `.env` ni credenciales reales.

## Primer acceso

El rol `admin` (operador de plataforma) no pertenece a ninguna organización y solo se crea por
línea de comandos. Con el stack levantado:

```bash
docker compose run --rm -e ADMIN_EMAIL=admin@local.test -e ADMIN_PASSWORD='una-clave-de-12+' \
  migrate go run ./cmd/api -create-admin
```

El admin da de alta cada organización junto con su propietario (`POST /v1/organizations`), corrige su
razón social y RUC, agrega propietarios y, tras confirmar su contraseña, lee sus ventas y cierres. El
propietario crea puntos de venta, trabajadores y conductores, edita la ficha de la organización y revisa los
días con sus cajas. El trabajador opera su caja (X y Z con contraseña) y solo ve su caja.
Contrato HTTP: [`api/openapi/v1.yaml`](api/openapi/v1.yaml).

## Pruebas

```bash
cd backend && go test ./...
cd frontend && pnpm install && pnpm test --run
```

Las pruebas de integración (`-tags=integration`) crean y eliminan una base desechable por prueba
en el servidor indicado por `TEST_DATABASE_URL`, y un bucket desechable en el S3 local indicado por
`TEST_S3_*` (ver `backend/.env.example`), con el stack levantado:

```bash
cd backend && TEST_DATABASE_URL='postgres://facturacion:change-me-local-only@localhost:5432/postgres?sslmode=disable' \
  TEST_S3_ENDPOINT=http://localhost:9000 TEST_S3_ACCESS_KEY=local-access-key TEST_S3_SECRET_KEY=change-me-local-only \
  go test -tags=integration ./...
```

Las pruebas E2E (Playwright) corren contra el stack levantado (incluido el `worker`, que genera el PDF
de cierre) y necesitan un admin existente. Recorren el alta admin → propietario → trabajador y la operación
de agencia: abrir el día y la caja, vender, cerrar con arqueo (X), cerrar el día (Z), descargar ambos PDF y ver
el reporte diario; y la confirmación de contraseña del admin antes de ver los días de una organización.

```bash
cd frontend && E2E_ADMIN_EMAIL=admin@local.test E2E_ADMIN_PASSWORD='...' \
  PLAYWRIGHT_CHROMIUM_PATH=/usr/bin/chromium pnpm e2e   # o `pnpm exec playwright install chromium`
```

Tras cambiar dependencias del frontend, recrear el contenedor con `docker compose up --build -V -d web`.

Las migraciones viven en `backend/migrations/` y se embeben en el binario (`api -migrate`).
Las migraciones `down` borran datos: úsalas solo en entornos desechables.
