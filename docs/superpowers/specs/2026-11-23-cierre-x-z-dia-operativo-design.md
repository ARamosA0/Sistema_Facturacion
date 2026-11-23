# Diseño: día operativo, cierre X y cierre Z

**Estado:** aprobado el 2026-11-23; plan en `docs/superpowers/plans/2026-11-05-transport-sales-implementation-plan.md` (Tarea 6)
**Fecha:** 2026-11-23
**Ámbito:** Ola 1, nueva Tarea 6 (antes de pasar a la Ola 2). Extiende la caja y el cierre de las tareas 3–5.

## 1. Intención

Las agencias trabajan por turnos y cuadran dos veces: cada turno cuadra su caja (**cierre X**) y, al final de
la jornada, la agencia cierra el **día operativo** completo (**cierre Z**). La jornada no coincide con la fecha
de calendario: puede haber turnos después de medianoche que pertenecen al mismo día mientras no se haga el Z.

Flujo típico de un punto de venta:

1. El primer turno abre el día y abre su caja.
2. Al terminar, cierra su caja con un cierre X y obtiene el reporte de su turno.
3. El segundo turno abre una nueva caja dentro del mismo día.
4. Al terminar, hace su cierre X y luego el cierre Z del día. El Z genera el reporte de todo el día.

## 2. Decisiones del propietario del producto

- El día operativo es **por punto de venta**: cada agencia abre y cierra su propio día, sin afectar a las demás.
- El día **se abre y se cierra manualmente** ("Abrir día" y "Cierre Z"). No se abre solo con la primera caja y
  no existe una hora de corte.
- Mientras el día no tenga Z, **toda caja que se abra pertenece a ese día**, aunque se abra después de medianoche.
- **No se puede abrir un día nuevo** mientras el anterior del mismo punto siga sin Z: alguien debe hacer ese Z primero.
- **Los trabajadores** del punto de venta abren el día, hacen sus cierres X y el cierre Z. Cualquier trabajador
  del punto puede abrir o cerrar el día. El propietario y el admin no operan días ni cajas.
- El **cierre X** es el cierre de caja actual: lo hace el trabajador que abrió esa caja.
- El **Reporte diario** muestra el **día operativo** (de la apertura al Z), no la fecha de calendario.
- El reporte Z lo arma el módulo de reportes (opción A, ver §6).

## 3. Objetivos

- Día operativo con estado `open` / `closed` por punto de venta, con quién y cuándo lo abrió y lo cerró.
- Abrir caja exige un día abierto en el punto de venta; cada caja queda ligada a su día.
- Cierre Z: exige que no haya ninguna caja abierta en el día; cierra el día y genera el reporte Z (PDF).
- Reporte X por turno: el PDF de cierre existente, ahora indicando a qué día pertenece.
- Reporte diario por día operativo, con los mismos números que el PDF del Z.

## 4. No objetivos

- Hora de corte o cierre Z automático.
- Cierre Z hecho por el propietario o el admin.
- Varias cajas simultáneas por punto de venta (sigue siendo una caja lógica por punto).
- Numeración correlativa fiscal de X/Z (los comprobantes llegan en la Ola 2; los X/Z son reportes operativos).
- Reabrir un día ya cerrado.

## 5. Anti-objetivos (sería un fracaso aunque funcione)

- Una venta que cuente en dos días o en ninguno.
- Un Z hecho con una caja todavía abierta, o una venta que entre en un día ya cerrado.
- Que la pantalla "Reporte diario" y el PDF del Z muestren cifras distintas para el mismo día.
- Que un trabajador opere el día de otro punto de venta.

## 6. Enfoques considerados

- **A. El reporte Z lo arma reportes (elegido).** Ventas y caja guarda el día operativo y, al hacer el Z, publica
  un resumen con los X del día. Cada venta lleva el id de su día, así que la proyección de reportes suma por día
  operativo. El worker genera el PDF del Z combinando el resumen con las ventas por ruta y salida de la proyección.
  Respeta la regla del diseño ("los reportes consumen proyecciones") y garantiza que pantalla y PDF coincidan.
- **B. El reporte Z lo arma ventas y caja.** Calcularía todo con sus tablas y lo publicaría completo. Duplica la
  lógica del reporte diario y obliga a guardar nombres de ruta en las ventas. Descartado.
- **Día calculado solo en reportes (sin entidad).** No permite la apertura manual ni el bloqueo. Descartado.

## 7. Cómo funciona

### 7.1 Datos (módulo `salescash`)

- Nueva tabla `business_days`: `id`, `organization_id`, `point_of_sale_id`, `status` (`open`/`closed`),
  `opened_at`, `opened_by`, `closed_at`, `closed_by`. Índice único parcial: **un día abierto por punto de venta**.
- `cash_sessions.business_day_id` referencia el día (FK compuesta con `organization_id`). Las sesiones anteriores
  a la migración quedan sin día (solo existen en desarrollo) y no aparecen en reportes por día.
- La venta pertenece al día **de su caja** (no a la hora en que ocurrió).

### 7.2 Reglas y concurrencia

- **Abrir día:** trabajador del punto; falla con 409 `business_day_open` si el punto ya tiene un día abierto.
- **Abrir caja:** exige día abierto en el punto (409 `business_day_not_open`). Toma un bloqueo compartido sobre la
  fila del día, igual que la venta lo hace sobre la caja.
- **Cierre X:** sin cambios de regla (solo quien abrió la caja); el evento y el PDF indican el día.
- **Cierre Z:** trabajador del punto. Toma un bloqueo exclusivo sobre el día (espera a una apertura de caja en
  curso), verifica que no haya cajas abiertas (409 `cash_session_open`) y que el día siga abierto
  (409 `business_day_closed`), lo cierra y publica el evento en la misma transacción.
- Todo cambio de día se audita (`business_day.opened`, `business_day.closed`) con actor y origen.

### 7.3 Eventos (`contracts`)

- `business_day_opened`: día, punto de venta, quién y cuándo.
- `business_day_closed`: resumen inmutable del Z: día, punto, apertura y cierre (quién/cuándo), y por cada cierre
  X del día: caja, cajero, apertura/cierre, monto inicial, ventas en efectivo, esperado, declarado y diferencia;
  más los totales del día.
- `sale_confirmed` y `cash_session_closed` agregan `business_day_id`.
- El worker entrega los eventos en orden; las ventas de un día ocurren antes de su Z, así que la proyección ya
  las incluye cuando se genera el PDF del Z.

### 7.4 Reportes (módulo `reporting`)

- La proyección de ventas pasa a agruparse por **día operativo** (en lugar de fecha de calendario), por punto,
  ruta, salida y medio de pago. Una proyección de días (abiertos/cerrados) permite elegir el día en pantalla.
- `GET .../reports/daily-sales?business_day_id=` reemplaza el filtro por `date`. Sin parámetro: el día más reciente
  del punto (el abierto, si lo hay); el propietario sin punto recibe el más reciente de la organización. El trabajador solo ve días de su punto; el propietario ve los
  de todas sus agencias y filtra por punto de venta.
- Al consumir `business_day_closed`, el worker genera el PDF del Z en
  `organizations/<org>/z-closes/<día>.pdf` y lo registra como documento; el estado y la descarga usan el mismo
  mecanismo de enlace firmado del cierre X.
- El PDF del Z muestra: punto de venta, apertura y cierre del día (quién/cuándo), cada turno (X) con sus montos,
  totales del día (esperado, declarado, diferencia) y ventas por ruta y salida.

### 7.5 Endpoints (bajo `/v1/organizations/{orgID}`, propuesta)

| Método y ruta | Quién | Qué hace |
| --- | --- | --- |
| `POST /business-days` | trabajador | Abre el día de su punto de venta |
| `GET /business-days/current` | trabajador | Día abierto de su punto (404 si no hay) |
| `POST /business-days/{id}/close` | trabajador del punto | Cierre Z |
| `GET /reports/business-days?point_of_sale_id=` | trabajador (su punto), propietario/admin | Días operativos, del más reciente al más antiguo |
| `GET /reports/daily-sales?business_day_id=` | ídem | Ventas del día operativo; sin parámetro, el día más reciente del punto |
| `GET /business-days/{id}/report` | ídem | Estado del PDF del Z (`pending`/`ready`) |
| `GET /documents/{id}/download` | ídem | Enlace firmado (ya existe; ahora también para el Z) |

El PDF del Z lo ven los trabajadores de ese punto de venta y el propietario (y el admin, auditado), igual que el X.

### 7.6 Pantallas

- **Caja:** un bloque "Día operativo" sobre la caja: si no hay día abierto, botón "Abrir día"; con día abierto,
  la caja funciona como hoy y aparece "Cierre Z" (deshabilitado mientras haya una caja abierta). Tras el Z se
  muestran los totales del día y el enlace al PDF del Z cuando esté listo. El botón de la caja se rotula como
  cierre X.
- **Reporte diario:** se elige un día operativo (lista de días del punto, o de todas las agencias para el
  propietario) en lugar de una fecha; por defecto, el más reciente. Cada día muestra si está abierto o cerrado.

## 8. Restricciones

- Límites de módulo: el día pertenece a `salescash`; `reporting` solo lee eventos (sin tablas ajenas).
- Migraciones nuevas; no se modifican las existentes (`000011` en adelante).
- **Pruebas existentes afectadas** (por la política de pruebas, cada cambio se pedirá con aprobación explícita antes
  de editarlas): abrir caja ahora requiere un día abierto y el reporte deja de filtrar por fecha, así que deberán
  ajustarse los helpers y casos de `backend/cmd/api/*_integration_test.go` que abren cajas o consultan el reporte
  por fecha, `backend/internal/reporting/service/daily_sales_test.go`, `frontend/src/features/cash/CashPage.test.tsx`,
  `frontend/src/features/reports/DailyReportPage.test.tsx` y `frontend/e2e/cash-sale-close.spec.ts`.
- La API v1 cambia (`date` → `business_day_id` en el reporte; abrir caja puede responder 409
  `business_day_not_open`). No hay clientes externos todavía.

## 9. Decisiones dejadas a quien construye (marcadas como propuesta)

- Un día abierto y cerrado sin ningún turno es válido; su Z sale en cero.
- En el reporte Z los turnos se numeran por orden de apertura ("Turno 1", "Turno 2").
- Los días y reportes previos a la migración (solo desarrollo) no se migran.
- Nombres exactos de endpoints, tablas y códigos de error, siguiendo las convenciones existentes.
