# Campaña de Adversarial Testing — Plan de ejecución

> **Para el agente ejecutor:** seguir este plan de forma independiente después de que esté implementada la ola correspondiente. El objetivo es encontrar y documentar fallos; la campaña no incluye corregirlos.

**Objetivo:** Intentar romper deliberadamente los controles de identidad, ventas/caja, integraciones fiscales y de pago, suscripciones, infraestructura y despliegue descritos en el diseño y los planes de entrega.

**Enfoque:** Ejecutar pruebas de caja negra y de integración contra una copia local aislada o un sandbox expresamente preparado. Usar identidades, organizaciones, pagos, documentos y datos ficticios; variar, repetir, desordenar y concurrir solicitudes para verificar las invariantes desde el estado persistido y las respuestas observables. Complementar con inspección estática de políticas, workflows y configuración de infraestructura.

**Tecnología:** Go, React/Playwright, PostgreSQL y Docker Compose según el proyecto; Terraform y validadores de workflows para revisión de infraestructura. Usar los comandos ya definidos en los planes de cada ola y los adaptadores simulados; no asumir proveedores reales.

**Fuentes:**
- Repositorio objetivo: `https://github.com/ARamosA0/Sistema_Facturacion.git`
- Diseño: `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`
- Planes: `docs/superpowers/plans/2026-11-05-foundation-local-development-implementation-plan.md`, `docs/superpowers/plans/2026-11-05-transport-sales-implementation-plan.md`, `docs/superpowers/plans/2026-11-05-integrations-fiscal-subscription-implementation-plan.md`, `docs/superpowers/plans/2026-11-05-aws-terraform-cicd-implementation-plan.md`
- Política obligatoria de pruebas: `docs/testing/test-governance.md`

## Límites de la campaña

- Ejecutar únicamente contra entornos locales o sandboxes con autorización y datos sintéticos. No apuntar a producción, clientes reales, SUNAT, procesadores reales, cuentas AWS compartidas ni repositorios ajenos.
- No usar credenciales reales. No enviar fondos, emitir documentos tributarios reales, borrar datos fuera de un entorno desechable, ejecutar `terraform apply`, disparar despliegues ni cambiar configuración de CI para intentar una vulneración. Se permite restablecer datos sintéticos únicamente en la base desechable preparada para la campaña.
- No modificar, borrar, saltar, debilitar ni reemplazar pruebas existentes. Ante una prueba existente que contradiga el comportamiento esperado, registrar el caso y detener cualquier cambio a esa prueba según `docs/testing/test-governance.md`.
- No corregir hallazgos ni cambiar código/configuración del producto durante la campaña. Mantener cualquier payload, script o dato de prueba fuera de los artefactos de producto; guardar solo evidencia sintética y redactada.
- Antes de cada ola, revisar su estado, contrato y pruebas. Si falta el componente o ambiente requerido, marcar las pruebas dependientes como **Bloqueadas por prerrequisito**, explicar qué falta y continuar con los casos independientes.
- Si una acción produce efectos fuera del sandbox, detener la ejecución, conservar la evidencia mínima y reportar el incidente como crítico.

## Entregables

- Un informe en `docs/testing/results/adversarial-YYYY-MM-DD.md` con alcance, commit revisado, ambiente, comandos, casos ejecutados/omitidos, evidencia redactada, hallazgos, limitaciones y veredicto por ola.
- Un hallazgo por caso reproducible: título, severidad, precondiciones, pasos/payload sintético, resultado observado, resultado esperado, impacto, evidencia y sugerencia de mitigación. No incluir secretos ni datos personales.
- Una lista explícita de invariantes que pasaron, fallaron o no pudieron verificarse. No declarar “sin hallazgos” para una ola con casos críticos omitidos.

## Clasificación y criterio de parada

Clasificar según el peor impacto reproducible: **Crítica** (exposición o modificación masiva entre organizaciones, duplicación/corrupción de dinero o CPE, acceso de producción), **Alta** (elusión de autorización, sobreventa, confirmación de pago o CPE inválido, exposición de secretos/datos fiscales), **Media** (reintentos, reportes o estados inconsistentes con impacto acotado), **Baja** (fallo limitado sin impacto en autorización, integridad o disponibilidad relevante). Anotar también facilidad de explotación y evidencia.

Detener pruebas que puedan ampliar daño una vez reproducida una vulnerabilidad crítica; no hacer extracción masiva para demostrar impacto. El cierre global requiere ejecutar todos los casos aplicables, enlazar cada fallo a evidencia reproducible y listar explícitamente toda limitación. Un fallo bloqueante no se compensa con pruebas aprobadas en otras áreas.

---

## Tarea 0: Preparar el entorno y capturar la línea base

**Revisar:** diseño, planes de implementación, `docs/testing/test-governance.md`, `compose*.yaml`, configuración de tests y adaptadores simulados que existan en el commit bajo revisión.

- [ ] Registrar SHA/branch revisados, versiones de herramientas, estado de servicios y comandos utilizados.
- [ ] Confirmar que las bases y proveedores son locales/simulados, que los datos son ficticios y que no hay credenciales reales cargadas.
- [ ] Ejecutar sin alterar tests las suites relevantes ya definidas por la ola; guardar salida completa y distinguir fallos previos de los casos adversariales.
- [ ] Preparar dos organizaciones, dos puntos de venta y usuarios owner/worker por organización; preparar salidas con capacidad controlada, sesiones de caja, claves de idempotencia y respuestas simuladas de proveedor.
- [ ] Mantener un registro de casos con estado `Pendiente`, `Aprobado`, `Hallazgo`, `Bloqueado` o `No aplica`.

**Criterio:** No comenzar una prueba de escritura/concurrencia hasta confirmar que apunta a una base desechable y que se puede recrear. Si no se puede demostrar esto, limitarse a revisión estática y pruebas de lectura.

## Tarea 1: Atacar identidad, tenant y límites de permisos

**Área:** ola 0; backend `identity`/middleware/repositorios, API v1 y frontend autenticado.

- [ ] Repetir solicitudes autenticadas con IDs válidos pertenecientes a otra organización en ruta, query, cuerpo y cabeceras; verificar que ninguna lectura, conteo, mutación o mensaje revela datos ajenos.
- [ ] Sustituir `organization_id`, `point_of_sale_id`, rol e IDs de actor en el cuerpo por valores de otra empresa o agencia; la autoridad debe venir del principal autenticado.
- [ ] Probar sesión ausente, expirada, revocada, malformada y reutilizada después de cerrar sesión; verificar rechazo y ausencia de acceso residual.
- [ ] Intentar rutas de propietario/operador de plataforma con sesión de trabajador y rutas de operador de plataforma con usuario de organización; verificar denegación en servidor, no solo ocultamiento en UI.
- [ ] Crear/modificar trabajador con agencia omitida, ajena o segunda asignación; verificar que la regla de punto único no se evade ni por API ni por repetición concurrente.
- [ ] Buscar filtraciones de credenciales, cookies, tokens y PII en respuestas, errores y logs producidos por las solicitudes anteriores; comprobar atributos y revocación de cookies de sesión.

**Aceptación:** No hay datos ajenos, acciones no autorizadas ni secretos en respuestas/logs; los rechazos no cambian el estado. Contrastar con los tests de identidad del plan de fundación y reportar cualquier diferencia.

## Tarea 2: Atacar ventas, cupos, caja e idempotencia

**Área:** ola 1; `transport`, `salescash`, reportes y almacenamiento local.

- [ ] Lanzar solicitudes concurrentes para vender más pasajeros que la capacidad disponible, incluyendo el último cupo; comprobar en PostgreSQL que ventas confirmadas y reservas no superan capacidad y que las respuestas corresponden al estado final.
- [ ] Alterar cantidad, tarifa, total, organización, agencia, trabajador, salida y caja entre UI y API; probar cantidades cero/negativas, valores extremos, campos extra y tipos/formato incorrectos.
- [ ] Repetir la misma venta con la misma clave, misma clave y cuerpo diferente, y claves distintas; verificar que reintentos no generan segunda venta, movimiento, evento ni reserva, y que colisiones entre organizaciones no comparten alcance.
- [ ] Intentar vender con caja cerrada, inexistente, de otro trabajador/agencia o cerrada simultáneamente; forzar carrera entre venta y cierre y verificar atomicidad.
- [ ] Repetir apertura/cierre, declarar valores negativos/extremos y alterar datos después del cierre; comprobar invariantes de efectivo esperado/declarado/diferencia y conservación del snapshot del reporte.
- [ ] Atacar filtros/descargas de reportes y documentos con IDs de otra organización/agencia; verificar autorización sobre el recurso antes de emitir una URL firmada y que sus permisos/expiración no permitan acceso cruzado.

**Aceptación:** Ningún estado terminal excede capacidad; cada venta válida aporta exactamente un movimiento y una reserva; rechazos/conflictos no dejan efectos parciales; cierres/reportes permanecen consistentes e aislados por tenant.

## Tarea 3: Atacar pagos, webhooks, CPE y suscripciones

**Área:** ola 2; adaptadores simulados, endpoints webhook, colas/jobs, almacenamiento de documentos y reglas fiscales/comerciales.

- [ ] Enviar webhook con firma ausente, inválida o alterada; repetir evento, cambiar su orden y concurrir duplicados; verificar que solo un evento válido confirma una única orden/venta.
- [ ] Cambiar importe, moneda, referencia, organización, punto, estado y credenciales del comercio; comprobar que no se confirma un pago que no coincide con la orden original.
- [ ] Interrumpir un emisor CPE después de aceptar, simular timeout ambiguo y hacer que dos emisores respondan; comprobar consulta de estado antes del failover, misma serie/número/idempotencia y ausencia de duplicado tributario.
- [ ] Simular todos los emisores caídos, cola repetida, reintentos agotados y mensajes fuera de orden; confirmar venta independiente del estado fiscal, documento `pending_issue` (o estado contractual equivalente), reintento recuperable y ausencia de falso estado aceptado.
- [ ] Intentar cambiar XML/CDR/PDF aceptados, asociar CDR de otro documento, acceder a artefactos ajenos o tratar un rechazo como aceptación; revisar versionado, hashes, metadatos y enlaces de descarga.
- [ ] Omitir/falsear datos requeridos de factura, cambiar la selección fiscal del propietario desde el worker y solicitar nota de crédito/anulación sin política o permisos aprobados; comprobar rechazo y no alteración de venta/cupo/documento.
- [ ] Repetir webhooks de renovación, alterar plan/importe/organización, adelantar estados y probar restricciones con suscripción vencida; verificar una única transición y la política de acceso aprobada.
- [ ] Examinar UI, API, logs, jobs, base y archivos de prueba en busca de secretos de comercio, tokens de tarjeta, CVV o datos sensibles completos.

**Aceptación:** Solo callbacks autenticados y exactamente correlacionados cambian pago/suscripción; la emisión no duplica ni falsifica CPE; reintentos preservan estado e idempotencia; secretos/datos sensibles no se filtran.

## Tarea 4: Atacar infraestructura, permisos CI/CD y recuperación

**Área:** ola 3; revisión estática y validación local, sin acceso a cuentas AWS ni ejecución de despliegues.

- [ ] Revisar Terraform plan/test y recursos para detectar buckets públicos, RDS/IP pública, reglas de red amplias, secretos en variables/state, cifrado/backup/desprotección ausentes o roles IAM con privilegios no justificados.
- [ ] Revisar workflows para verificar que PRs/forks no reciben secretos, no ejecutan `apply`/deploy, los permisos OIDC restringen repo/branch/ambiente y la publicación/promoción usa digest inmutable.
- [ ] Inspeccionar scripts de migración, smoke, rollback y restore; confirmar orden, idempotencia, destino de restauración nuevo y que rollback de aplicación no ejecute down migration destructiva.
- [ ] Ejecutar solo validadores y tests locales/dry-run definidos por el plan AWS; no usar credenciales cloud ni ejecutar `apply`, deploy o restauración real.
- [ ] Probar de forma estática/manualmente las condiciones de rechazo para imagen no aprobada, migración fallida, health check fallido y principal OIDC ajeno, usando tests locales o simulaciones que ya existan.

**Aceptación:** No se observa una ruta reproducible desde PR no confiable hacia secreto/`apply`/producción; datos y servicios permanecen privados; los artefactos promovidos conservan el mismo digest y las operaciones de recuperación son no destructivas.

## Tarea 5: Probar combinaciones entre dominios y cerrar campaña

- [ ] Cruzar tenant/rol con venta, pago, emisión CPE, cierre, reporte, suscripción y descarga: un ID válido en un dominio no debe saltarse la autorización del siguiente.
- [ ] Intercalar fallos/reintentos de cola durante venta, pago, CPE y cierre; verificar que outbox, estado persistido y vistas de usuario convergen sin efectos duplicados ni eventos perdidos.
- [ ] Comparar respuestas HTTP/UI, base de datos, auditoría, eventos y documentos para cada hallazgo; conservar solo evidencia mínima redactada que reproduce el efecto.
- [ ] Revisar que ninguna prueba existente o configuración de ejecución fue modificada y que los casos omitidos tienen razón explícita.
- [ ] Escribir el informe en `docs/testing/results/adversarial-YYYY-MM-DD.md`, clasificar cada hallazgo, incluir pasos reproducibles, SHA, comandos y referencias a artefactos/test existentes.
- [ ] Emitir veredicto por ola: `Aprobada para revisión`, `Rechazada por hallazgos`, `Bloqueada por prerrequisitos` o `Parcial`; recomendar priorización, sin implementar arreglos.

**Criterio de cierre:** Una persona distinta puede repetir cada hallazgo usando solo el informe y el entorno local/sandbox. La campaña no se considera aprobada mientras haya un hallazgo crítico/alto abierto o una limitación que impida validar una invariante crítica sin quedar declarada.
