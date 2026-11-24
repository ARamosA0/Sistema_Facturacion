# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Dos usuarios principales con el mismo peso:

- **Trabajador de agencia:** atiende el mostrador de un punto de venta, a veces con cola de pasajeros. Abre el
  día operativo y su caja, vende cupos en efectivo, hace el cierre X de su caja y el cierre Z del día con su
  contraseña, y consulta solo las ventas de su caja.
- **Propietario de la empresa de transporte:** administra la organización: puntos de venta, trabajadores,
  conductores, rutas y salidas; revisa los días operativos con sus cajas y el reporte diario; cierra una caja
  abandonada.

Usuario secundario: el **administrador de la plataforma**, que da de alta organizaciones y propietarios y, tras
confirmar su contraseña, consulta las ventas y cierres de una organización.

## Product Purpose

TransPort ERP es una plataforma SaaS multiempresa para transporte interprovincial en Perú: venta de cupos por
salida, caja por punto de venta con arqueo, reportes por día operativo y, más adelante, comprobantes
electrónicos (CPE) ante SUNAT. El éxito es que una agencia venda y cuadre su caja sin errores ni esperas, y que
el propietario sepa en todo momento qué vendió cada punto y quién cerró cada caja.

## Operating Context

- El equipo del mostrador varía por agencia: PC con teclado y mouse, tablet táctil o celular. Las pantallas
  deben servir en los tres.
- El día operativo se abre a mano y se cierra con el Z; dentro del día hay varias cajas (turnos), cada una con
  su cierre X. Los cierres X y Z generan un PDF.
- Montos en soles (S/), guardados en céntimos; horas en hora de Perú.
- Toda la interfaz está en español.

## Capabilities and Constraints

- Frontend React 19 + TypeScript (Vite), rutas por rol; la autorización real es del servidor.
- Las pruebas buscan los elementos por su rol, su etiqueta accesible y su texto visible: un rediseño conserva
  textos, etiquetas, rutas y estructura accesible; cambiar un texto exige aprobación para editar pruebas.
- Sin logo por ahora.

## Brand Commitments

- Nombre del producto: **TransPort ERP**.
- Dirección visual pedida por el dueño del producto: interfaces **minimalistas**, **colores planos** y **un solo
  tipo de letra** en todas las pantallas.

## Evidence on Hand

- No hay logo, fotografías ni material de marca. No inventar clientes, cifras ni testimonios.

## Product Principles

- Lo que el trabajador hace muchas veces al día (vender, cerrar caja) va primero y sin fricción.
- Cada monto y cada cierre se entiende de un vistazo: quién, cuándo y cuánto.
- Cada rol ve solo lo suyo; la interfaz no sugiere acciones que el servidor rechazará.
- Funciona igual de bien en PC, tablet y celular.
