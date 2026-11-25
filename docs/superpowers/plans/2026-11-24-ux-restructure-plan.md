# Ola 1.7 — Reestructuración de la experiencia (UX)

Plan hecho con la skill `web-design-engineer`. El dueño del producto aprobó los estilos de la Ola 1.6
(«Talonario»: tinta azul sobre papel, Archivo, plano). En cambio, calificó la UI/UX de «desastrosa». Por eso
este plan cambia **la estructura**: navegación, flujos, jerarquía y disposición de cada pantalla. Los tokens de
`DESIGN.md` no cambian.

> **Checkpoint 1 (skill):** este documento declara el sistema y las decisiones. No se escribe código hasta que el
> usuario lo confirme. Después viene un v0 en la app real (Fase 1) y se vuelve a parar.

## 1. Diagnóstico

Se revisó el código de las 19 pantallas y se capturaron a 1440 px y 390 px con datos del entorno de desarrollo.

### Puntaje (crítica de 5 dimensiones)

| Dimensión | Nota | Por qué |
|---|---|---|
| Alineación con la dirección | 7 | Los tokens son coherentes, pero el «talonario» solo aparece en los cierres X/Z. |
| Jerarquía visual | 4 | Todas las páginas son iguales: título, tabla y formulario de alta abierto debajo. La acción principal no se distingue. |
| Calidad de ejecución | 6 | Hay espaciado y tipografía consistentes. Pero media pantalla de escritorio queda vacía, los `select` llevan cadenas largas y las tablas se recortan en el celular. |
| Funcionalidad | 3 | El flujo del trabajador está partido en cuatro pestañas. El propietario no tiene una vista del día, no tiene lista de trabajadores y aterriza en el formulario de la ficha. |
| Originalidad | 5 | Es correcto, pero genérico. |
| **Global** | **4.8** | |

### Problemas, de mayor a menor gravedad

**Críticos**

1. **El trabajador salta entre cuatro pestañas para hacer su trabajo.**
   - La portada «Ventas» solo tiene dos frases y dos enlaces.
   - Para vender hay que ir a Caja, abrir el día, abrir la caja y volver a Vender.
   - Sin caja abierta, Vender muestra el formulario deshabilitado y un aviso rojo. Esto contradice el principio
     de PRODUCT.md: «la interfaz no sugiere acciones que el servidor rechazará».
2. **Elegir la salida es un `<select>` con una cadena larga.** Por ejemplo:
   `Lima → Ica · 15 jun. 2027, 10:00 a. m. · S/ 45.00 · 0 disponibles`.
   - Es el paso que más se repite en el mostrador, y a veces con cola.
   - Hacen falta dos clics, y no se pueden comparar horas, precios ni cupos de un vistazo.
3. **El propietario aterriza en «Organización».** Es un formulario de ficha, lo que menos usa. No hay ninguna vista
   que responda «qué está pasando hoy en cada punto».
4. **«Trabajadores» no lista a los trabajadores.** Solo tiene el alta. Para encontrar a uno hay que ir a Puntos de
   venta → punto → trabajador.

**Altos**

5. **La navegación es una barra plana.**
   - El propietario tiene ocho enlaces planos. En el celular se desplazan de lado y la mitad no se ve.
   - «Cerrar sesión» es el botón más visible de la barra.
6. **El formulario de alta domina cada pantalla.** Siempre está abierto bajo la tabla y ocupa más que los datos
   (Salidas, Trabajadores). La mitad derecha del escritorio queda vacía.
7. **Editar y asignar quedan lejos de la fila.** Editar un conductor reusa el formulario del pie de página, lejos de
   la fila elegida. Asignar conductores se despliega dentro de la tabla.
8. **En el celular las tablas muestran 2 o 3 columnas** y el resto queda oculto a la derecha. Los montos no se ven
   (Salidas, Cajas del día).
9. **No se ve quién está conectado** ni en qué organización o punto de venta. El trabajador no ve el estado de su
   caja fuera de la pestaña Caja.

**Medios**

10. Los estados vacíos no ofrecen la acción («Aún no hay rutas.»). El éxito aparece al pie del formulario y lo
    creado no se resalta.
11. En Días operativos cada fila repite la fecha completa y el estado es texto plano.
12. «Dar de baja» (cierra las sesiones del trabajador) y «Desactivar» conductor actúan sin confirmar.
13. Reporte diario tiene cuatro `select` en dos filas, y los totales están al pie de la tabla, no arriba.
14. El panel del admin es una sola columna larga que mezcla la ficha, las tablas y el alta de propietario.

**Se conserva:** los tokens Talonario, la letra Archivo, las tablas regladas en tinta, los talones X/Z con su
perforación, los textos, las etiquetas accesibles y las rutas que usan las pruebas.

## 2. Clasificación y lectura de diseño

- **Modo de rediseño:** *Overhaul de estructura, con el lenguaje visual conservado* (*Preserve* para los tokens).
  - **Cambian:** la arquitectura de información, los flujos, la disposición, los patrones de lista y alta, y las
    variantes para celular.
  - **No cambian:** los colores, la letra, el radio, las sombras (no hay), la API, las reglas del servidor ni los
    textos que buscan las pruebas.

```yaml
Design Read:
  artifact: UI de producto (Operate) — mostrador de venta y administración
  audience: trabajador de agencia (mostrador, con cola) y propietario; admin secundario
  visual-language: «Talonario» — talonario de boletos, tinta azul sobre papel, plano (DESIGN.md)
  mode: overhaul de estructura, preserve de tokens
  visual-variance: 2        # mismo patrón en todas las pantallas; la marca vive en el detalle
  motion-intensity: 2       # el «desgarro» del talón y la entrada del panel (150 ms); nada con reduced-motion
  information-density: 4 en el mostrador, 6 en las tablas del propietario
  asset-dependence: 1       # sin logo ni imágenes (PRODUCT.md)
  brand-fidelity: 9         # los estilos están aprobados: no se tocan
```

### Cuatro preguntas por superficie

| Superficie | Papel | Distancia | Temperatura | Capacidad |
|---|---|---|---|---|
| **Vender** (trabajador) | La tarea: la venta es el protagonista | PC a 60 cm, tablet en el mostrador, celular en mano | Silenciosa, rápida, segura | 5 a 20 salidas al día, cantidad, total y un botón. Debe caber sin desplazarse a 1366×768. |
| **Caja** (trabajador) | Inicio y fin de turno | Igual | Seria: hay contraseña y dinero | El estado del día y de la caja, un formulario a la vez |
| **Hoy** (propietario, nueva) | Panorama | Laptop o celular | Calmada, con autoridad | De 1 a 10 puntos de venta, una fila cada uno |
| **Listas** (salidas, rutas, conductores, trabajadores, puntos) | Datos y altas ocasionales | Laptop | Silenciosa | Una tabla. El alta va en un panel. |
| **Día operativo** (propietario) | Detalle con montos | Laptop o celular | Con autoridad | 5 indicadores y de 1 a 6 cajas |

## 3. Sistema de diseño

Los tokens, la letra, los botones, los campos, las tablas y los talones son los de `DESIGN.md` y no cambian. Se
agregan **patrones de disposición**: todos van en `styles.css`, con los tokens existentes y sin colores nuevos.

| Pieza | Qué es | Implementación (mínima) |
|---|---|---|
| **Marco del propietario y del admin** | Barra lateral en tinta (≥64rem) con la marca, la navegación agrupada y, al pie, la identidad (correo, organización) y «Cerrar sesión» como enlace discreto. En celular: barra superior con un botón «Menú» que despliega la misma navegación. | `AppLayout.tsx` y CSS. Es un único `<nav aria-label="Principal">` que se oculta por CSS, así jsdom y Playwright siguen viendo los enlaces. |
| **Marco del trabajador** | Barra superior en tinta con tres pestañas y una franja de estado («Agencia Centro · Caja abierta desde 08:02»). En celular: barra inferior fija con las tres pestañas, al alcance del pulgar. | `AppLayout.tsx` y CSS. Mismo `<nav>`. |
| **Encabezado de página** | El título, un dato de contexto («4 salidas programadas») y la acción principal a la derecha. | Clase `.page-head`. No es un componente. |
| **Panel** | Las altas y ediciones se abren al lado de la lista (≥64rem, la lista se angosta) o a pantalla completa en celular. Al abrirse, el foco va al primer campo. Se cierra con Esc o con «Cerrar», y el foco vuelve al botón que lo abrió. | `shared/ui/Panel.tsx` (el único componente nuevo compartido). Usa `<dialog open>` no modal, porque jsdom 31 no implementa `showModal`. |
| **Estado** | Un rótulo plano: «Abierto», «Cerrado», «En curso», «Sin abrir». Va con contorno de tinta; el rojo solo marca un faltante. | Clase `.badge`. |
| **Indicadores** | Una etiqueta y una cifra grande. | Ya existe: `.details.totals .lead`. Se reusa. |
| **Selector de salidas** | Un grupo de radios en filas, agrupado por fecha. Cada fila muestra la hora (grande), la ruta, la tarifa y los cupos libres. Una salida agotada queda deshabilitada. | Va dentro de `NewSalePage`, porque se usa una sola vez. |
| **Cantidad** | Los botones − y + alrededor del campo «Pasajeros». La etiqueta no cambia. | Va dentro de `NewSalePage`. |
| **Boleto** | La venta registrada se muestra como un talón, sin la letra roja, que queda reservada a X y Z. | Reusa `.stub`. |
| **Tabla → fichas** | En celular, las tablas de Días operativos, Cajas del día, Salidas, Trabajadores y Conductores se apilan como fichas. Cada fila es una ficha y cada celda muestra su etiqueta (`data-label`). | CSS y el atributo `data-label`. Los roles explícitos (`role="row"`, `role="cell"`) conservan la semántica. |
| **Estado vacío** | La frase actual, sin cambiar su texto, y el botón de la acción. | Markup. |
| **Confirmación** | «Dar de baja» y «Desactivar» piden confirmar en línea («¿Dar de baja a Ana Quispe? Cerrará sus sesiones.» y los botones Confirmar y Cancelar). | Estado local. No se agrega una dependencia. |

Se mantienen sin cambios el espaciado (base 4 px y sus múltiplos de `styles.css`), el radio de 2 px, la ausencia
de sombras y el movimiento (200 ms para el talón; 150 ms para la entrada del panel, que se anula con
`prefers-reduced-motion`).

## 4. Nueva arquitectura de información

**Trabajador.** Tres pestañas en el orden del turno:

| Pestaña | Ruta | Cambio |
|---|---|---|
| **Vender** | `/sales` | Pasa a ser la portada. `/sales/new` redirige aquí y la página vacía «Ventas» se elimina. |
| **Caja** | `/cash` | Abrir y cerrar la caja (X) y el día (Z). |
| **Reporte diario** | `/reports/daily` | Sin cambios de ruta. |

**Propietario.** La barra lateral agrupa los enlaces:

| Grupo | Enlaces |
|---|---|
| **Operación** | **Hoy** (`/today`, nueva, la portada), Días operativos, Reporte diario |
| **Servicio** | Salidas, Rutas, Conductores |
| **Empresa** | Puntos de venta, Trabajadores, Organización |

**Admin.** Organizaciones. La página de cada organización lleva una navegación local: Ficha y usuarios · Ventas y
cierres · Crear trabajador.

## 5. Pantallas

### Vender (trabajador, `/sales`)

- **Sin día o sin caja abierta:** en lugar del formulario deshabilitado aparecen, en el mismo lugar, «Abrir día» y
  «Abrir caja».
  - Son los mismos componentes que usa Caja: el formulario de apertura se extrae de `CashPage` a
    `OpenRegisterForm`.
  - Al abrir, aparece el formulario de venta. El trabajador no sale de la pantalla.
- **Con la caja abierta (escritorio):**
  - A la izquierda va la venta: el selector de salidas, la cantidad, el total grande y «Confirmar venta» a todo
    el ancho.
  - A la derecha va «Mi caja» (abierta desde, monto inicial, ventas y total) y el boleto de la última venta.
- **Después de vender:** aparece el boleto, el formulario se reinicia, se refrescan los cupos y el foco vuelve al
  selector para el siguiente pasajero.
- **Dos fuentes de datos:**
  - El total de «Mi caja» sale de la proyección (`myCashSession`), que llega con unos segundos de retraso.
  - El boleto sale de la respuesta de la venta y es inmediato.

```
Escritorio (1440)
┌──────────────────────────────────────────────────────────────────────────┐
│ TransPort ERP   Vender  Caja  Reporte diario     Agencia Centro · Ana Q. │ barra de tinta
├──────────────────────────────────────────────────────────────────────────┤
│ Vender                                                                   │
│ Salida                                         ┌ Mi caja ──────────────┐ │
│ Hoy, 24 nov.                                   │ abierta desde  08:02  │ │
│ ○ 10:00  Lima → Ica        S/ 45.00  12 libres │ inicial     S/ 50.00  │ │
│ ● 11:30  Lima → Huancayo   S/ 60.00   3 libres │ 7 ventas   S/ 315.00  │ │
│ ○ 14:00  Lima → Ica        S/ 45.00   agotada  └───────────────────────┘ │
│ Mañana, 25 nov.                                ┌ Venta registrada ─────┐ │
│ ○ 07:00  Lima → Ica        S/ 45.00  40 libres │ Lima → Huancayo 11:30 │ │
│                                                │ 2 pasajeros S/ 120.00 │ │
│ Pasajeros   [−]  2  [+]                        └───────────────────────┘ │
│ Total a cobrar en efectivo        S/ 120.00                              │
│ [               Confirmar venta               ]                          │
└──────────────────────────────────────────────────────────────────────────┘

Celular (390)
┌────────────────────────────┐
│ TransPort ERP  Agencia C.  │
│ Caja abierta · 7 · S/ 315  │ franja de estado
├────────────────────────────┤
│ Hoy, 24 nov.               │
│ ○ 10:00 Lima → Ica         │
│   S/ 45.00 · 12 libres     │
│ ● 11:30 Lima → Huancayo    │
│   S/ 60.00 · 3 libres      │
│ Pasajeros   [−] 2 [+]      │
│ Total         S/ 120.00    │
│ [   Confirmar venta    ]   │
├────────────────────────────┤
│ Vender │ Caja │ Reporte d. │ barra inferior
└────────────────────────────┘
```

### Caja (trabajador, `/cash`)

- **Orden del turno:** primero la caja (abrir o cierre X) y debajo el día (cierre Z, que es menos frecuente).
- **Cierre Z:** su contraseña solo se muestra cuando no hay caja abierta, como hoy, con el motivo visible.
- **Al abrir la caja:** aparece el botón «Ir a vender».
- Los talones X y Z no cambian.

### Reporte diario

- **Trabajador:** una fila de indicadores arriba (ventas, pasajeros y total de su caja) y la tabla debajo. El
  estado de la caja va como rótulo.
- **Propietario:**
  - Los cuatro filtros van en una sola fila a ≥64rem.
  - Los indicadores van arriba.
  - Los totales siguen también en el pie de la tabla, porque una prueba busca la fila «Totales».

### Hoy (propietario, `/today`, nueva)

- **Una fila por punto de venta,** con el nombre, el estado del día («Sin abrir», «Abierto desde 07:58» o
  «Cerrado 20:15»), el total vendido y «Ver día».
- **Arriba,** el total del día de toda la organización.
- **Datos:** `businessDayTotals` y `listPointsOfSale`, que ya existen. No se necesita un endpoint nuevo.
  - «Hoy» se calcula en hora de Perú.
  - Se refresca cada 30 s.

```
┌───────────────┬──────────────────────────────────────────────────────────┐
│ TransPort ERP │ Hoy · lunes 24 nov.                 Total  S/ 1,240.00   │
│ E2E Caja SAC  │──────────────────────────────────────────────────────────│
│               │ Punto de venta    Día                 Total vendido      │
│ OPERACIÓN     │ Agencia Centro    [Abierto] 07:58       S/ 860.00 Ver día│
│ ▌Hoy          │ Agencia Norte     [Cerrado] 20:15       S/ 380.00 Ver día│
│  Días operat. │ Agencia Sur       [Sin abrir]                  —         │
│  Reporte d.   │                                                          │
│ SERVICIO      │                                                          │
│  Salidas      │                                                          │
│  Rutas        │                                                          │
│  Conductores  │                                                          │
│ EMPRESA       │                                                          │
│  Puntos de v. │                                                          │
│  Trabajadores │                                                          │
│  Organización │                                                          │
│               │                                                          │
│ owner@…       │                                                          │
│ Cerrar sesión │                                                          │
└───────────────┴──────────────────────────────────────────────────────────┘
```

### Listas con panel (Salidas, Rutas, Conductores, Puntos de venta, Trabajadores, Organizaciones)

- **Encabezado:** el título, el conteo y el botón principal («Nueva salida», «Nueva ruta», etc.).
- **La tabla ocupa el ancho.** El alta se abre en el panel, con los mismos campos, etiquetas y botón
  («Programar salida», «Crear ruta», etc.).
- **Al crear,** el panel se cierra, el aviso `role="status"` aparece bajo el encabezado y la fila nueva se
  resalta.
- **Conductores:** «Editar» abre el mismo panel con los datos.
- **Salidas:** «Conductores» abre el panel con `DepartureDrivers` en lugar de expandir la fila.
- **Trabajadores** gana su tabla, con nombre (enlace), punto de venta, correo, estado y caja abierta. Usa
  `listUsers` filtrado por rol, que ya existe.
- **Puntos de venta** muestra cuántos trabajadores tiene cada punto, con la misma consulta.

```
┌───────────────┬────────────────────────────────────┬─────────────────────┐
│ (barra)       │ Salidas · 4 programadas [Nueva salida]│ Nueva salida  Cerrar│
│               │ Ruta         Salida        Tarifa  Libres│ Ruta  [Selecciona▾]│
│               │ Lima → Ica   24 nov 10:00  45.00   12 …  │ Fecha y hora [   ] │
│               │ Lima → Hyo.  24 nov 11:30  60.00    3 …  │ Tarifa (S/)  [   ] │
│               │                                      │ Capacidad    [   ] │
│               │                                      │ [Programar salida] │
└───────────────┴──────────────────────────────────────┴─────────────────────┘
```

### Días operativos y Día operativo (propietario y admin)

- **Lista de días:**
  - Las filas se agrupan bajo un encabezado de fecha y cada fila muestra solo las horas.
  - El estado va como rótulo.
  - Se conserva el enlace «Ver día».
- **Detalle del día:**
  - El título pasa a ser «Agencia E2E · 24 nov. 2026», con el rótulo de estado y una miga «Días operativos /» en
    lugar de «Volver a…».
  - Las acciones van como botones en el encabezado. Los enlaces conservan sus textos: «Ventas del día por ruta y
    salida» y «PDF del Z».
  - Debajo van los indicadores y la tabla de cajas, que en el celular se apila en fichas.
  - «Cerrar caja» abre el panel con `CloseRegisterForm`.

```
Celular (390)
│ Días operativos /                  │
│ Agencia E2E · 24 nov. [Cerrado]    │
│ Total vendido   S/ 0.00            │
│ Ventas          0 (0 pasajeros)    │
│ [Ventas del día…]  [PDF del Z]     │
│ Cajas                              │
│ ┌ 1  Ana Quispe        Cerrada ───┐│
│ │ 14:58 → 14:58                   ││
│ │ Total S/ 0.00  Esperado S/ 50.00││
│ │ Declarado S/ 45.00              ││
│ │ Diferencia -S/ 5.00 (faltante)  ││
│ │ PDF del X                       ││
│ └─────────────────────────────────┘│
```

### Organización y panel del admin

- **Organización:** «Datos legales» (solo lectura) y «Ficha» lado a lado a ≥64rem.
- **Panel del admin:** el encabezado lleva la navegación local. La ficha y las tablas quedan en secciones, y el
  alta de propietario se mueve al panel.

## 6. Fases

Cada fase sigue TDD. Las pruebas existentes que haya que tocar se piden **antes** de editarlas, con el archivo, la
prueba, el fallo y el cambio propuesto, y la aprobación queda en el mensaje de commit. Las ediciones previstas son
de dos tipos, y ninguna quita ni debilita una aserción:

- agregar un clic en el botón que abre el panel antes de llenar el formulario;
- elegir un radio en lugar de una opción.

| Fase | Contenido | Archivos | Pruebas existentes afectadas (estimado) |
|---|---|---|---|
| **1. v0** (Checkpoint 2) | El marco de ambos roles, `Panel`, `.page-head`, `.badge` y dos pantallas completas: **Vender** y **Salidas**. Capturas a 1440, 1024 y 390 para el usuario. **Se para aquí.** | `AppLayout.tsx`, `routes.tsx`, `session.tsx` (portada del trabajador sin cambio de URL), `styles.css`, `shared/ui/Panel.tsx`, `NewSalePage.tsx`, `CashPage.tsx` (extraer `OpenRegisterForm`), `DeparturesPage.tsx`; se borra `SalesPage.tsx` | `NewSalePage.test` (3, radio), `DeparturesPage.test` (2-3, clic), `DepartureDrivers.test` (si cambia el contenedor), e2e `cash-sale-close` (salida por radio y clic en «Nueva salida») |
| **2. Trabajador** | Caja reordenada, franja de estado, barra inferior en celular, indicadores en Reporte diario | `CashPage.tsx`, `BusinessDayCard.tsx`, `MyCashSessionReport.tsx`, `AppLayout.tsx` | Ninguna prevista |
| **3. Propietario** | Portada **Hoy**, listas con panel (Rutas, Conductores, Puntos de venta, Trabajadores con tabla), confirmaciones, estados vacíos con acción, Organización | `features/reports/TodayPage.tsx` (nueva, con prueba), `RoutesPage`, `DriversPage`, `PointsOfSalePage`, `WorkersPage`, `WorkerPage`, `OrganizationPage`, `routes.tsx`, `session.tsx` | `SignInPage.test` (1: la portada pasa de `/organization` a `/today`), `WorkersPage.test` (~5), `RoutesPage.test` (2), `PointsOfSalePage.test` (1), `DriversPage.test` (3), `WorkerPage.test` (si confirma la baja), e2e `auth-and-worker` y `cash-sale-close` (altas con clic) |
| **4. Reportes** | Días operativos agrupados, detalle con miga y acciones, fichas en celular, filtros en una fila | `BusinessDaysPage`, `BusinessDayPage`, `DailyReportPage`, `SalesTable` | Ninguna prevista: se conservan «Ver día», «Totales» y los textos de los enlaces |
| **5. Admin** | Organizaciones con panel y la página de la organización con navegación local | `OrganizationsPage`, `OrganizationAdminPage`, `ReauthenticateGate` | `OrganizationsPage.test` (3), `OrganizationAdminPage.test` (alta de propietario), e2e (crear organización, 3 specs) |
| **6. Cierre** | Todas las suites, E2E, capturas antes y después de cada pantalla a 1440, 1024 y 390, recorrido con teclado, detector de impeccable, `DESIGN.md` (nuevos patrones), `CLAUDE.md` y la fila 1.7 del roadmap | docs | — |

En total se estiman **unas 30 ediciones de pruebas** en las fases 1, 3 y 5, todas del tipo «abrir antes de
llenar». La opción A de la decisión 1 (abajo) las reduce a unas 6.

## 7. Decisiones para el usuario (Checkpoint 1)

1. **Altas: ¿panel o formulario lateral fijo?**
   - **B (recomendado):** un botón «Nueva …» abre el panel. Las listas quedan limpias. Cuesta unas 25 ediciones
     de pruebas para agregar el clic.
   - **A:** el formulario queda siempre visible en una columna a la derecha (≥64rem) y debajo de la tabla en el
     celular. No toca pruebas, pero el alta sigue ocupando pantalla.
2. **Selector de salidas: radios en filas (recomendado) o el `select` actual.** Los radios son el cambio que más
   acelera el mostrador. Cuestan unas 4 ediciones: 3 unitarias y 1 E2E.
3. **Portada del propietario: la nueva «Hoy» (recomendado) o seguir en Organización.** Cuesta 1 edición
   (`SignInPage.test`).
4. **Número de ola:** se propone **1.7**, antes de la Ola 2, y se agrega la fila al roadmap al aprobar el plan.

**Resueltas (2026-11-24):** el usuario pidió «empieza a aplicar el plan»; se aplican las opciones recomendadas: panel (B),
radios para las salidas, portada «Hoy» y Ola 1.7. Cada edición de una prueba existente sigue pidiendo aprobación aparte.

## 8. Fuera de alcance

- Endpoints nuevos, búsqueda, paginación, modo oscuro, logo y notificaciones.
- Alertas de licencia vencida.
- Indicadores de cajas abiertas por punto en «Hoy»: necesitarían el detalle de cada día o un endpoint.
- Cambiar textos visibles que buscan las pruebas.

## 9. Riesgos

- **El panel no es modal en jsdom** (`<dialog open>`, porque jsdom 31 no implementa `showModal`). En el celular,
  el contenido de atrás sigue alcanzable con el teclado. Por eso el v0 marca `main` como `inert` mientras el
  panel está abierto a pantalla completa, y se verifica con el teclado.
- **Las fichas en el celular cambian el `display` de la tabla.** Algunos lectores de pantalla pierden entonces la
  semántica de tabla. Se mitiga con roles explícitos, y el cambio se limita a cinco tablas.
- **«Mi caja» y «Hoy» leen proyecciones:** el total llega segundos después de cada venta. Se indica con «se
  actualiza en unos segundos» solo si el v0 lo vuelve confuso.
- **Las ediciones de pruebas dependen de la aprobación.** Si el usuario no las aprueba, se aplica la opción A de
  la decisión 1 y se conserva el `select` de la decisión 2.

## 10. Resultado (2026-11-25)

Completa en seis fases, una por commit (`8b4c825`, `b279ff4`, `93ab7da`, `74ade78`, `0bbbfb9` y el cierre). Al
cierre pasan 73 pruebas unitarias, el build y las 3 E2E, y el detector de impeccable no encuentra problemas en los
archivos cambiados. El usuario aprobó 31 ediciones de pruebas existentes (8, 17 y 6), registradas en cada commit;
ninguna quita ni debilita una aserción.

Diferencias con lo planeado:

- **Hecho además:** las fichas del celular llegaron también a «Hoy», Organizaciones y la página de cada
  organización; la barra del propietario nombra su organización; se corrigió el doble punto tras «p. m.» en el
  reporte del trabajador; la lista de trabajadores no enlaza la ficha cuando la lee el admin.
- **No hecho:**
  - Organización con «Datos legales» y «Ficha» lado a lado: la ficha ya usa dos columnas y entra bien apilada.
  - El conteo de trabajadores por punto de venta: pedía otra consulta y no lo pedía ningún problema del
    diagnóstico.
  - Un botón extra en los estados vacíos: el del encabezado queda justo encima.
  - Los cuatro filtros del reporte del propietario en una fila: viven en dos componentes; quedan en dos filas
    compactas.
  - La confirmación al desactivar un conductor: se revierte con un clic. Sí la pide «Dar de baja» a un trabajador,
    que cierra sus sesiones.
  - Roles explícitos en las fichas del celular: Safari puede perder la semántica de tabla al cambiar su `display`.
  - La identidad del usuario en la barra: la sesión no trae el correo; se muestran el punto de venta (trabajador)
    y la organización (propietario).
