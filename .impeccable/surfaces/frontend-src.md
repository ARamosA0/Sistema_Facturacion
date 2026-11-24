---
version: 1
slug: "frontend-src"
primary_target: "frontend/src"
related_targets: []
---

# Interfaz de TransPort ERP (todas las pantallas)

## Alcance y modo
Toda la aplicación web (`frontend/src`): pantallas del trabajador, del propietario y del admin. Modo Operate.

## Audiencia y tareas
Trabajador de agencia (abrir día y caja, vender, cierres X y Z con contraseña, ver su caja) y propietario
(administrar personas, conductores, rutas y salidas; revisar días con sus cajas; cerrar una caja abandonada),
con el mismo peso; el admin, secundario. Equipos: PC, tablet o celular según la agencia.

## Restricciones
Se conservan textos visibles, etiquetas accesibles, roles ARIA, rutas y estructura de tablas: las pruebas
dependen de ellos. Pedido del dueño: minimalista, colores planos, un solo tipo de letra.
Aprobado por el dueño (2026-11-24), ante la pregunta sobre la columna "Turno", la fila "Ventas" del detalle del
día y el punto duplicado tras la hora en Caja: "Mantener los tres". Quedan la columna "Turno" con el numeral en
rojo, la fila "Ventas" en los totales del día y "Abierto desde {fecha}" sin el punto final.

## Direction contract
THESIS: Cada venta y cada cierre es un talón del talonario del mostrador; rechaza la plantilla de panel SaaS de
barra lateral gris con tarjetas blancas sombreadas.
OWN-WORLD: Papel #FBFAF6 de fondo, una sola tinta azul #1F3A93 para la barra superior, títulos, filetes y
acciones primarias; rojo #C8102E solo para numerales de turno y faltantes; filetes #D9DFEE. Todo plano: sin
sombras ni degradados. Una sola familia, Archivo, autoalojada. Tablas con filete de tinta bajo el encabezado.
Resúmenes de cierre como talones: hoja blanca, borde de tinta de 1.5px, perforación punteada bajo la cabecera
y el numeral del turno en rojo.
STORY: El trabajador abre el día y su caja, vende, hace el X y el Z y se va con el talón de su cierre; el
propietario lee cada día con sus cajas y cierra una abandonada; el admin confirma su contraseña y lee.
FIRST VIEWPORT: Barra superior de tinta con el nombre y la navegación; título del punto y la fecha; banda de
totales entre un filete de tinta y uno fino (total vendido, ventas, pasajeros); la tabla de cajas; la acción
primaria ("Cerrar caja", "Cierre Z") como botón de tinta. Interacción firma: al cerrar, el talón del cierre
aparece desprendiéndose desde la perforación (recorte de 200 ms, salida exponencial; sin movimiento con
prefers-reduced-motion).
FORM: Talonario, candidato 1 de mi lista ordenada (tarjeta IMPECCABLE’S PICK), seed:f3074ed4e3be291f.
FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance

## Decisiones abiertas
Sin logo todavía (el nombre ocupa su lugar). El modo oscuro se retira: el talonario es papel y el uso es en
agencias iluminadas.
