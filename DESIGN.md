---
name: TransPort ERP
description: El talonario del mostrador; papel, una sola tinta azul y un rojo contado para turnos, cierres y faltantes.
colors:
  ink: "#1f3a93"
  ink-deep: "#172c70"
  ink-soft: "#c7d1f0"
  red: "#c8102e"
  paper: "#fbfaf6"
  sheet: "#ffffff"
  tint: "#eef1f8"
  rule: "#d9dfee"
  field: "#7d879e"
  text: "#1b1b1b"
  muted: "#5e6577"
typography:
  headline:
    fontFamily: "Archivo, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Archivo, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    lineHeight: 1.3
  figure:
    fontFamily: "Archivo, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 700
    lineHeight: 1.2
    fontFeature: "tnum"
  body:
    fontFamily: "Archivo, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Archivo, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: 1.5
  table-head:
    fontFamily: "Archivo, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 700
    lineHeight: 1.5
rounded:
  base: "2px"
spacing:
  "1": "0.25rem"
  "2": "0.5rem"
  "3": "0.75rem"
  "4": "1rem"
  "5": "1.5rem"
  "6": "2rem"
  "7": "3rem"
components:
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.sheet}"
    rounded: "{rounded.base}"
    padding: "0.5rem 1.5rem"
    height: "2.75rem"
  button-primary-hover:
    backgroundColor: "{colors.ink-deep}"
  button-secondary:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    rounded: "{rounded.base}"
    padding: "0.5rem 1.5rem"
    height: "2.75rem"
  button-secondary-hover:
    backgroundColor: "{colors.tint}"
  button-on-ink:
    backgroundColor: "transparent"
    textColor: "{colors.sheet}"
    rounded: "{rounded.base}"
    padding: "0.5rem 1.5rem"
    height: "2.75rem"
  button-on-ink-hover:
    backgroundColor: "{colors.ink-deep}"
  button-in-table:
    padding: "0.25rem 0.75rem"
    height: "2.25rem"
  input:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.text}"
    typography: "{typography.body}"
    rounded: "{rounded.base}"
    padding: "0.5rem 0.75rem"
    height: "2.75rem"
  field-label:
    textColor: "{colors.text}"
    typography: "{typography.label}"
  topbar:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.sheet}"
    padding: "0 2rem"
    height: "4rem"
  nav-link:
    textColor: "{colors.ink-soft}"
  nav-link-active:
    textColor: "{colors.sheet}"
  card:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.text}"
    rounded: "{rounded.base}"
    padding: "1.5rem"
  stub:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.text}"
    rounded: "{rounded.base}"
  stub-mark:
    textColor: "{colors.red}"
    typography: "{typography.title}"
  table-head:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    typography: "{typography.table-head}"
    padding: "0.75rem"
  table-row-hover:
    backgroundColor: "{colors.tint}"
  totals-figure:
    textColor: "{colors.ink}"
    typography: "{typography.figure}"
  totals-value:
    textColor: "{colors.text}"
  turn-numeral:
    textColor: "{colors.red}"
---

# Design System: TransPort ERP

## Overview

**Creative North Star: "El talonario del mostrador"**

Cada venta y cada cierre de caja es un talón del talonario que la agencia tiene en el mostrador. La interfaz se
imprime como ese talonario: un papel cálido de fondo, hojas blancas encima y una sola tinta azul para todo lo que
es estructura o acción (la barra superior, los títulos, los filetes que abren y cierran los datos, los enlaces y
los botones). El rojo aparece contado, como el numeral impreso de un talón: el turno, la letra del cierre, el
faltante y el error.

La densidad es la de un libro de caja: tablas anchas con filetes, cifras tabulares alineadas a la derecha, pares
etiqueta y valor, y mucho aire entre secciones (3rem sobre cada subtítulo). Todo es plano; la profundidad es
hoja sobre papel con un filete fino. El único gesto de movimiento es el talón del cierre, que se desprende desde
su perforación al aparecer.

El dueño del producto pidió interfaces minimalistas, colores planos y un solo tipo de letra; el usuario eligió
la dirección «Talonario», que rechaza la plantilla de panel SaaS de barra lateral gris con tarjetas blancas
sombreadas. Solo hay tema claro.

**Key Characteristics:**
- Una tinta azul sobre papel; el rojo solo como señal contada.
- Una sola familia (Archivo, autoalojada) para todo, con cifras tabulares en todo dato comparable.
- Plano por completo: sin sombras ni degradados; hojas con filete de 1px sobre el papel.
- Filetes de tinta de 2px que abren y cierran bloques de datos, como la cabecera de un talonario.
- El talón de cierre (X, Z) como componente firma, con borde de tinta, perforación punteada y letra roja.
- Esquinas casi rectas (2px) en todo.

## Colors

Un papel cálido, una hoja blanca, una tinta azul de imprenta con dos variantes funcionales y un rojo de señal;
el resto son neutros teñidos de la misma tinta. Solo tema claro (`color-scheme: light`).

### Primary
- **Tinta de imprenta** (#1F3A93): la barra superior, los títulos `h1` y `h2`, los encabezados y filetes de
  tabla, la banda de totales, los enlaces, el fondo de los botones primarios, el contorno de foco, el cursor de
  texto, la selección de texto y los íconos SVG de los campos (flecha del select, calendario).
- **Tinta profunda** (#172C70): solo estados; el hover de botones primarios y de enlaces, y el hover del botón
  de cerrar sesión sobre la barra.
- **Tinta clara** (#C7D1F0): texto de los enlaces de navegación inactivos sobre la barra de tinta y borde del
  botón secundario dentro de ella (contraste de unos 6.5:1 contra la tinta).

### Secondary
- **Rojo de talón** (#C8102E): el numeral de turno en la tabla de cajas, la letra del cierre (X, Z) en la cabecera
  del talón, la diferencia negativa (faltante) y los mensajes y bordes de error de validación.

### Neutral
- **Papel** (#FBFAF6): el fondo de toda página, incluido el inicio de sesión.
- **Hoja** (#FFFFFF): tarjetas, talones, tablas y campos; también el texto sobre la tinta.
- **Velo de tinta** (#EEF1F8): hover de filas de tabla y del botón secundario.
- **Filete** (#D9DFEE): borde de tarjetas, separador de filas y de elementos de lista, filete inferior de la
  lista de datos, perforación punteada del talón y riel de las barras de desplazamiento.
- **Borde de campo** (#7D879E): el borde de inputs y selects en reposo, elegido para llegar a 3:1 contra la hoja.
- **Texto** (#1B1B1B): el texto corrido y los valores de tabla.
- **Texto apagado** (#5E6577): estados vacíos, "Cargando…", notas y las etiquetas (`dt`) de las listas de datos.

### Named Rules
**The One Ink Rule.** Todo lo que es estructura o acción se imprime en la tinta #1F3A93. No hay un segundo color de
acento; la tinta profunda existe solo para el hover y la tinta clara solo para texto sobre la barra.

**The Counted Red Rule.** El rojo marca exactamente cuatro cosas: el numeral de turno, la letra del cierre, el
faltante y el error. Nunca decora, nunca es una insignia de estado y nunca marca un sobrante, que va en tinta de
texto normal.

## Typography

**Display Font:** Archivo (con `sans-serif` de respaldo)
**Body Font:** Archivo, la misma familia
**Label/Mono Font:** Archivo; no hay monoespaciada, las cifras usan `tabular-nums`

**Character:** Una grotesca de ancho normal y trazo firme, autoalojada en dos cortes woff2 (latin y latin-ext) con
eje de peso 400 a 700. Los títulos en 700 y en tinta, el cuerpo en 400 y en texto, las etiquetas en 600: la
jerarquía la dan tamaño, peso y color, nunca otra familia.

### Hierarchy
- **Headline** (700, 1.75rem, 1.2, -0.02em, `text-wrap: balance`): el `h1` de cada pantalla, en tinta, con 1.5rem
  debajo.
- **Title** (700, 1.25rem, 1.3): los `h2` de sección y de tarjeta, en tinta, con 3rem encima en el flujo de página
  (0 cuando abren una tarjeta o un talón). La marca "TransPort ERP" usa este tamaño con -0.01em.
- **Figure** (700, 1.5rem, 1.2, cifras tabulares): solo las cifras que encabezan la banda de totales (lo que el
  día vendió: total y ventas), en tinta; bajan a 1.125rem en pantallas angostas. El resto de valores de la banda
  van en cuerpo, en 600 y en texto.
- **Body** (400, 1rem, 1.5, `text-wrap: pretty`): texto corrido, celdas de tabla y valores de campos.
- **Label** (600, 0.875rem): etiquetas de campo. Los mensajes de error usan 0.875rem en 500 y rojo; las
  etiquetas de la banda de totales, 0.875rem en texto apagado.
- **Table head** (700, 0.8125rem): encabezados de columna, en tinta.

### Named Rules
**The One Family Rule.** Archivo y nada más: marca, títulos, cifras, tablas y formularios. Ni una segunda familia,
ni una monoespaciada, ni una fuente del sistema para títulos.

**The Tabular Figures Rule.** Toda cifra que se compara usa cifras tabulares: tablas, filas del talón y banda de
totales. En tablas, montos y conteos se alinean a la derecha.

## Layout

El contenido vive en una columna centrada de hasta 80rem con 2rem a los lados y 3rem al pie; bajo 48rem el margen
pasa a 1rem a los lados (1.5rem arriba, 2rem al pie). El ritmo sale de una escala de siete pasos (4, 8, 12, 16, 24,
32 y 48px): 1rem entre campos y entre hojas apiladas, 1.5rem de relleno en tarjetas y entre columnas, 3rem antes
de cada subtítulo de sección.

Tarjetas y talones tienen un ancho máximo de 36rem; las tablas ocupan todo el ancho de la columna. Desde 64rem:

- Caja y Vender se parten en dos columnas (36rem y 30rem, con 1rem de separación vertical y 2rem entre
  columnas): los formularios a la izquierda y, a la derecha, los talones de los cierres o la columna lateral
  (`.side`: «Mi caja» arriba, fija, y el boleto de la última venta debajo); los párrafos sueltos cruzan ambas.
- Una lista con su panel abierto se parte en la lista (el resto) y el panel (22rem, fijo al desplazar), con 1.5rem
  entre ambos.
- Los formularios largos (ficha de la organización, conductores) ponen los campos en dos columnas de hasta 48rem
  en total, con 1.5rem entre ellas; títulos y mensajes ocupan la fila entera y el botón queda alineado a la
  izquierda en su celda.

Los filtros son una fila de selects que se envuelve (cada uno de 14rem de base y hasta 26rem) sobre lo que filtran.
Las listas de datos son una rejilla de dos columnas (etiqueta al ancho de su contenido, valor en el resto). La
banda de totales es una fila que se envuelve, con 1rem de separación vertical y 3rem horizontal y cada etiqueta
encima de su valor. Bajo 48rem pasa a una rejilla de dos columnas iguales con 1rem de separación: cada par de
dónde y cuándo ocupa la fila entera, para que una fecha no se parta, y las dos cifras comparten la última fila.

Cada página abre con su encabezado (`.page-head`): el título, una línea de contexto en texto apagado (un conteo, la
fecha, el punto de venta) y, a la derecha, la acción principal o las acciones de la página. Una página de detalle
lleva encima una miga de pan (`.crumb`, 0.875rem) hacia su lista.

El marco depende del rol (ver Navigation): el trabajador conserva la barra de tinta superior; el propietario y el
admin tienen una barra lateral de tinta de 15rem desde 64rem, y un botón «Menú» debajo de ese ancho.

### Named Rules
**The Scroll, Don't Break Rule.** Una tabla ancha se desplaza en horizontal dentro de su contenedor; ninguna celda
parte una fecha o un monto. Bajo 48rem las tablas de datos (`table.cards`) se leen como fichas: cada fila es una
ficha y cada celda lleva el nombre de su columna. Una tabla sin fichas mantiene fija su primera columna, con un
filete de 1px en su borde interior como señal de que se desplaza.

## Elevation & Depth

El sistema no tiene sombras de elevación ni degradados. La profundidad es tonal y de línea: una hoja blanca sobre
el papel cálido, delimitada por un filete de 1px; el talón se distingue por su borde de tinta de 1.5px, no por
elevarse. Las celdas fijas de las tablas en pantallas angostas tapan lo que pasa por debajo con el blanco de la
hoja y llevan en su borde interior un filete de 1px en color filete, dibujado como sombra interior sin desenfoque
porque los bordes colapsados de la tabla no viajan con una celda fija. Es un filete, no una elevación.

### Shadow Vocabulary
- **Sticky edge** (`box-shadow: inset -1px 0 0 var(--rule)` en la primera columna fija; `box-shadow: inset 1px 0 0
  var(--rule)` en la última): el filete que separa una columna fija de lo que se desplaza bajo ella, solo bajo
  48rem y solo en tablas de más de una columna.

### Named Rules
**The Flat Paper Rule.** Nada proyecta sombra ni lleva degradado: ninguna sombra con desenfoque ni desplazada hacia
afuera. Si un elemento necesita separarse, recibe un filete o un borde de tinta, nunca una elevación; la única
sombra del sistema es el filete interior de 1px de las columnas fijas.

## Shapes

Esquinas casi rectas: un único radio de 2px para botones, campos, tarjetas y talones; nada es píldora ni círculo.
La forma la ponen los filetes, con pesos fijos: 1px de filete para separar filas y bordear hojas, 1px de tinta en
botones, 1px gris de campo en inputs, 1.5px de tinta en el talón, 2px de tinta para abrir y cerrar bloques de datos,
2px punteado de filete para la perforación del talón y 1px de filete en el borde interior de las columnas fijas. La navegación activa se subraya con 2px; los enlaces, con
1px separado 3px del texto, que pasa a 2px en hover.

### Named Rules
**The Ledger Rule.** Un filete de tinta de 2px abre y cierra cada bloque de datos: bajo el encabezado de una
tabla, sobre su fila de totales y sobre una lista de datos o banda de totales. Entre filas va solo el filete
fino de 1px.

## Components

### Buttons
Impresos en la tinta, firmes y sin adorno.
- **Shape:** esquinas casi rectas (2px), alto mínimo de 2.75rem (44px), apto para dedo en tablet y celular.
- **Primary:** fondo de tinta, texto blanco en 600, borde de 1px de tinta, relleno de 0.5rem por 1.5rem.
- **Hover / Focus:** el fondo y el borde pasan a tinta profunda (transición de 150ms, ease-out); al presionar baja
  1px. El foco es un contorno de tinta de 2px separado 2px. Deshabilitado: opacidad 0.45 y cursor no permitido.
- **Secondary:** el contorno del primario; hoja blanca, texto y borde de tinta, hover en velo de tinta.
- **Quiet:** transparente y sin borde, en 500: lo que no debe competir con la acción de la página («Cerrar sesión»,
  «Cerrar» de un panel, «Cancelar»). Sobre la tinta va en tinta clara y el hover pasa a tinta profunda.
- **Link as button:** un enlace que lleva al paso siguiente («Ir a vender», «Ventas y cierres») toma la forma del
  secundario (`a.button`).
- **In table:** dentro de una celda baja a 2.25rem de alto con 0.25rem por 0.75rem de relleno.

### Cards / Containers
- **Corner Style:** 2px.
- **Background:** hoja blanca sobre el papel.
- **Shadow Strategy:** ninguna (ver Elevation & Depth).
- **Border:** 1px de filete.
- **Internal Padding:** 1.5rem (1rem a los lados bajo 48rem); ancho máximo de 36rem, o 48rem cuando el
  formulario va en dos columnas. Un `h2` que abre la tarjeta no lleva margen superior; dos hojas seguidas se
  separan 1rem. Las listas dentro de una tarjeta son filas con etiqueta y acción separadas por un filete de 1px.

### Inputs / Fields
- **Style:** etiqueta encima (0.875rem, 600) con 0.25rem de separación; campo blanco de 2.75rem de alto, borde de
  1px gris de campo, esquinas de 2px, relleno de 0.5rem por 0.75rem. El select dibuja su propia flecha en tinta y
  el selector de fecha su propio calendario en tinta, ambos como SVG.
- **Focus:** hover y foco llevan el borde a tinta; el foco suma un contorno de tinta de 2px pegado al borde.
- **Error / Disabled:** un campo inválido tiene borde rojo y su mensaje debajo en rojo (0.875rem, 500). Los errores
  del formulario van en rojo y las confirmaciones en tinta, en 600.

### Navigation
Un solo `<nav aria-label="Principal">` por rol; cambia de forma, no de enlaces.
- **Trabajador:** la barra de tinta superior (4rem) con la marca, tres pestañas en el orden del turno (Vender, Caja,
  Reporte diario), su punto de venta y el estado de su caja («Caja [abierta] desde 8:00 a. m.», con el estado como
  rótulo) y «Cerrar sesión» discreto. Enlaces en 500, en tinta clara; el activo en blanco con un subrayado de 2px.
  Bajo 48rem las pestañas bajan a una barra fija al pie, al alcance del pulgar, y el estado ocupa su propia línea.
- **Propietario y admin:** una barra lateral de tinta de 15rem, fija al alto de la ventana: la marca, el nombre de
  la organización (el comercial, si hay) en tinta clara, los enlaces agrupados bajo rótulos en versalitas
  (Operación, Servicio, Empresa; 0.75rem, 700) y «Cerrar sesión» al pie. El activo lleva fondo de tinta profunda y
  un filete blanco de 3px a la izquierda. Bajo 64rem la barra vuelve arriba con un botón «Menú» que despliega la
  misma navegación.
- El foco dentro de la tinta es un contorno blanco.

### Tables
- **Style:** tabla sobre hoja blanca a todo el ancho, celdas con 0.75rem de relleno (1rem en la primera columna),
  filas separadas por un filete de 1px y hover en velo de tinta. Encabezados en tinta (0.8125rem, 700) sobre un
  filete de tinta de 2px; el pie de totales en 700 bajo otro filete de tinta de 2px.
- **Cifras:** montos y conteos a la derecha, con cifras tabulares, sin salto de línea. El numeral de turno va en rojo
  y en 700; una diferencia negativa, en rojo.
- **Grupos y filas nuevas:** una fila de fecha (`tr.group`, 0.8125rem, 700, en tinta sobre su filete de 2px)
  encabeza los días de esa fecha, que conservan solo las horas; la fila recién creada lleva el velo de tinta.
- **Mobile:** las tablas de datos (`table.cards`) se apilan en fichas sobre la hoja: la primera celda es el título
  de la ficha (600, en tinta) y cada otra celda pone el nombre de su columna (`data-label`, en texto apagado) a la
  izquierda y el valor a la derecha; el encabezado queda oculto a la vista pero no a los lectores de pantalla. En la
  ficha de una caja, el numeral rojo del turno va junto al cajero. Una tabla sin fichas se desplaza en horizontal
  con su primera columna fija y un filete de 1px a su derecha.

### Page Head, Crumb and Section Head
- **Page head:** título (1.75rem), contexto en texto apagado y, a la derecha, la acción principal (un botón) o las
  acciones de la página (enlaces con forma de botón). Una cifra del encabezado («Total del día») va en tinta
  (1.5rem, 700).
- **Crumb:** el enlace a la lista, seguido de « /» fuera del enlace.
- **Section head:** el subtítulo de una sección con la única acción que la amplía («Nuevo propietario») a su
  derecha.

### Panel
Las altas y ediciones se abren al lado de la lista que cambian, nunca debajo de ella.
- **Shape:** hoja blanca con borde de tinta de 1.5px y esquinas de 2px, relleno de 1.5rem; «Cerrar» (quiet) arriba
  a la derecha. Un formulario que entra al panel pierde su propia hoja.
- **Behavior:** `<dialog open>` no modal, nombrado por su título. Al abrirse el foco va al primer campo; Esc o
  «Cerrar» lo cierran y el foco vuelve al botón que lo abrió. Al guardar se cierra, el aviso queda bajo el
  encabezado y la fila nueva se resalta.
- **Layout:** desde 64rem, una columna de 22rem fija al desplazar junto a la lista; bajo 48rem ocupa la pantalla y la
  lista vuelve al cerrarlo.
- **Motion:** entra en 150ms (opacidad y 0.5rem de desplazamiento); sin movimiento con `prefers-reduced-motion`.

### Badge
Un estado impreso como rótulo plano: borde de 1px del color del texto, esquinas de 2px, 0.8125rem en 600, en tinta
(«Abierto», «Cerrado», «abierta») o en texto apagado («Sin abrir»). Nunca en rojo.

### Departure Picker and Passenger Stepper
La pantalla Vender, la más repetida del mostrador.
- **Picker:** un grupo de radios en filas regladas, bajo el rótulo de su día (0.8125rem, 700, en tinta, sobre un
  filete de 2px). Cada fila de 3rem de alto: el radio en tinta, la hora en 700 y en tinta, la ruta, la tarifa y los
  cupos («12 disponibles») en texto apagado. Hover y selección en velo de tinta; la elegida suma un filete de tinta
  de 3px a la izquierda. Una salida agotada queda deshabilitada en texto apagado. Si el selector mide menos de
  30rem (consulta de contenedor) cada fila se apila: hora y tarifa arriba, ruta y cupos debajo.
- **Stepper:** «−» y «+» (secundarios de 2.75rem) a los lados del campo «Pasajeros», centrado en 1.25rem; «−» se
  deshabilita en 1 y «+» al agotar los cupos.
- **Total:** «Total a cobrar en efectivo» sobre un filete de tinta de 2px, con la cifra en tinta (1.5rem, 700), y
  «Confirmar venta» a todo el ancho. Sin caja abierta la pantalla no muestra la venta: ofrece abrir el día o la
  caja en el mismo lugar.
- **Ticket:** la venta registrada aparece como talón sin letra (la letra roja es solo de X y Z), con la ruta, la
  salida, los pasajeros y el total.

### Stub (talón de cierre)
El componente firma: el resumen de un cierre X o Z, como el talón que se desprende del talonario.
- **Shape:** hoja blanca con borde de tinta de 1.5px y esquinas de 2px, ancho máximo de 36rem.
- **Head:** la letra del cierre en rojo (1.25rem, 700, 0.04em) junto al título, alineados por la línea base,
  sobre una perforación punteada de 2px en filete.
- **Body:** filas de etiqueta y valor que se reparten el ancho, con el valor a la derecha en 600 y cifras
  tabulares; el faltante en rojo. Cierra con el enlace de descarga del PDF (600) o, mientras se genera, una nota
  en texto apagado.
- **Motion:** al aparecer, el cuerpo se despliega desde la perforación: un recorte que empieza a la altura de la
  cabecera (3.5rem) y se abre en 200ms con salida exponencial (`cubic-bezier(0.16, 1, 0.3, 1)`). Con
  `prefers-reduced-motion: reduce` aparece sin animación.

### Details and Totals Band
- **Details:** pares etiqueta y valor entre un filete de tinta de 2px arriba y uno de filete de 1px abajo;
  etiquetas en texto apagado, valores en 600.
- **Totals band:** la misma banda en una fila que se envuelve, con cada etiqueta (0.875rem, texto apagado) encima
  de su valor y cifras tabulares en todos. Abre la lectura de un día operativo: punto, apertura, cierre Z, total y
  ventas. Lo que el día vendió encabeza: total vendido y ventas son cifras en tinta (1.5rem, 700; 1.125rem en
  pantallas angostas). Dónde y cuándo corrió el día (punto, apertura, cierre Z) se lee en cuerpo, en 600 y en
  texto. Bajo 48rem la banda es una rejilla de dos columnas: punto, apertura y cierre Z ocupan cada uno la fila
  entera y total vendido y ventas comparten la última.

## Do's and Don'ts

### Do:
- **Do** imprime la acción primaria como botón de tinta, con texto blanco, alto mínimo de 2.75rem y esquinas de
  2px; la secundaria es su contorno sobre la hoja.
- **Do** presenta el resultado de un cierre (X o Z) como talón: borde de tinta de 1.5px, perforación punteada bajo
  la cabecera, letra del cierre en rojo y filas de etiqueta y valor.
- **Do** cierra el encabezado de cada tabla con un filete de tinta de 2px y abre su fila de totales con otro;
  entre filas, solo el filete de 1px.
- **Do** alinea a la derecha montos y conteos con cifras tabulares y envuelve cada tabla en su contenedor de
  desplazamiento horizontal.
- **Do** deja los bordes de campo en el gris de campo (#7D879E, 3:1 contra la hoja) y llévalos a tinta en hover y
  foco.
- **Do** usa el texto apagado para estados vacíos, cargas y notas, nunca para un dato.
- **Do** desactiva el desprendimiento del talón con `prefers-reduced-motion: reduce`.
- **Do** abre las altas y ediciones en el panel junto a la lista, con la acción en el encabezado de la página.
- **Do** ofrece lo que falta (abrir el día, abrir la caja) en lugar de mostrar deshabilitada una acción que el
  servidor rechazaría.

### Don't:
- **Don't** agregues sombras, degradados ni brillos: el pedido del dueño del producto es colores planos.
- **Don't** armes una barra lateral gris con tarjetas blancas sombreadas: la barra lateral del propietario y del
  admin es de tinta, y el trabajador conserva la barra superior.
- **Don't** uses el rojo para énfasis, insignias de estado, decoración ni para un sobrante.
- **Don't** introduzcas una segunda familia tipográfica ni una monoespaciada.
- **Don't** redondees más de 2px ni uses formas de píldora o círculo.
- **Don't** dejes que una celda de tabla parta una fecha o un monto en dos líneas.
