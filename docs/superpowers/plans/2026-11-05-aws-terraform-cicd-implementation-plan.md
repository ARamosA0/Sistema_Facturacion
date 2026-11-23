# AWS, Terraform y entrega continua Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Repositorio objetivo:** `https://github.com/ARamosA0/Sistema_Facturacion.git`

**Goal:** Proveer entornos AWS repetibles con Terraform y desplegar versiones inmutables de frontend, servicios Go y workers mediante una tubería continua y reversible.

**Architecture:** Terraform separa el bootstrap de estado remoto de módulos reutilizables para red, datos, borde, cómputo, secretos y observabilidad. CloudFront sirve React desde S3; API Gateway HTTP enruta `/v1` a un ALB interno mediante VPC Link; servicios ECS/Fargate viven en subredes privadas y se comunican con Service Connect. RDS PostgreSQL administrado sustituye al PostgreSQL Docker local; documentos se conservan en S3 privado.

**Tech Stack:** Terraform 1.13, AWS provider 6.x, AWS ECS/Fargate, ECR, RDS PostgreSQL, S3, CloudFront, API Gateway HTTP, VPC Link, ALB, SQS, Secrets Manager, KMS, CloudWatch, IAM OIDC for GitHub Actions; GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-11-04-sistema-facturacion-transporte-design.md`

## Global Constraints

- Docker Compose y PostgreSQL en Docker son solo para desarrollo; producción usa contenedores Go/React y RDS PostgreSQL gestionado.
- API Gateway ofrece `/v1` versionado para web y futuras aplicaciones móviles; bases de datos y servicios no son públicos.
- Las imágenes se construyen una vez, se identifican por SHA inmutable y se promueven sin recompilar entre ambientes.
- Los secretos por servicio/organización se entregan desde Secrets Manager/IAM, nunca desde variables de GitHub ni Terraform state.
- Producción usa mínimo privilegio, cifrado en tránsito/reposo, logs/métricas/trazas, recuperación comprobada y despliegue reversible.
- Una migración debe ser compatible hacia atrás antes de un despliegue; no se ejecutan cambios destructivos automáticamente.

## Review Focus

- Un pull request no puede obtener credenciales permanentes ni ejecutar `apply`; se prueba en la tarea 1.
- Una tarea ECS o base RDS no recibe IP pública ni acepta tráfico fuera del grupo permitido; se prueba en la tarea 2.
- Una imagen distinta a la verificada en staging no puede llegar a producción; se prueba en la tarea 5.
- Un despliegue que falla health checks debe volver a la revisión ECS anterior; se prueba en la tarea 4.
- Una restauración de RDS/S3 debe crear recursos nuevos y verificar datos, no modificar la fuente; se prueba en la tarea 6.

---

## Estructura que quedará creada

| Ruta | Responsabilidad |
| --- | --- |
| `infra/terraform/bootstrap/` | bucket/versionado/cifrado de estado y roles OIDC iniciales |
| `infra/terraform/modules/{network,data,edge,registry,compute,security,observability}/` | componentes reutilizables con entradas/salidas explícitas |
| `infra/terraform/environments/{development,staging,production}/` | composición por cuenta/entorno y configuración remota |
| `infra/terraform/policies/` | políticas IAM y reglas de confianza versionadas |
| `backend/cmd/service/main.go` | punto de entrada parametrizado `SERVICE_NAME` para imagen de cada servicio de producción |
| `backend/internal/clients/` | clientes HTTP/evento entre límites de dominio extraídos |
| `.github/workflows/{ci,terraform,build-publish,deploy}.yml` | validación, plan, publicación y promoción |
| `docs/operations/{deployment,rollback,restore,incident}.md` | procedimientos ejecutables y responsables |

### Task 1: Bootstrap seguro de Terraform, cuentas y acceso CI por OIDC

**Files:**
- Create: `infra/terraform/bootstrap/{main.tf,variables.tf,outputs.tf,versions.tf,terraform.tfvars.example}`
- Create: `infra/terraform/policies/{github-oidc-trust.json,terraform-plan.json,terraform-apply.json}`
- Create: `infra/terraform/environments/{development,staging,production}/backend.hcl.example`
- Create: `.github/workflows/terraform.yml`, `docs/operations/terraform-access.md`
- Test: `infra/terraform/tests/bootstrap.tftest.hcl`, `.github/workflows/terraform.yml` policy assertions

**Interfaces:**
- Produces one encrypted, versioned S3 state bucket per AWS account and a separate state key per environment/component.
- Produces roles `github-terraform-plan-<env>` (read/plan only) and `github-terraform-apply-<env>` (scoped apply), trusted only by `repo:<org>/<repo>:environment:<env>` or approved branch/tag claims.
- Produces PR command `terraform -chdir=infra/terraform/environments/<env> plan -out=tfplan`; PR jobs never run `apply`.

- [ ] **Step 1: Write failing Terraform tests and workflow assertions for state and OIDC restrictions**

```hcl
run "state_bucket_is_versioned_and_encrypted" { assert { condition = aws_s3_bucket_versioning.state.versioning_configuration[0].status == "Enabled" error_message = "State must be versioned" } }
```

```yaml
# assert workflow permissions contain `id-token: write` and no AWS access key secret
```

- [ ] **Step 2: Run formatting, validation and test commands without cloud mutation**

Run: `terraform -chdir=infra/terraform/bootstrap init -backend=false && terraform -chdir=infra/terraform/bootstrap validate && terraform -chdir=infra/terraform/bootstrap test`  
Expected: FAIL because bootstrap resources, policies and tests do not exist.

- [ ] **Step 3: Implement isolated bootstrap and GitHub OIDC roles**

Bootstrap is the only component initially applied with an operator's short-lived administrative role; it creates no application resources. Enable bucket public-access block, KMS encryption and versioning. OIDC trust requires the exact GitHub repository plus an environment/branch/tag condition; roles have separated plan/apply policies. Record account IDs, region, repository and approvers as non-secret input variables, never hard-code them.

- [ ] **Step 4: Verify plans cannot mutate and apply trust is scoped**

Run: `terraform fmt -check -recursive infra/terraform && terraform -chdir=infra/terraform/bootstrap validate && terraform -chdir=infra/terraform/bootstrap test`  
Expected: PASS; an IAM policy simulation for an unapproved repository/environment is denied.

- [ ] **Step 5: Commit**

```bash
git add infra/terraform/bootstrap infra/terraform/policies infra/terraform/environments .github/workflows/terraform.yml docs/operations/terraform-access.md
git commit -m "infra: bootstrap remote Terraform state and GitHub OIDC"
```

### Task 2: Red privada, datos, documentos, secretos y observabilidad base

**Files:**
- Create: `infra/terraform/modules/network/{main.tf,variables.tf,outputs.tf}`
- Create: `infra/terraform/modules/data/{main.tf,variables.tf,outputs.tf}`
- Create: `infra/terraform/modules/security/{main.tf,variables.tf,outputs.tf}`
- Create: `infra/terraform/modules/observability/{main.tf,variables.tf,outputs.tf}`
- Create: `infra/terraform/environments/{development,staging,production}/{main.tf,variables.tf,outputs.tf,terraform.tfvars.example,versions.tf}`
- Test: `infra/terraform/tests/{network,data,security}.tftest.hcl`

**Interfaces:**
- Produces VPC with public ingress subnets and private application/data subnets in at least two AZs; ECS tasks and RDS receive no public address.
- Produces private, versioned, KMS-encrypted document bucket and RDS PostgreSQL endpoint reachable only from authorized task security groups.
- Produces Secrets Manager namespaces, SQS queues with DLQs, CloudWatch log groups/alarms and budget alert inputs.

- [ ] **Step 1: Write failing tests for subnet exposure, RDS encryption/backup and S3 public access**

```hcl
run "rds_is_private_and_protected" { assert { condition = aws_db_instance.postgres.publicly_accessible == false && aws_db_instance.postgres.deletion_protection error_message = "Production database must stay private and protected" } }
```

```hcl
run "documents_are_not_public" { assert { condition = aws_s3_bucket_public_access_block.documents.block_public_acls error_message = "Documents must not be public" } }
```

- [ ] **Step 2: Run module validation and tests**

Run: `terraform fmt -check -recursive infra/terraform && terraform -chdir=infra/terraform/environments/development init -backend=false && terraform -chdir=infra/terraform/environments/development validate && terraform -chdir=infra/terraform/environments/development test`  
Expected: FAIL because modules and environment composition do not exist.

- [ ] **Step 3: Implement data/security modules with per-environment settings**

Create NAT/VPC endpoints according to the egress design, private RDS subnet group/security group, KMS keys with rotation, RDS automated backups/PITR and deletion protection in production, plus least-privilege S3 prefixes for task roles. Create SQS queues/DLQs for CPE, PDF, notification and payment jobs. Store only secret placeholders in Terraform; an operator populates values after apply. The retention/lifecycle variables default to no destructive expiry until legal/accounting policy is approved.

- [ ] **Step 4: Verify rendered development and production plans**

Run: `for env in development staging production; do terraform -chdir=infra/terraform/environments/$env init -backend=false && terraform -chdir=infra/terraform/environments/$env validate; done`  
Expected: PASS; test plans contain no public RDS, public document bucket or embedded secret value.

- [ ] **Step 5: Commit**

```bash
git add infra/terraform/modules infra/terraform/environments infra/terraform/tests
git commit -m "infra: add private AWS data and network foundation"
```

### Task 3: Registro, borde y extracción ejecutable de servicios ECS

**Files:**
- Create: `infra/terraform/modules/{registry,edge,compute}/{main.tf,variables.tf,outputs.tf}`
- Create: `backend/cmd/service/main.go`, `backend/internal/clients/{transport.go,identity.go,payments.go,fiscal.go}`
- Modify: `backend/Dockerfile`, `backend/internal/contracts/events.go`, `api/openapi/v1.yaml`
- Test: `backend/cmd/service/main_test.go`, `backend/internal/clients/*_test.go`, `infra/terraform/tests/{edge,compute}.tftest.hcl`

**Interfaces:**
- Produces ECR repositories and image tags `<service>-<git-sha>` for `identity`, `transport`, `sales-cash`, `passenger-payments`, `fiscal-documents`, `reporting`, `subscription` and `jobs`.
- Produces `SERVICE_NAME` values matching those names; each command exposes only its bounded-context routes/consumers and owns one PostgreSQL schema.
- Produces CloudFront+private S3 for React, WAF-protected API Gateway HTTP `/v1/{proxy+}`, VPC Link to internal ALB, ECS/Fargate services and Service Connect aliases for private calls.

- [ ] **Step 1: Write failing service-boundary, route and Terraform tests**

```go
func TestServiceBinaryRejectsUnknownServiceName(t *testing.T) { /* configuration error */ }
func TestTransportClientUsesVersionedInternalContract(t *testing.T) { /* request path and correlation ID */ }
```

```hcl
run "api_gateway_has_private_alb_integration" { assert { condition = aws_apigatewayv2_integration.api.connection_type == "VPC_LINK" error_message = "API must not expose ECS directly" } }
```

- [ ] **Step 2: Run boundaries, image and Terraform tests**

Run: `cd backend && go test ./cmd/service ./internal/clients/... && docker build --target runtime --build-arg SERVICE_NAME=transport -t transport:test . && terraform -chdir=../infra/terraform/environments/development test`  
Expected: FAIL because service entrypoints, clients and infrastructure do not exist.

- [ ] **Step 3: Implement deployable bounded contexts and AWS edge/compute resources**

Refactor each domain to depend on versioned `internal/clients` interfaces or events rather than another domain's repository. `cmd/service` selects a domain router/worker by `SERVICE_NAME`; each image uses the same source commit but a distinct ECR tag and ECS task definition. Deploy private ECS tasks with health endpoints, task IAM roles, Service Connect and autoscaling. API Gateway uses VPC Link to the internal ALB; CloudFront provides the web app. Configure ECS rolling deployment circuit breaker with automatic rollback and CloudWatch alarm rollback.

- [ ] **Step 4: Verify service isolation and private edge path**

Run: `cd backend && go test ./cmd/service ./internal/clients/... && docker run --rm -e SERVICE_NAME=unknown transport:test && terraform -chdir=../infra/terraform/environments/development validate && terraform -chdir=../infra/terraform/environments/development test`  
Expected: tests PASS; the container exits nonzero for unknown service, while Terraform tests verify the API's private integration and task networking.

- [ ] **Step 5: Commit**

```bash
git add backend/cmd/service backend/internal/clients backend/Dockerfile api/openapi/v1.yaml infra/terraform/modules/registry infra/terraform/modules/edge infra/terraform/modules/compute infra/terraform/tests
git commit -m "infra: deploy bounded services behind private AWS API edge"
```

### Task 4: Calidad continua, construcción inmutable y publicación a ECR

**Files:**
- Create: `.github/workflows/{ci,build-publish}.yml`
- Create: `scripts/{verify-api-contracts,build-services,generate-sbom}.sh`
- Create: `docs/operations/image-promotion.md`
- Test: `.github/workflows/test/ci-workflow.test.yml`, `scripts/*_test.sh`

**Interfaces:**
- Produces CI on every pull request: format/lint, Go/React tests, Compose integration/e2e, OpenAPI compatibility, Docker build, SBOM/vulnerability scan, Terraform format/validate/test/plan.
- Produces on merge to `main`: digest-pinned ECR image manifest and a release metadata file containing commit SHA, image digest, migration version and OpenAPI version.

- [ ] **Step 1: Write failing scripts/tests for immutable tags and PR non-deployment**

```bash
test "$(./scripts/build-services.sh --dry-run --sha abc | jq -r '.tag')" = "identity-abc"
```

```yaml
# workflow test: pull_request has no environment and no terraform apply/deploy step
```

- [ ] **Step 2: Run scripts and local workflow validation**

Run: `shellcheck scripts/*.sh && ./scripts/build-services.sh --dry-run --sha testsha && actionlint .github/workflows/*.yml`  
Expected: FAIL until scripts/workflows are implemented.

- [ ] **Step 3: Implement CI and authenticated ECR publishing**

Pin action versions by commit digest, grant workflow `contents: read`, `id-token: write` and minimal package permissions, and assume AWS roles through OIDC. CI uses Compose for integrations and Playwright. Publishing accepts only a merged `main` SHA, produces an SBOM and scan result, pushes immutable tags/digests and writes provenance. A critical vulnerability, failed contract test or uncommitted migration stops promotion.

- [ ] **Step 4: Verify CI workflow behavior in a test repository/environment**

Run: `actionlint .github/workflows/*.yml && ./scripts/build-services.sh --dry-run --sha testsha`  
Expected: PASS; the generated manifest has one digest/tag per service and PR workflow contains no credential or deploy command.

- [ ] **Step 5: Commit**

```bash
git add .github/workflows scripts docs/operations/image-promotion.md
git commit -m "ci: validate and publish immutable service images"
```

### Task 5: Promoción continua, migraciones compatibles y reversión

**Files:**
- Create: `.github/workflows/deploy.yml`
- Create: `infra/terraform/modules/compute/migration-task.tf`
- Create: `scripts/{run-migrations,smoke-test,rollback-release}.sh`
- Create: `docs/operations/{deployment,rollback}.md`
- Test: `scripts/{run-migrations,smoke-test,rollback-release}_test.sh`, workflow environment-gate assertions

**Interfaces:**
- Produces automatic deployment of a verified `main` digest to `development`; a signed release tag promotes the identical digest to `staging`; production uses the identical digest after GitHub `production` environment approval.
- Produces ordered command `migration task → ECS service update → smoke test`; a migration cannot run twice and records its version.
- Produces rollback to the previous ECS task definition without applying a down migration.

- [ ] **Step 1: Write failing tests for promotion digest equality, migration order and rollback**

```bash
assert_release_uses_digest "$STAGING_DIGEST" "$PRODUCTION_DIGEST"
assert_migration_runs_before_ecs_update
```

- [ ] **Step 2: Run deployment script tests**

Run: `bash scripts/run-migrations_test.sh && bash scripts/smoke-test_test.sh && bash scripts/rollback-release_test.sh && actionlint .github/workflows/deploy.yml`  
Expected: FAIL because deployment orchestration does not exist.

- [ ] **Step 3: Implement environment promotion and safe database rollout**

The deploy workflow consumes release metadata, assumes only the matching environment OIDC role, runs `terraform plan` then approved `apply`, starts an ECS one-off migration task using the release digest, waits for its success, updates services and executes authenticated health/smoke checks. It enables ECS circuit-breaker/CloudWatch rollback. Production is protected by required reviewers and tags; no job reruns `go build` or replaces a tag. Rollback changes ECS task definition to last known healthy revision and blocks the release; it never runs destructive rollback SQL automatically.

- [ ] **Step 4: Exercise development deployment and controlled rollback**

Run: `./scripts/run-migrations.sh --env development --dry-run && ./scripts/smoke-test.sh --env development --dry-run && ./scripts/rollback-release.sh --env development --dry-run`  
Expected: PASS; output shows immutable digest, migration-before-service order and previous task definition target.

- [ ] **Step 5: Commit**

```bash
git add .github/workflows/deploy.yml infra/terraform/modules/compute scripts docs/operations/deployment.md docs/operations/rollback.md
git commit -m "cd: promote immutable releases with safe migrations and rollback"
```

### Task 6: Alarmas, recuperación y aceptación operativa de producción

**Files:**
- Create: `infra/terraform/modules/observability/alarms.tf`
- Create: `docs/operations/{restore,incident,backup-verification}.md`
- Create: `scripts/{verify-rds-restore,verify-document-restore}.sh`
- Test: `scripts/{verify-rds-restore,verify-document-restore}_test.sh`, `infra/terraform/tests/observability.tftest.hcl`

**Interfaces:**
- Produces alerts for failed ECS deployments, 5xx/API latency, failed CPE/payment jobs, DLQ depth, RDS storage/connections and subscription-payment failures.
- Produces scheduled evidence that RDS point-in-time recovery can restore to a new instance and S3 document versions can be read with authorized roles.
- Produces on-call runbooks with owner, severity, customer communication and audit steps.

- [ ] **Step 1: Write failing tests for alarms and non-destructive recovery commands**

```bash
assert_command_creates_restore_target_not_source
assert_alarm_exists fiscal_issue_failures
```

- [ ] **Step 2: Run recovery script and Terraform alarm tests in dry-run mode**

Run: `bash scripts/verify-rds-restore_test.sh && bash scripts/verify-document-restore_test.sh && terraform -chdir=infra/terraform/environments/production test`  
Expected: FAIL because alarms/runbooks/recovery scripts do not exist.

- [ ] **Step 3: Implement observability and documented recovery drills**

Emit structured logs with request/correlation/organization IDs but without PII/secret values. Terraform provisions metric alarms and sends them to the incident channel selected per environment. The RDS drill restores to a uniquely named isolated instance, validates schema/checksum with read-only credentials, records RTO/RPO, then requires explicit operator confirmation before cleanup. The document drill reads a selected version using a least-privilege role and records result without downloading customer documents to CI.

- [ ] **Step 4: Run an approved staging restore drill and production readiness review**

Run: `./scripts/verify-rds-restore.sh --env staging --dry-run && ./scripts/verify-document-restore.sh --env staging --dry-run && terraform -chdir=infra/terraform/environments/production test`  
Expected: PASS in dry-run; a separately approved staging execution creates a new restore target and produces evidence.

- [ ] **Step 5: Commit**

```bash
git add infra/terraform/modules/observability infra/terraform/tests docs/operations scripts
git commit -m "ops: add production observability and recovery drills"
```

## AWS implementation notes

- API Gateway HTTP supports a private HTTP proxy integration with an ALB through VPC Link; this is the selected public-to-private API boundary. [AWS documentation](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-develop-integrations-private.html)
- ECS Service Connect is the selected private service-to-service mechanism; it provides discovery and connectivity for ECS services, avoiding public service endpoints. [AWS documentation](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/interconnecting-services.html)
- ECS rolling services use deployment circuit breaker with rollback, and CloudWatch alarms may also trigger a rollback. [AWS documentation](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html)
- RDS supports point-in-time restoration to a new DB instance; recovery drills must verify that new target rather than touching the source. [AWS documentation](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_PIT.html)
- GitHub Actions access uses AWS OIDC with repository/branch/environment restrictions, not long-lived AWS keys. [AWS documentation](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_create_for-idp_oidc.html)
