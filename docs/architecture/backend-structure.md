# Organización del backend

El backend (`backend/`) es un monolito modular en Go: un solo binario dividido en módulos por dominio que no
se importan entre sí. Las reglas de comunicación entre módulos están en [module-boundaries.md](module-boundaries.md);
este documento explica dónde está cada cosa.

## Vista general

```text
backend/
├── cmd/                 programas ejecutables
│   ├── api/             servidor HTTP (y comandos -migrate, -create-admin)
│   └── worker/          entrega de eventos en segundo plano
├── internal/            todo el código de la aplicación
│   ├── contracts/       lo que los módulos comparten: tipos, eventos, interfaces
│   ├── platform/        infraestructura sin reglas de negocio
│   ├── identity/        módulo: usuarios, sesiones, organizaciones, puntos de venta
│   ├── transport/       módulo: rutas, salidas, cupos, conductores
│   ├── salescash/       módulo: día operativo, caja, ventas, cierres X y Z
│   ├── reporting/       módulo: reportes y PDF de cierres
│   ├── passengerpayments/  módulo: cuentas de comercio Yape/Plin (Ola 2)
│   ├── fiscal/          módulo: emisores de CPE y su orden (Ola 2)
│   ├── subscription/    módulo: planes de la plataforma y suscripción de cada organización (Ola 2)
│   └── boundaries_test.go   verifica que ningún módulo importe a otro
├── migrations/          cambios de la base de datos, numerados
├── Dockerfile
└── go.mod, go.sum       dependencias
```

## `cmd/`: los ejecutables

- **`cmd/api/main.go`** arranca el servidor HTTP. Es el único lugar que conoce todos los módulos: los crea y los
  conecta en `newAPI` (por ejemplo, le pasa a `identity` el servicio de `salescash` para preguntar si un
  trabajador tiene caja abierta). Con banderas también aplica migraciones (`-migrate`) o crea un admin
  (`-create-admin`).
- **`cmd/api/*_integration_test.go`** son las pruebas HTTP que recorren varios módulos a la vez (vender, cerrar,
  ver reportes). Usan el mismo `newAPI` que producción.
- **`cmd/worker/main.go`** lee los eventos pendientes de la tabla `outbox_events` y se los entrega a `reporting`
  (proyecciones y PDF). No contiene reglas de venta.

## `internal/contracts/`: lo compartido

Lo que un módulo necesita saber de otro, sin importarlo:

| Archivo | Contiene |
| --- | --- |
| `principal.go` | `Principal` (quién hace la petición) y la regla de acceso a una organización |
| `errors.go` | errores comunes: `ErrNotFound`, `ErrForbidden`, `ErrConflict`, `ValidationError` |
| `events.go` | el formato de un evento (`Event`, `NewEvent`) |
| `sales.go`, `cash.go`, `business_day.go` | los eventos de venta, caja y día operativo, y sus datos |
| `capacity.go`, `registers.go` | interfaces que un módulo implementa y otro usa (cupos, cajas abiertas) |
| `reauthentication.go` | la confirmación de contraseña y la ventana de 15 minutos del admin |

## `internal/platform/`: infraestructura

Piezas técnicas que usan todos los módulos. No saben nada de ventas ni de transporte.

| Carpeta | Para qué sirve |
| --- | --- |
| `audit/` | registrar acciones sensibles en `audit_events` dentro de la misma transacción |
| `config/` | leer la configuración de variables de entorno; los secretos no se imprimen |
| `db/` | conectar a PostgreSQL y aplicar migraciones; `db/dbtest` crea una base desechable por prueba |
| `httpx/` | leer cuerpos JSON y responder errores con el mismo formato en todos los módulos |
| `outbox/` | guardar eventos junto con el cambio y entregarlos después (al menos una vez; `FirstDelivery` evita procesar dos veces el mismo) |
| `pdf/` | generar los PDF de una página de los cierres |
| `secrets/` | guardar credenciales de integración cifradas (una clave por secreto, envuelta por la clave maestra `INTEGRATIONS_KEY`); nunca se imprimen ni se devuelven |
| `storage/` | guardar archivos en S3 y crear enlaces de descarga firmados |

## Un módulo por dentro

Los cuatro módulos (`identity`, `transport`, `salescash`, `reporting`) tienen las mismas cuatro carpetas. Cada
carpeta tiene **un archivo por tema**: el tema "conductores" vive en `model/driver.go`, `repository/driver.go`,
`service/driver.go` y `handler/drivers.go`.

```text
transport/
├── model/        qué son las cosas: tipos (Driver, Departure), sus errores y constantes
├── repository/   cómo se guardan: las consultas SQL
├── service/      qué se puede hacer: validar, autorizar, guardar y auditar (los casos de uso)
└── handler/      cómo se pide por HTTP: rutas, lectura del cuerpo, códigos de respuesta
```

Una petición recorre las capas siempre en el mismo orden:

```text
HTTP → handler → service → repository → base de datos
                   │
                   └→ model (tipos que usan todas las capas)
```

- **`handler/`** no decide nada: lee la petición, llama al servicio y traduce el resultado a HTTP.
  `handler.go` declara las rutas del módulo en `Routes(r chi.Router)`.
- **`service/`** es donde están las reglas. Comprueba quién pide (`Principal`), valida los datos, abre la
  transacción, llama al repositorio, registra la auditoría y publica los eventos.
- **`repository/`** solo tiene SQL. Toda consulta filtra por `organization_id`. Solo la llama el servicio.
- **`model/`** solo tiene tipos; no depende de ninguna otra capa.

Las pruebas viven junto al código: `*_test.go` son pruebas unitarias y `*_integration_test.go` necesitan la
base de datos (se corren con `-tags=integration`).

## Los módulos

| Módulo | Es dueño de | Ejemplos |
| --- | --- | --- |
| `identity` | organizaciones, puntos de venta, usuarios, sesiones | inicio de sesión, alta y baja de trabajadores, ficha de la organización |
| `transport` | rutas, salidas, reservas de cupos, conductores | programar una salida, asignar conductores |
| `salescash` | días operativos, cajas, ventas, movimientos de caja | abrir caja, vender, cierre X, cierre Z |
| `reporting` | proyecciones para reportes y documentos de cierre | reporte diario, cajas del día, PDF de X y Z |
| `passengerpayments` | la cuenta de comercio con que cobra cada punto (la suya o la de la organización), las órdenes de cobro y los avisos de los proveedores | configurar credenciales, crear la orden Yape/Plin de una venta, verificar el aviso (`/v1/webhooks/...`, sin sesión); `fake/` simula un proveedor |
| `fiscal` | los emisores de CPE de la organización y su orden, las series y los comprobantes | configurar emisores; crear el comprobante de una venta (al recibir `sale_confirmed`) y emitirlo con respaldo entre emisores |
| `subscription` | el catálogo de planes, la suscripción de cada organización (prueba, mandato del gateway, periodo pagado) y sus facturas | el admin crea y retira planes; el propietario elige plan y registra su medio de pago; el worker cobra las renovaciones; responde a `identity` si la organización está suspendida y su límite de puntos (`contracts.Subscriptions`); `fake/` simula el gateway |

`identity` también monta las rutas de los demás bajo `/v1/organizations/{orgID}`, después de comprobar la sesión
y el acceso a la organización. `reporting` no lee tablas de otros módulos: arma sus tablas con los eventos que
le entrega el worker.

## `migrations/`

Archivos `00000N_nombre.up.sql` (aplica el cambio) y `.down.sql` (lo deshace, solo para entornos
desechables). Se aplican en orden numérico y van dentro del binario. Una migración ya guardada en git
no se modifica: cada cambio nuevo es un archivo nuevo con el siguiente número.

## Dónde poner algo nuevo

1. **¿A qué dominio pertenece?** Ese es su módulo. Si no encaja en ninguno, probablemente es un módulo nuevo con
   las mismas cuatro carpetas.
2. **Tabla nueva:** una migración en `migrations/` con el siguiente número.
3. **Tipos y errores:** `model/<tema>.go`.
4. **SQL:** `repository/<tema>.go`.
5. **Reglas, permisos y auditoría:** `service/<tema>.go`.
6. **Endpoint:** `handler/<tema>.go`, su ruta en `handler/handler.go` y el contrato en `api/openapi/v1.yaml`.
7. **¿Necesita algo de otro módulo?** Nunca lo importes: usa un evento o una interfaz en `contracts/` que conectas
   en `cmd/api/main.go`.
