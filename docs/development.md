# Desarrollo Local

## Requisitos

- Docker Compose v2 con Docker Engine en Linux o Docker Desktop con contenedores Linux en Windows.
- Go 1.27 o superior para ejecutar el backend fuera de Docker.
- Node.js 22 o superior para ejecutar el frontend fuera de Docker.
- Opcional: Graphify Go 0.8.1 para consultar el grafo desde OpenCode.

## Graphify

El proyecto usa `github.com/dobbo-ca/graphify-go` como herramienta de analisis y
servidor MCP. En Windows, su compilacion requiere Go con cgo y un compilador C
compatible, por ejemplo MinGW/UCRT.

```powershell
$env:CGO_ENABLED = "1"
$env:CC = "C:\msys64\ucrt64\bin\gcc.exe"
$env:GOBIN = "$HOME\.local\bin"
New-Item -ItemType Directory -Force $env:GOBIN | Out-Null
go install github.com/dobbo-ca/graphify-go/cmd/graphify@v0.8.1
Copy-Item "$env:GOBIN\graphify.exe" "$env:GOBIN\graphify-go.exe"
graphify-go build . --no-cluster
graphify-go validate
```

OpenCode registra `graphify-go serve` en `.opencode/opencode.json`. El grafo y el
reporte se mantienen en `graphify-out/`.

Antes de un cambio arquitectonico se deben consultar `query`, `explain` o `path`.
Despues de un cambio se ejecutan `graphify-go affected` y `graphify-go update .`.

Las pruebas de integración REST y WebSocket usan el backend levantado y su PostgreSQL. Desde `backend/` en Bash o Fish:

```bash
INTEGRATION_BASE_URL=http://localhost:8080 go test ./internal/integration -v -count=1
```

En PowerShell:

```powershell
$env:INTEGRATION_BASE_URL = "http://localhost:8080"
go test ./internal/integration -v -count=1
```

Sin `INTEGRATION_BASE_URL`, las pruebas de integración se omiten para que `go test ./...` siga
siendo una verificacion local sin servicios externos.

El workflow `.github/workflows/ci.yml` ejecuta estas verificaciones en cada push
y pull request, incluyendo `gosec`, `govulncheck`, `npm audit` y la integracion
contra Docker Compose.

El smoke test de k6 esta en `tests/load/http-smoke.js`:

```powershell
k6 run tests/load/http-smoke.js
```

Se puede cambiar el backend con `$env:BASE_URL = "http://localhost:8080"`.

La prueba de carga WebSocket esta en `tests/load/websocket-smoke.js`. Si k6 no
esta instalado localmente, se puede ejecutar mediante Docker:

```powershell
docker run --rm --add-host=host.docker.internal:host-gateway `
  -e BASE_URL=http://host.docker.internal:8080 `
  -v "${PWD}\tests\load:/scripts:ro" grafana/k6 run /scripts/http-smoke.js

docker run --rm --add-host=host.docker.internal:host-gateway `
  -e BASE_URL=http://host.docker.internal:8080 `
  -v "${PWD}\tests\load:/scripts:ro" grafana/k6 run /scripts/websocket-smoke.js
```

## Arranque con Docker

Para levantar solo el chat desde un clon limpio, sigue el [inicio rápido](../Readme.md#inicio-rápido-desde-un-clon-limpio). Para el stack completo con observabilidad:

```powershell
docker compose up -d
```

Servicios disponibles:

- Frontend: `http://localhost:3000`
- Backend: `http://localhost:8080`
- Salud: `http://localhost:8080/health`
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`
- Prometheus: `http://localhost:9090`
- OTLP HTTP collector: `localhost:4318`
- Loki: `http://localhost:3100`
- Grafana: `http://localhost:3001` (`admin` / `admin` en desarrollo)

La migracion inicial se ejecuta al crear el volumen de PostgreSQL. Para probar
desde cero, detener el entorno y eliminar el volumen local antes de arrancar de
nuevo.

El backend usa Redis para Asynq. Los mensajes se guardan primero en PostgreSQL y
su evento de auditoria se procesa en segundo plano por el worker `default`.
Los logs del backend muestran el arranque del worker y los errores de cola.

Las metricas Prometheus estan disponibles en `http://localhost:8080/metrics` y
Prometheus las consulta cada 15 segundos. Incluyen peticiones HTTP, conexiones y
mensajes WebSocket, y tareas Asynq encoladas, procesadas o fallidas.

OpenTelemetry exporta trazas por OTLP HTTP cuando existe
`OTEL_EXPORTER_OTLP_ENDPOINT`. Docker las envia al collector local en
`otel-collector:4318`, que las muestra en sus logs mediante el exporter `debug`.
En ejecuciones locales sin esa variable se utiliza un tracer no-op.

## Imagenes de produccion

Las imagenes multi-stage se construyen desde sus respectivos directorios:

```powershell
docker build -t relay-backend:local ./backend
docker build --build-arg NEXT_PUBLIC_API_URL=http://localhost:8080 `
  --build-arg NEXT_PUBLIC_WS_URL=ws://localhost:8080 `
  -t relay-frontend:local ./frontend
```

El Compose local continua usando imagenes de desarrollo con volumenes para
facilitar el hot reload, pero instala dependencias con `npm ci` desde el lockfile.

## AWS

`infra/terraform/` contiene el baseline de producción para ECS Fargate, ALB,
RDS PostgreSQL, ElastiCache Redis, ECR, Secrets Manager y CloudWatch. Requiere
un certificado ACM para activar HTTPS/WSS. Consultar
`infra/terraform/README.md` y no guardar `terraform.tfvars` en el repositorio.

Antes de un lanzamiento real hay que añadir backend remoto cifrado de Terraform,
Route 53 y NAT redundante. El baseline ya incluye WAF, alarmas CloudWatch y
autoscaling de ECS.

El workflow de CI valida Terraform y ejecuta Trivy para vulnerabilidades HIGH y
CRITICAL.

Promtail descubre los contenedores Docker mediante el socket local y envia sus
logs a Loki. Grafana provisiona automaticamente los datasources Prometheus y
Loki para consultar metricas y logs desde el mismo panel.

## Validaciones

```powershell
Set-Location backend
go test ./...

$env:INTEGRATION_BASE_URL = "http://localhost:8080"
go test ./internal/integration -v -count=1

Set-Location ../frontend
npm run typecheck
npm run build
```
