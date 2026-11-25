# Plataforma de transporte — Delivery Roadmap

**Fuente de diseño:** `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`  
**Repositorio objetivo:** `https://github.com/ARamosA0/Sistema_Facturacion.git`  
**Estado:** listo para revisión antes de construir.

**Política de pruebas:** seguir [`docs/testing/test-governance.md`](../testing/test-governance.md); tests existentes requieren aprobación explícita antes de cualquier modificación.

## Resultado y orden de entrega

El alcance se separa en planes que producen software verificable por sí solos, sin que la infraestructura bloquee la validación del flujo de ventas. El orden es obligatorio (las olas 1.5, 1.6 y 1.7 se agregaron el 2026-11-24, antes de la Ola 2):

| Ola | Plan | Entregable verificable | Depende de |
| --- | --- | --- | --- |
| 0 | [Fundación local](2026-11-05-foundation-local-development-implementation-plan.md) | Monolito Go + React + PostgreSQL levantados con Docker; acceso multiempresa y contratos API v1. | — |
| 1 | [Operación de transporte y ventas](2026-11-05-transport-sales-implementation-plan.md) | Un trabajador abre caja, vende cupos sin sobreventa y la cierra con reporte. | Ola 0 |
| 1.5 | [Cambios por rol](2026-11-24-roles-administration-implementation-plan.md) (completa) | El trabajador solo ve lo suyo y confirma los cierres con contraseña; el propietario administra trabajadores, conductores y días; el admin administra organizaciones y lee sus ventas tras identificarse. | Ola 1 |
| 1.6 | Mejora visual de las interfaces (completa, con la skill impeccable: [`DESIGN.md`](../../../DESIGN.md), [`PRODUCT.md`](../../../PRODUCT.md)) | Pantallas rediseñadas sin cambiar reglas ni contratos. | Ola 1.5 |
| 1.7 | [Reestructuración de la experiencia](2026-11-24-ux-restructure-plan.md) (completa) | Navegación, flujos y pantallas reordenados por tarea (vender sin salir de la pantalla, portada «Hoy», altas en panel) con los estilos de la 1.6. | Ola 1.6 |
| 2 | [Cobros, CPE y suscripciones](2026-11-05-integrations-fiscal-subscription-implementation-plan.md) | Pagos digitales conciliados, emisión CPE con failover y suscripción recurrente. | Olas 0–1; contratos comerciales de proveedores |
| 3 | [AWS, Terraform y entrega continua](2026-11-05-aws-terraform-cicd-implementation-plan.md) | Entornos reproducibles y despliegue automatizado de imágenes inmutables en AWS. | Ola 0; Olas 1–2 para el paso a producción |

No se iniciará un proveedor real de pago, PSE u OSE sin contrato, ambiente de certificación y credenciales. La Ola 2 implementa primero contratos, simuladores y la fábrica de adaptadores; añadir un proveedor será una extensión repetible y certificable, no un cambio en ventas o caja.

## Recomendación de ejecución

Ejecutar cada tarea con **Ponytail (nivel `full`)**: aplicar el cambio mínimo que cumpla el contrato y su prueba, reutilizar lo ya creado y evitar opciones, capas o dependencias que no estén justificadas por el alcance. Esta recomendación no permite omitir validaciones, controles de autorización, idempotencia, pruebas ni auditoría; esas garantías son parte del cambio mínimo aceptable en ventas, pagos, CPE e infraestructura.

## Módulos y límites de servicio

| Desarrollo local: módulo del monolito Go | Producción: contenedor/servicio | Responsabilidad |
| --- | --- | --- |
| `identity` | `identity-service` | usuarios, organizaciones, roles, puntos de venta, sesión y auditoría |
| `transport` | `transport-service` | rutas, salidas, tarifas, capacidad y cupos |
| `salescash` | `sales-cash-service` | cajas, ventas, arqueo y cierre |
| `passengerpayments` | `passenger-payments-service` | efectivo, órdenes Yape/Plin, webhooks y conciliación |
| `fiscal` | `fiscal-documents-service` | CPE, firma, PSE/OSE/SUNAT, CDR, notas de crédito y S3 |
| `reporting` | `reporting-service` | proyecciones y documentos de venta/cierre |
| `subscription` | `subscription-service` | planes, renovación y cobro de uso de la plataforma |
| `jobs` | `notifications-worker` | reintentos, PDFs, avisos y consumo de eventos |

En desarrollo son módulos internos con interfaces explícitas, una sola imagen `api` y una sola base PostgreSQL. En producción se generan imágenes por servicio; cada servicio posee su esquema PostgreSQL y no modifica tablas ajenas. S3, Secrets Manager y la cola son dependencias compartidas mediante permisos IAM mínimos, no una base de datos compartida.

## Hitos funcionales

1. **MVP interno:** propietario crea organización, agencia, trabajador, ruta y salida; el trabajador abre/cierra caja y vende efectivo.
2. **MVP comercial:** cupos transaccionales, reportes, recibos operativos y cobro Yape/Plin confirmado por webhook.
3. **MVP tributario:** CPE boleta/factura configurable, CDR y PDF/XML en S3, reintentos y conmutación segura entre proveedores.
4. **SaaS operable:** planes, suscripción recurrente, control de acceso por mora, auditoría, observabilidad, respaldos y despliegue AWS.

## Flujo de entrega continua

```text
pull request
  → formato + pruebas unitarias + integración Docker + análisis + Terraform plan
merge a main
  → imagen inmutable/SBOM/escaneo → ECR → migración compatible → ECS desarrollo
tag de versión aprobada
  → ECS staging + smoke/e2e + prueba de restauración planificada
aprobación de entorno producción
  → Terraform apply producción + migración → ECS rolling deploy con rollback
```

Desarrollo y staging se actualizan automáticamente. Producción usa el mismo pipeline y artefacto firmado, pero conserva una aprobación de entorno: un despliegue automático de software que factura y cobra sin control humano no es aceptable para la primera versión. ECS tendrá circuit breaker y rollback; las migraciones serán expansivas/compatibles antes de retirar columnas o contratos antiguos.

## Decisiones que bloquean solo la activación comercial

- Seleccionar, contratar y certificar al menos un proveedor Yape/Plin con webhook y un PSE/OSE o canal SUNAT aplicable; definir el orden de respaldo.
- Aprobar planes, precios, gracia, reintentos y restricción por mora de la suscripción.
- Aprobar política legal/contable de datos de pasajero, anulaciones, notas de crédito y retención de CPE.
- Proveer dominios, cuentas AWS por entorno, cuenta de GitHub y responsables de aprobación/operación.

Nada de lo anterior impide construir el núcleo ni sus pruebas con adaptadores simulados. Sí impide declarar productivos los cobros y CPE.
