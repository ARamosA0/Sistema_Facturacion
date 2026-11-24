# Diseño: Ola 1.5 — cambios por rol (trabajador, propietario, admin)

**Estado:** aprobado el 2026-11-24; plan en `docs/superpowers/plans/2026-11-24-roles-administration-implementation-plan.md`
**Fecha:** 2026-11-24
**Ámbito:** nueva Ola 1.5, entre la Ola 1 (operación, completa) y la Ola 2 (cobros, CPE y suscripciones). La Ola 1.6
será la mejora visual de las interfaces; aquí las pantallas mantienen el estilo sencillo actual.

## 1. Intención

La Ola 1 dejó la operación de agencia funcionando. La Ola 1.5 ajusta qué ve y qué puede hacer cada rol:

- el **trabajador** solo accede a lo suyo y a lo último, y confirma con su contraseña los cierres;
- el **propietario** administra a sus trabajadores y conductores, completa la ficha de su organización y ve los
  días con todas sus cajas;
- el **admin**, dueño de la plataforma y ajeno a las organizaciones, las administra y consulta sus ventas después de
  volver a identificarse.

## 2. Decisiones del propietario del producto

**Trabajador**
- En el Reporte diario ve **solo las ventas de su propia caja**: no ve otras cajas ni días anteriores.
- Descarga **solo el PDF del X de la caja que él cerró** y **solo el PDF del Z que él cerró**, el último. No accede a
  cierres anteriores.
- Cualquier trabajador del punto abre el día y cualquiera puede hacer el Z; solo quien hizo el Z descarga ese reporte.
- Para hacer un **cierre X o Z debe volver a autenticarse** (su contraseña).

**Propietario**
- Lista de puntos de venta; el detalle de un punto muestra la tabla de sus trabajadores; cada trabajador tiene un
  detalle con sus datos.
- **Edita** los datos de sus trabajadores y los **da de baja**.
- Si una caja quedó abierta (el trabajador se fue o fue dado de baja), **el propietario puede cerrarla**.
- Tabla de **días** (reportes del día); el detalle de cada día muestra **todas sus cajas**, en curso o cerradas.
- **Ficha de la organización ampliada.** La razón social y el RUC **solo los corrige el admin**.
- **Conductores:** se registran sus datos, no usan la aplicación y **una salida puede tener varios conductores**.

**Admin**
- Es el dueño de la plataforma; **no es miembro** de ninguna organización.
- Lista de organizaciones; crea usuarios para ellas.
- Ve los reportes de ventas del día y el detalle de cierres de **todas** las organizaciones, pero **debe volver a
  identificarse** para entrar a esos detalles.

**Enfoques elegidos** (ver §6): contraseña dentro de la acción para los cierres y verificación temporal de la sesión
para el admin; las cajas del día las arma el módulo de reportes a partir de eventos.

## 3. Objetivos

- Reautenticación: cierres X, Z y cierre de caja por el propietario solo con contraseña correcta; el admin confirma
  su contraseña antes de ver ventas y cierres de una organización.
- Alcance del trabajador limitado a su caja y a sus últimos cierres, aplicado en el servidor.
- Trabajadores con ficha (nombres, apellidos, DNI, teléfono, fecha de alta), editables y con baja reversible.
- Cierre de una caja abierta por el propietario.
- Días con sus cajas (en curso o cerradas) para el propietario y el admin.
- Ficha de la organización con los datos del emisor que pedirá la Ola 2.
- Registro de conductores y su asignación a salidas.
- Panel del admin: organizaciones, su ficha, sus usuarios, alta de propietarios y trabajadores, y sus ventas y
  cierres.

## 4. No objetivos

- Rediseño visual (Ola 1.6).
- Conductores como usuarios de la aplicación.
- Control de choques de horario entre salidas de un mismo conductor (las salidas no tienen hora de llegada).
- Cambiar el correo o la contraseña de un usuario existente.
- Nombres en los PDF de cierre: siguen mostrando identificadores (los nombres llegan con la mejora de documentos).
- Que el propietario o el admin abran días, abran cajas, vendan o hagan el Z.
- Límite de intentos en el inicio de sesión (hoy no existe; esta ola solo limita la reautenticación).

## 5. Anti-objetivos (sería un fracaso aunque funcione)

- Un trabajador que, llamando a la API, obtiene una caja, un día o un PDF que la pantalla no le ofrece.
- Una contraseña incorrecta que saca al usuario de la aplicación (pierde el trabajo en curso).
- Un trabajador dado de baja que sigue operando con una sesión abierta.
- Un punto de venta bloqueado para siempre por una caja que nadie puede cerrar.
- El admin viendo ventas de una organización sin haberse identificado en los últimos 15 minutos.

## 6. Enfoques considerados

**Reautenticación**
- **A (elegido).** Para los cierres (X, Z, cierre por el propietario) la contraseña viaja en la misma petición: o se
  cierra con contraseña correcta, o no. Para el admin, una verificación que marca su sesión como confirmada por
  15 minutos. Ambas comparten la verificación de contraseña y el límite de intentos.
- **B.** Una sola verificación temporal para todo. Descartado: deja un lapso en el que cualquiera frente al equipo
  cierra sin contraseña.
- **C.** Códigos de un solo uso. Descartado: más piezas sin ventaja en una aplicación web.

**Cajas del día para el propietario**
- **A (elegido).** El módulo de reportes las proyecta desde eventos (nuevo `cash_session_opened` más
  `cash_session_closed`). Sigue la regla "los reportes consumen proyecciones" y da también las ventas por caja del
  trabajador. Una caja recién abierta aparece en segundos.
- **B.** Ventas y caja expone sus cajas directamente. Descartado: parte la lógica de reportes en dos módulos y el
  reporte por caja del trabajador seguiría necesitando A.

## 7. Cómo funciona

### 7.1 Reautenticación (`identity`, compartida)

- **En la acción:** `POST …/cash-sessions/{id}/close` y `POST …/business-days/{id}/close` reciben `password` además de
  lo actual. El servicio verifica la contraseña del usuario de la sesión con la misma función que el inicio de sesión.
  Esa verificación la expone `identity` a los otros módulos mediante una interfaz en `contracts` (como
  `CapacityGateway`), conectada en `cmd/api`.
- **Admin:** `POST /v1/auth/reauthenticate` con `{password}` marca la sesión (`sessions.reauthenticated_at`). El
  `Principal` lleva ese instante. Las lecturas de reportes y cierres (reporte por día, lista de días, detalle de día y
  cajas, estado y descarga de PDF de X y Z) exigen, para el admin, una marca de hace menos de **15 minutos**.
- **Errores:** contraseña incorrecta → 403 `invalid_password`; admin sin verificación vigente → 403
  `reauthentication_required`. Nunca 401 `unauthenticated`, que hoy cierra la sesión en el frontend.
- **Límite (propuesta):** 5 intentos fallidos de reautenticación en una misma sesión la revocan (hay que volver a
  ingresar). Cada intento, correcto o no, se audita (`session.reauthenticated`, `session.reauthentication_failed`).

### 7.2 Alcance del trabajador (`reporting`, `salescash`)

- **Ventas de su caja:** el Reporte diario del trabajador muestra su caja abierta o, si no tiene, la última que abrió y
  ya cerró, por ruta, salida y medio de pago. La proyección de ventas agrega la caja (`cash_session_id`, ya presente en
  `sale_confirmed`) para poder sumar por caja además de por día.
- **Lo que pierde:** la lista de días, el reporte de cualquier día y el estado o la descarga de otros cierres. El
  servidor responde 403 aunque la pantalla no lo ofrezca.
- **PDF del X:** solo si él cerró esa caja y es la última caja que cerró. Para saber quién cerró, `cash_sessions` guarda
  `closed_by` y `cash_session_closed` lo publica (el propietario también puede cerrar, §7.4).
- **PDF del Z:** solo si él hizo ese Z (`closed_by` del día) y es el último día cerrado de su punto.
- **Caja:** el formulario del X y el botón del Z piden la contraseña.

### 7.3 Trabajadores y propietarios con ficha (`identity`)

- `users` agrega nombres, apellidos, DNI (8 dígitos, único por organización), teléfono, estado (`active`/`inactive`) y
  fecha de baja; la fecha de alta es `created_at`. Aplica a trabajadores y propietarios. Los existentes quedan con esos
  datos vacíos hasta que se completen. **Propuesta:** la API los acepta opcionales y valida su formato cuando vienen;
  los formularios de alta y edición los exigen. Así los usuarios ya creados siguen siendo válidos.
- **Endpoints** (propietario y admin): lista de trabajadores de un punto, detalle de un trabajador, edición (nombres,
  apellidos, DNI, teléfono, punto de venta), baja y reactivación.
- **Baja:** revoca sus sesiones en la misma transacción; el inicio de sesión rechaza usuarios inactivos con el mismo
  error que una contraseña incorrecta; queda auditada. La reactivación también.
- **Cambio de punto:** se rechaza (409 `cash_session_open`) si el trabajador tiene una caja abierta. `identity` lo
  pregunta a `salescash` por una interfaz en `contracts` (no lee sus tablas). El detalle del trabajador muestra también
  si tiene caja abierta, con la misma interfaz.

### 7.4 Cierre de caja por el propietario (`salescash`)

- El propietario cierra cualquier caja abierta de su organización con el efectivo contado y su contraseña, por el
  mismo endpoint del X. Reglas, arqueo, evento y PDF son los del X; `closed_by` es el propietario, la auditoría lo
  registra y el PDF dice "Cerrada por el propietario".
- El Z lo sigue haciendo un trabajador del punto.

### 7.5 Días y cajas para propietario y admin (`reporting`)

- `salescash` publica `cash_session_opened` (caja, día, punto, cajero, apertura, monto inicial). `reporting` mantiene
  una proyección de cajas (estado `open`/`closed`, montos al cierre, quién cerró) alimentada por ese evento y por
  `cash_session_closed`.
- **Tabla de días:** punto, apertura, cierre, estado y total vendido (suma de la proyección de ventas del día);
  filtro por punto.
- **Detalle de un día:** sus cajas con cajero, apertura, cierre, estado ("En curso" o "Cerrada"), ventas, esperado,
  declarado, diferencia y enlace al PDF del X; el PDF del Z si el día cerró; y las ventas por ruta y salida (el
  reporte actual).
- Los nombres de cajeros y puntos los resuelve la pantalla con la lista de usuarios y puntos (`reporting` solo guarda
  identificadores).

### 7.6 Ficha de la organización (`identity`)

- `organizations` agrega nombre comercial, domicilio fiscal, departamento, provincia, distrito, ubigeo (6 dígitos,
  opcional), teléfono y correo de contacto.
- `PATCH /organizations/{orgID}`: el propietario edita todo salvo razón social y RUC; el admin edita todo. Los
  cambios se auditan con el valor anterior y el nuevo.

### 7.7 Conductores (`transport`)

- Tabla de conductores de la organización: nombres, apellidos, DNI (único por organización), número de licencia,
  categoría (clase A: A-I, A-IIa, A-IIb, A-IIIa, A-IIIb, A-IIIc), vencimiento de la licencia, teléfono y estado.
- Asignación a salidas (varios conductores por salida, uno a la vez por petición): solo en salidas programadas que no
  partieron; se rechaza un conductor inactivo o cuya licencia vence antes de la fecha de la salida. Se pueden quitar
  con las mismas condiciones.
- Endpoints para el propietario (lista, alta, edición, activar/desactivar, asignar y quitar). La lista de salidas
  incluye sus conductores asignados y desde ella se asignan y quitan.

### 7.8 Panel del admin (`identity` y frontend)

- Lista de organizaciones (existe) → detalle de una organización: ficha (editable, incluida razón social y RUC),
  puntos de venta, usuarios, alta de propietario (`POST /organizations/{orgID}/owners`, nuevo) y de trabajador (ya
  existe en la API).
- Sección "Ventas y cierres" de la organización: pide la contraseña si la verificación venció y reutiliza las
  pantallas del propietario (días, detalle de día, reporte) con la organización elegida.
- El admin no tiene organización en su sesión: las pantallas que reutiliza toman la organización de la ruta.

### 7.9 Pantallas

- **Trabajador:** Caja (contraseña en el X y en el Z; el resto igual) y Reporte diario (solo su caja, sin selector).
- **Propietario:** Puntos de venta → detalle con trabajadores → detalle del trabajador (editar, dar de baja o
  reactivar); Organización (editable); Conductores; Salidas (asignar conductores); Reportes (tabla de días → detalle
  con cajas, cierre de una caja abierta con contraseña).
- **Admin:** Organizaciones → detalle (ficha, puntos, usuarios, alta de usuarios) → Ventas y cierres (verificación).

## 8. Restricciones

- Límites de módulo: identidad, ventas y caja, transporte y reportes no leen tablas ajenas; las consultas entre
  módulos van por interfaces de `contracts` conectadas en `cmd/api`.
- Migraciones nuevas desde `000014`; no se modifican las existentes.
- La API v1 cambia de forma incompatible: los cierres X y Z exigen `password`, y el trabajador pierde lecturas que hoy
  tiene. No hay clientes externos todavía.
- **Pruebas existentes afectadas** (se pedirá aprobación por fila en el plan antes de editarlas): los helpers y casos
  de `backend/cmd/api/*_integration_test.go` que cierran cajas o días (sin contraseña) o en los que un trabajador lee
  días, reportes o cierres que ya no le corresponden; las pruebas de identidad sobre lecturas del admin;
  `CashPage.test.tsx`, `BusinessDay.test.tsx`, `DailyReportPage.test.tsx`, `DailyReportDays.test.tsx` y los E2E.

## 9. Decisiones dejadas a quien construye (marcadas como propuesta)

- Límite de 5 intentos de reautenticación por sesión, que la revocan.
- Ventana de 15 minutos para la verificación del admin.
- Códigos de error `invalid_password` y `reauthentication_required` (403).
- Datos personales opcionales en la API y obligatorios en los formularios (§7.3).
- El admin puede dar de alta propietarios además de trabajadores (§7.8).
- DNI único por organización, tanto en usuarios como en conductores.
- Lista de categorías de licencia (clase A).
- Nombres exactos de endpoints, tablas y columnas, siguiendo las convenciones existentes.
