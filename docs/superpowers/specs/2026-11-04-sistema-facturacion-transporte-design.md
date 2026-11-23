# Diseño: plataforma de facturación para transporte interprovincial

**Estado:** Propuesto  
**Fecha:** 2026-11-04  
**Ámbito:** primera versión comercial para empresas peruanas de transporte interprovincial.

## 1. Intención

Crear una plataforma web multiempresa para que empresas de transporte vendan pasajes, controlen sus operaciones de caja y emitan comprobantes electrónicos válidos ante SUNAT. La plataforma se cobrará mediante suscripciones recurrentes al propietario de cada organización.

El objetivo no es ser, inicialmente, un sistema de despacho ni de asignación de asientos. Es permitir que una empresa programe rutas y salidas con una capacidad máxima, venda cupos disponibles desde sus agencias y tenga una trazabilidad fiable de dinero, pagos electrónicos y comprobantes tributarios.

## 2. Usuarios y permisos

| Rol | Alcance |
| --- | --- |
| Propietario de organización | Acceso total a su organización: perfil y datos tributarios, puntos de venta, trabajadores, rutas, salidas, métodos/credenciales de cobro, historial de ventas, cajas, reportes, documentos, configuración de SUNAT y suscripción. |
| Trabajador | Está asignado exactamente a un punto de venta. Ve su perfil, abre/cierra sus sesiones de caja, registra ventas de ese punto y emite su reporte diario. No administra usuarios, organización, credenciales ni suscripción. |
| Admin (operador de plataforma) | Rol interno (`admin`), sin organización propia, con acceso de lectura y modificación a todas las organizaciones: soporte, configuración de planes, estado de suscripciones e incidencias. Toda acción de un admin sobre una organización queda en auditoría con el admin como actor y la organización afectada; no podrá alterar ventas ni documentos tributarios sin esa auditoría explícita. Solo se crea mediante un comando interno, nunca desde la API pública. |

Una organización puede tener muchos puntos de venta; cada trabajador pertenece a uno solo. Cada punto puede tener una o más cajas lógicas y credenciales de cobro propias.

## 3. Alcance funcional

### Incluido

1. **Identidad, organizaciones y acceso**
   - Inicio de sesión seguro, recuperación de acceso y control de sesión.
   - Alta de organización, propietario y datos tributarios necesarios para CPE.
   - Gestión de trabajadores, asignación única a punto de venta y autorización por rol.
   - Bitácora inmutable de acciones sensibles.

2. **Estructura de venta y operación de transporte**
   - Administración de puntos de venta y cajas.
   - Rutas con origen, destino y atributos operativos. Rutas y salidas son de toda la organización: cualquier agencia vende cualquier salida.
   - Salidas programadas con fecha/hora, vehículo o referencia operativa, tarifa y capacidad máxima.
   - Consulta de cupos disponibles y bloqueo transaccional para impedir sobreventas.
   - No habrá plano ni selección/reserva individual de asientos.

3. **Ventas y caja**
   - Una venta solo puede registrarse dentro de una sesión de caja abierta por un trabajador habilitado en su punto de venta.
   - Apertura con fecha/hora, trabajador, caja y monto inicial; registro de ventas y movimientos autorizados; cierre con arqueo, diferencias, reporte y documento de cierre.
   - Toda venta queda ligada a organización, punto de venta, caja, trabajador, salida, cantidad de pasajeros, medio de pago y estado.
   - Primera versión (decidido 2026-11-23): una caja lógica por punto de venta, con una sola sesión abierta operada por el trabajador que la abrió; la tarifa la fija el servidor desde la salida; los datos del pasajero se definen junto con boleta/factura (Ola 2).
   - Día operativo por punto de venta (decidido 2026-11-23): los trabajadores lo abren a mano y lo cierran con el **cierre Z**, sin hora de corte. Cada turno cierra su caja con un **cierre X**. Toda caja abierta antes del Z pertenece a ese día, aunque sea después de medianoche; sin día abierto no se abre caja y no se abre otro día hasta hacer el Z. Detalle: `2026-11-23-cierre-x-z-dia-operativo-design.md`.
   - Cobro de pasajes únicamente por efectivo o Yape/Plin.

4. **Cobro de pasajes**
   - Efectivo registrado manualmente, con impacto inmediato en la sesión de caja.
   - Yape/Plin confirmado automáticamente por QR/enlace y notificación segura del proveedor; una venta no se confirma únicamente por una captura o declaración manual.
   - Cada organización configura sus propias credenciales de comercio. La plataforma no recibe ni custodia el dinero de los pasajes.
   - Conciliación, idempotencia y registro de intentos/notificaciones de pago.

5. **Facturación electrónica y documentos**
   - El propietario configura, por organización y punto de venta cuando corresponda, si una venta debe emitir CPE. En una venta configurada para emitirlo, el trabajador elige boleta o factura y el sistema exige los datos tributarios que correspondan al tipo elegido.
   - Emisión de boleta y factura electrónicas válidas ante SUNAT, con XML firmado, representación PDF, envío, CDR, estado y trazabilidad.
   - Fábrica de adaptadores para uno o varios PSE/OSE. La configuración define el orden de proveedores habilitados y, si el proveedor actual falla, el orquestador intenta el siguiente sin cambiar la identidad ni la numeración del comprobante.
   - Notas de crédito y manejo de rechazos/reintentos serán parte del alcance de CPE, pues son necesarios para corregir comprobantes ya emitidos.
   - Almacenamiento en S3 de XML, CDR, PDF de comprobantes y documentos de cierre de caja.

6. **Reportes**
   - Reporte diario por trabajador y por caja. El "día" es el día operativo (de la apertura al cierre Z), no la fecha de calendario; el Z tiene su propio PDF.
   - Consolidado de ventas, medios de pago, cupos vendidos, efectivo esperado/declarado y diferencias por punto de venta, ruta y salida.
   - Histórico de comprobantes, pagos y cierres para el propietario.

7. **Suscripciones de la plataforma**
   - Catálogo de planes configurado por la plataforma.
   - El propietario ve y gestiona exclusivamente la suscripción de su organización.
   - Cobro recurrente automático de la aplicación mediante PayPal, tarjetas y un proveedor compatible con Yape/Plin.
   - Facturas/recibos de suscripción, eventos de renovación, reintentos y estado de acceso.

### Fuera de alcance de la primera versión

- Selección o reserva de asientos concretos.
- Venta pública al pasajero, aplicación móvil de pasajero y check-in/embarque.
- Despacho de flota, GPS, mantenimiento de vehículos y nómina.
- Contabilidad completa, liquidación bancaria o custodia de fondos de las empresas.
- Desarrollo de un PSE/OSE propio o certificación de la plataforma como tal.

## 4. Reglas de negocio críticas

- La capacidad disponible de una salida se calcula con ventas confirmadas y no puede quedar por debajo de cero.
- Una operación de venta debe reservar/confirmar el cupo de forma atómica para evitar sobreventas concurrentes.
- No se puede iniciar una venta, recibir efectivo ni emitir su comprobante comercial desde una caja cerrada.
- El pago Yape/Plin se considera confirmado solo tras validación verificable del proveedor y con importe/moneda/identificador esperados.
- Un CPE se marca como tributariamente válido solo cuando el canal de emisión devuelve el estado de aceptación aplicable. Los archivos y respuestas nunca se sustituyen ni se borran; las correcciones se realizan mediante el documento tributario correspondiente.
- Antes de enviar un CPE se reserva su serie/número y se crea una clave de idempotencia. Ante un error se consulta primero el estado en el proveedor que recibió la solicitud y solo se intenta el siguiente proveedor cuando no existe evidencia de aceptación. Así se evita duplicar un CPE al conmutar de proveedor.
- Si todos los proveedores tributarios configurados están indisponibles, la venta permanece confirmada y el CPE queda en estado `pendiente_de_emision`, visible en caja y reportes, para ser reintentado de forma asíncrona. Nunca se presentará al usuario como CPE válido hasta recibir su aceptación. Esta es una decisión operativa del diseño para no detener las agencias por una caída externa.
- El trabajador solo puede abrir y operar cajas de su punto de venta asignado.
- Las acciones de cierre, anulaciones, configuración de credenciales y cambios tributarios requieren auditoría con actor, fecha, origen y antes/después.

## 5. Alternativas evaluadas y decisión

| Alternativa | Ventaja | Coste/riesgo | Decisión |
| --- | --- | --- | --- |
| Monolito para desarrollo y producción | Menor operación inicial. | Escala y despliegues acoplados; contradice el objetivo explícito de producción desacoplada. | Descartada para producción. |
| Microservicios completos desde el desarrollo local | Replica producción desde el día uno. | Iteración lenta, dependencias locales excesivas y alto coste operativo prematuro. | Descartada. |
| **Monolito modular en desarrollo y servicios independientes en producción** | Desarrollo rápido con reglas centralizadas; producción escalable y preparada para apps móviles. | Exige contratos, eventos y pruebas de integración disciplinadas desde el inicio. | **Seleccionada.** |

Durante desarrollo se ejecutará un backend Go monolítico, organizado por módulos y con contratos internos equivalentes a sus futuras APIs/eventos. En producción, cada límite de dominio se entregará como imagen de contenedor independiente sin cambiar las reglas de negocio.

## 6. Módulos de desarrollo y servicios de producción

| Módulo en desarrollo | Servicio de producción | Responsabilidad y datos propietarios |
| --- | --- | --- |
| Identidad y tenancy | `identity-service` | Usuarios, sesiones, roles, organizaciones, puntos de venta, asignaciones y auditoría de identidad. |
| Operación de transporte | `transport-service` | Rutas, salidas, tarifas, capacidad y cupos. |
| Ventas y caja | `sales-cash-service` | Sesiones de caja, ventas, movimientos, arqueos, cierres y numeración operativa. |
| Cobros de pasajes | `passenger-payments-service` | Credenciales cifradas por organización/punto, órdenes de cobro, QR/enlaces, webhooks e intentos de conciliación. |
| Comprobantes electrónicos | `fiscal-documents-service` | Datos fiscales inmutables, XML, firma, fábrica de adaptadores PSE/OSE, política de conmutación, CDR, notas de crédito y estado de emisión. |
| Reportes y documentos | `reporting-service` | Proyecciones de lectura, reportes de caja/ventas y generación de PDFs operativos; S3 almacena los artefactos. |
| Suscripción y cobro de plataforma | `subscription-service` | Planes, suscripciones, mandatos/tokens del proveedor, renovaciones, reintentos y restricciones de acceso. |
| Notificaciones y tareas | `notifications-worker` | Entrega de correos/notificaciones y procesos asíncronos; consume eventos, no aplica reglas de venta. |

Los servicios intercambian eventos de dominio de forma asíncrona cuando no hace falta una respuesta inmediata: `sale_confirmed`, `cash_session_closed`, `payment_confirmed`, `cpe_accepted`, `subscription_renewed` y `subscription_past_due`. Las operaciones críticas de venta usarán APIs síncronas bien definidas entre ventas, transporte y pagos, con claves de idempotencia y trazas de correlación.

## 7. Arquitectura de datos e integración

- **PostgreSQL:** fuente transaccional principal. En producción, cada servicio tendrá su propio esquema/base y sus propias migraciones; ningún servicio modificará tablas de otro. Los reportes consumen proyecciones, no consultas cruzadas de tablas operativas.
- **S3:** bucket privado por entorno, prefijos por organización/documento, cifrado, versionado, ciclo de retención y enlaces firmados de duración limitada.
- **Secretos:** credenciales de PSE/OSE y cobros por organización cifradas y administradas mediante un gestor de secretos; nunca se exponen al frontend ni se registran.
- **Eventos y trabajos:** cola durable para reintentos de CPE, generación de PDF, notificaciones y procesamiento de webhooks. Una cola de errores conserva los mensajes que excedan la política de reintentos.
- **Integraciones externas:** adaptadores para PSE/OSE, proveedor de cobro de pasajes por organización y proveedor de suscripciones de la plataforma. El orquestador fiscal aplica una política ordenada de failover, consulta de estado antes de reintentar y una clave de idempotencia común a todos los adaptadores. Todos validan firmas de webhook, aplican idempotencia y guardan evidencias de la respuesta.

## 8. Despliegue

### Desarrollo local

Docker Compose ejecuta:

- frontend React;
- backend Go como monolito modular;
- PostgreSQL;
- emuladores o adaptadores de prueba para S3, pagos y SUNAT/PSE-OSE.

El repositorio incluirá imágenes reproducibles, variables de entorno de ejemplo sin secretos y migraciones. El frontend no accede directamente a PostgreSQL ni a las credenciales de cobro.

### Producción en AWS

1. **Borde público:** DNS, certificado TLS, WAF y API Gateway como entrada de API versionada (`/v1`), preparada para web y aplicaciones móviles. El frontend se distribuye como artefactos estáticos mediante CDN.
2. **Cómputo:** imágenes construidas en CI, escaneadas y publicadas en ECR. Los servicios Go y workers se ejecutan como contenedores independientes en ECS/Fargate, dentro de subredes privadas y con escalado por carga/colas.
3. **Red:** VPC con subredes públicas solo para componentes de entrada y privadas para servicios/datos; grupos de seguridad de mínimo privilegio; endpoints privados cuando corresponda.
4. **Datos:** PostgreSQL administrado en subredes privadas, copias de seguridad, recuperación puntual, cifrado y alta disponibilidad apropiada al nivel de servicio contratado. S3 privado para documentos. Este diseño recomienda RDS PostgreSQL para datos de producción, aun cuando PostgreSQL se ejecute en Docker durante desarrollo, por la durabilidad y recuperación necesarias para ventas y CPE.
5. **Asincronía y secretos:** cola gestionada para trabajos/eventos; gestor de secretos para claves por servicio y por organización; roles IAM mínimos por tarea.
6. **Observabilidad:** logs estructurados centralizados, métricas de aplicación y negocio, alertas de fallos de cobro/CPE/colas, trazas distribuidas y auditoría de accesos a S3 y secretos.
7. **CI/CD:** validaciones (pruebas, análisis estático, vulnerabilidades y migraciones), promoción por entorno, despliegues graduales con reversión y migraciones compatibles hacia atrás.

### Decisión pendiente de infraestructura

La solicitud original exige que frontend, backend y PostgreSQL estén en Docker. En desarrollo se cumplirá literalmente. En producción, la recomendación es contenerizar los servicios de aplicación y usar PostgreSQL gestionado (RDS), pues ejecutar la base de datos dentro de un contenedor de aplicación complica copias consistentes, recuperación y alta disponibilidad. Si el requisito de Docker también es estricto en producción, se deberá aceptar explícitamente la operación de PostgreSQL en una instancia dedicada con volúmenes persistentes y un plan de respaldo/restauración; no se recomienda Fargate para esa base de datos crítica.

## 9. Seguridad, continuidad y cumplimiento

- Contraseñas con hash fuerte, sesiones seguras, MFA opcional para propietarios y revocación de sesiones.
- Aislamiento estricto por `organization_id` validado en cada solicitud y prueba de autorización.
- Cifrado en tránsito y en reposo; minimización de PII; retención y acceso a documentos según obligaciones tributarias que se validarán con asesoría contable/legal.
- Respaldos probados y plan de restauración de PostgreSQL/S3; operación degradada definida para indisponibilidad de proveedor de pago o SUNAT/PSE-OSE.
- No almacenar datos completos de tarjetas: el proveedor de suscripción tokeniza el medio de pago y la plataforma conserva solo referencias no sensibles.

## 10. Decisiones aún necesarias antes de construir

1. Planes, precios, período de gracia y comportamiento de una organización con suscripción vencida.
2. Proveedor(es) comerciales de PSE/OSE y de pagos que entreguen API/webhooks para Yape/Plin; se evaluarán por cobertura, costo, ambiente de pruebas, firma de webhooks y soporte de cobros recurrentes.
3. Política de anulación/devolución de pasajes y su relación con cupos, caja y notas de crédito SUNAT.
4. Datos mínimos del pasajero y reglas para emitir boleta frente a factura (documento, razón social, correo de entrega, etc.).
5. Si PostgreSQL debe estar obligatoriamente dentro de Docker también en AWS, pese a la recomendación de RDS.
6. Requisitos de disponibilidad, volumen estimado de ventas/concurrencia, retención documental y presupuesto AWS, para dimensionar la infraestructura.

## 11. Criterios de éxito de la primera versión

- Un trabajador puede abrir su caja, vender cupos de una salida sin exceder la capacidad, cobrar por efectivo o pago digital confirmado y cerrar con un reporte consistente.
- El propietario puede administrar su organización, trabajadores, agencias, rutas, salidas, cobros, historial y suscripción sin acceder a datos de otra empresa.
- Los comprobantes emitidos mantienen evidencia de su ciclo y se conservan de forma segura.
- Una aplicación móvil futura puede consumir la misma API versionada sin acceso directo a servicios internos ni a la base de datos.
