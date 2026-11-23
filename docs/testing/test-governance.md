# Política de pruebas

**Ámbito:** backend Go, frontend React/TypeScript e infraestructura y despliegue (Terraform, Docker y CI/CD).  
**Regla principal:** una prueba existente no se modifica automáticamente para hacer pasar código nuevo. Cualquier cambio a un test requiere autorización explícita del usuario antes de editarlo.

## Reglas obligatorias

1. Para cada comportamiento nuevo o corrección, aplicar la skill `test-driven-development`: escribir primero una prueba que exprese el comportamiento esperado, ejecutarla y comprobar que falla por la razón esperada; después escribir el cambio mínimo de producción, volver a ejecutarla y finalmente correr la suite relevante completa.
2. Las pruebas existentes son el contrato aprobado del comportamiento actual. Si una prueba falla después de un cambio, corregir el código de producción para satisfacerla.
3. No editar, borrar, deshabilitar, saltar, debilitar ni reemplazar una prueba existente para acomodar la implementación. Esto incluye cambiar aserciones, valores esperados, fixtures, snapshots, umbrales de cobertura, configuración de runner o filtros de CI.
4. Si el requisito del producto hace necesario cambiar un test existente, detener el trabajo que depende de ese cambio y consultar al usuario antes de cualquier edición. La consulta debe indicar el archivo y test afectados, el fallo observado, el comportamiento previo, el comportamiento solicitado y el cambio propuesto. Esperar aprobación expresa; el silencio no es aprobación.
5. Con aprobación, modificar solo las pruebas autorizadas y conservar el historial de la decisión en el commit o PR. No extender la aprobación a otros tests o archivos.
6. Si una prueba parece incorrecta, primero verificar si el código incumple el contrato. Si continúa siendo necesario corregir el test, presentar evidencia y pedir aprobación; no resolverlo cambiando el test por iniciativa propia.

## Alcance por capa

| Área | Pruebas que se conservan como contrato | Ejemplos de ejecución |
| --- | --- | --- |
| Backend Go | unitarias, integración PostgreSQL, autorización multiempresa, concurrencia de cupos, idempotencia, webhooks y fábrica/failover fiscal | `go test ./...`; integración con los servicios locales requeridos |
| Frontend React | unitarias de componentes/validación, cliente API, permisos por rol y recorridos de usuario | `pnpm test --run`; Playwright E2E definido por el proyecto |
| Despliegue | tests de módulos y planes Terraform, verificaciones de políticas IAM, pruebas de workflow, smoke tests, rollback y simulacros de restauración | `terraform fmt -check`, `terraform validate`, `terraform test`, validación de workflows y scripts de despliegue |

Los nombres exactos de comandos se ajustan al tooling finalmente instalado; no se debe modificar una prueba existente para ocultar una incompatibilidad del comando.

## Flujo de trabajo de implementación

```text
Requisito
  → identificar las pruebas y contratos afectados
  → escribir una prueba nueva o reutilizar las existentes sin cambiarlas
  → ejecutar y observar el fallo esperado
  → implementar el cambio mínimo en producción
  → ejecutar la prueba objetivo y la suite del área
  → si un test existente necesita cambiar: detenerse y pedir aprobación antes de editar
```

Al reportar resultados, nombrar las pruebas ejecutadas y cualquier fallo. No declarar una suite verde si se omitieron pruebas fallidas. Una excepción autorizada debe indicar qué test fue cambiado y qué aprobación permitió el cambio.

## Cambios de contrato

Una modificación intencional de comportamiento puede requerir actualizar pruebas existentes. El cambio solo se realiza tras la autorización descrita arriba, junto con la actualización correspondiente del requisito o especificación. Mantener la prueba anterior fallando o borrarla no cuenta como autorización.

Esta política no impide añadir tests nuevos. Los tests nuevos también deben escribirse antes del código nuevo y demostrar el comportamiento del usuario o una propiedad relevante, en vez de limitarse a verificar detalles internos o llamadas a mocks.
