# Límites entre módulos

El backend es un monolito modular que en producción se separará en servicios (ver el roadmap).
Para que esa extracción no cambie reglas de negocio, los módulos respetan estos límites.

## Imports permitidos

| Paquete | Puede importar |
| --- | --- |
| `internal/<dominio>` (`identity`, `transport`, `salescash`, …) | su propio dominio, `internal/platform/*`, `internal/contracts` |
| `internal/platform/*` | `internal/platform/*`, `internal/contracts` |
| `internal/contracts` | `internal/platform/*` (hoy, nada interno) |
| `cmd/*` | todo: es la raíz de composición |

Un dominio **nunca** importa a otro dominio (ni su repositorio, ni su servicio). Lo verifica
`backend/internal/boundaries_test.go` en `go test ./...`.

## Cómo se comunican los dominios

- **Asíncrono:** eventos de `contracts.Event` creados con `contracts.NewEvent` y escritos con
  `outbox.Enqueue(ctx, tx, evento)` **dentro de la transacción del cambio de dominio**. Si la transacción
  se revierte, el evento no existe. El worker los publica con `outbox.DispatchPending` (al menos una vez:
  los consumidores deben ser idempotentes por `event.ID`).
- **Síncrono** (cuando ventas necesite una respuesta inmediata de transporte o pagos): una interfaz
  declarada en `internal/contracts`, implementada por el dominio dueño y conectada en `cmd/api`.
  En producción esa interfaz pasa a ser una API HTTP interna con clave de idempotencia.
  Primer caso: `contracts.CapacityGateway` (reserva de cupos), implementada por `transport/service`.
- **Sesión y política de acceso:** `identity` autentica y deja un `contracts.Principal` en el contexto;
  los demás dominios lo leen con `contracts.PrincipalFrom` y autorizan con `Principal.AuthorizeOrganization`
  (organización ajena → `contracts.ErrNotFound`, rol sin permiso → `contracts.ErrForbidden`).
- **HTTP compartido:** `platform/httpx` (`DecodeJSON`, `Respond`, `Fail`, `WriteJSON`, `WriteError`) da a
  todos los módulos el mismo formato de errores; `audit.RequestMetaFrom` da el request ID y el origen para auditar.

## Datos

Cada dominio es dueño de sus tablas y nadie más las escribe. Las tablas de un dominio no tienen
claves foráneas hacia tablas de otro (por ejemplo, `outbox_events` no referencia `organizations`),
porque en producción vivirán en esquemas o bases separadas.

## Eventos

- `payload` es un objeto JSON generado desde un struct tipado; los IDs van como UUID, nunca como texto libre.
- Solo se publican eventos que un dominio emite de verdad; el dispatcher no inventa eventos.
- Los logs del worker registran id, nombre y organización del evento, nunca el payload (puede contener datos personales).
