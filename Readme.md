# Relay Chat

MVP de chat bidireccional con salas persistentes, presencia en tiempo real y
conexiones WebSocket autenticadas. El repositorio conserva tambien las
aplicaciones Java/Swing originales como legado de referencia.

## Arquitectura actual

- `backend/`: API y WebSocket en Go 1.27 con Chi, PostgreSQL, Redis/Asynq,
  JWT, Argon2id, Prometheus y OpenTelemetry.
- `frontend/`: interfaz Next.js 16.3.4 con React 19, TypeScript, Tailwind,
  Zustand, TanStack Query, React Hook Form y Zod.
- PostgreSQL: persistencia de usuarios, salas y mensajes.
- Redis: cola Asynq para auditoria de mensajes en segundo plano.
- Observabilidad: Prometheus, OpenTelemetry, Loki, Promtail y Grafana.
- `infra/terraform/`: baseline AWS para ECS Fargate, ALB, RDS, ElastiCache,
  ECR, Secrets Manager, WAF, CloudWatch y autoscaling.

## Inicio rapido con Docker

Requiere Docker Desktop con el engine Linux iniciado.

```powershell
docker compose up -d
```

Servicios locales:

| Servicio | URL |
| --- | --- |
| Frontend | `http://localhost:3000` |
| Backend | `http://localhost:8080` |
| Salud | `http://localhost:8080/health` |
| Readiness | `http://localhost:8080/ready` |
| Metricas | `http://localhost:8080/metrics` |
| PostgreSQL | `localhost:5432` |
| Redis | `localhost:6379` |
| Prometheus | `http://localhost:9090` |
| Loki | `http://localhost:3100` |
| Grafana | `http://localhost:3001` |

Grafana usa `admin` / `admin` solamente en desarrollo. Para detener el entorno:

```powershell
docker compose down
```

Para reiniciar PostgreSQL desde cero, elimina tambien el volumen local. Esto
borra los datos guardados.

## Configuracion local

El Compose ya incluye valores de desarrollo. Para ejecutar los servicios fuera
de Docker, usa estos archivos como referencia:

- Backend: `backend/.env.example`
- Frontend: `frontend/.env.example`

Variables principales del backend:

```dotenv
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=postgres://chat:chat@localhost:5432/chat?sslmode=disable
JWT_SECRET=development-only-secret-change-me-32-bytes
ALLOWED_ORIGIN=http://localhost:3000
```

En produccion, `JWT_SECRET` debe ser un secreto aleatorio de al menos 32 bytes.
No guardes secretos reales en el repositorio.

## API y WebSocket

La API REST se publica bajo `/api/v1`.

Autenticacion:

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`

Salas y mensajes:

- `GET /api/v1/rooms`
- `POST /api/v1/rooms`
- `POST /api/v1/rooms/{roomID}/members`
- `GET /api/v1/rooms/{roomID}/messages?cursor=...`

Conexion WebSocket en desarrollo:

```text
ws://localhost:8080/api/v1/rooms/{roomID}/ws
```

La conexion requiere una sesion autenticada. El contrato de payloads esta en
[`docs/contracts.md`](docs/contracts.md).

## Desarrollo y validacion

### Backend

```powershell
Set-Location backend
go test ./...
go vet ./...
go run github.com/securego/gosec/v2/cmd/gosec@v2.29.0 ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...
```

La prueba de integracion requiere Compose activo:

```powershell
$env:INTEGRATION_BASE_URL = "http://localhost:8080"
go test ./internal/integration -v
```

### Frontend

Con Node.js 22 o superior:

```powershell
Set-Location frontend
npm ci
npm run typecheck
npm run build
```

Tambien se pueden ejecutar las comprobaciones dentro del contenedor:

```powershell
docker compose exec -T frontend npm run typecheck
docker compose exec -T frontend npm run build
```

### Aplicaciones Java/Swing legacy

Los proyectos `action-server/` y `action-client/` son independientes y
requieren JDK 17 y Maven 3.8 o superior.

```powershell
Set-Location action-server
mvn -B test

Set-Location ../action-client
mvn -B test
```

Para ejecutarlos con interfaz grafica:

```powershell
Set-Location action-server
mvn spring-boot:run
```

En otra terminal, configura la IP del servidor en
`action-client/src/main/resources/application.properties` y ejecuta:

```powershell
Set-Location action-client
mvn spring-boot:run
```

Las pruebas de contexto GUI se omiten automaticamente en entornos headless.

## Pruebas de carga

Los scripts estan en `tests/load/` y crean usuarios, salas y mensajes de
prueba. Con k6 instalado localmente:

```powershell
$env:BASE_URL = "http://localhost:8080"
k6 run tests/load/http-smoke.js
k6 run tests/load/websocket-smoke.js
```

Si k6 no esta instalado, usa Docker:

```powershell
docker run --rm --add-host=host.docker.internal:host-gateway `
  -e BASE_URL=http://host.docker.internal:8080 `
  -v "${PWD}\tests\load:/scripts:ro" `
  grafana/k6 run /scripts/http-smoke.js

docker run --rm --add-host=host.docker.internal:host-gateway `
  -e BASE_URL=http://host.docker.internal:8080 `
  -v "${PWD}\tests\load:/scripts:ro" `
  grafana/k6 run /scripts/websocket-smoke.js
```

## Imagenes de produccion

```powershell
docker build -t relay-backend:local ./backend
docker build --build-arg NEXT_PUBLIC_API_URL=http://localhost:8080 `
  --build-arg NEXT_PUBLIC_WS_URL=ws://localhost:8080 `
  -t relay-frontend:local ./frontend
```

El frontend incorpora las URLs publicas durante el build. En un despliegue
real deben apuntar al dominio HTTPS/WSS correspondiente.

## Infraestructura AWS

El baseline Terraform se encuentra en `infra/terraform/`.

```powershell
Set-Location infra/terraform
Copy-Item terraform.tfvars.example terraform.tfvars
terraform init
terraform fmt -check -recursive
terraform validate
terraform plan
```

Antes de aplicar la infraestructura:

- reemplaza los valores de `terraform.tfvars`;
- proporciona un certificado ACM en la misma region;
- configura credenciales AWS con permisos suficientes;
- publica las imagenes backend y frontend en ECR;
- configura un backend remoto cifrado para el estado Terraform.

No ejecutes `terraform apply` con los valores de ejemplo. Consulta
[`infra/terraform/README.md`](infra/terraform/README.md) para el flujo completo.

## CI y seguridad

El workflow [`.github/workflows/ci.yml`](.github/workflows/ci.yml) ejecuta en
cada push y pull request:

- pruebas y analisis estatico Go;
- `gosec` y `govulncheck`;
- `npm ci`, `npm audit`, typecheck y build;
- pruebas Maven legacy;
- integracion con Docker Compose;
- smoke tests HTTP y WebSocket con k6;
- validacion Terraform;
- escaneo Trivy para vulnerabilidades HIGH y CRITICAL.

## Estructura del repositorio

```text
.
├── backend/                 API, WebSocket, migraciones y pruebas Go
├── frontend/                Aplicacion Next.js
├── action-server/           Servidor Java/Swing legacy
├── action-client/           Cliente Java/Swing legacy
├── infra/terraform/         Infraestructura AWS
├── monitoring/              Prometheus, OpenTelemetry, Loki y Grafana
├── tests/load/              Pruebas de carga k6
└── docs/                    Arquitectura, contratos y guia de desarrollo
```

Documentacion adicional:

- [`docs/architecture.md`](docs/architecture.md)
- [`docs/contracts.md`](docs/contracts.md)
- [`docs/development.md`](docs/development.md)

## Estado de validacion

La base actual fue validada con tests Go, Maven en contenedores, typecheck y
build Next.js, Docker Compose, Terraform, Trivy, k6 HTTP/WebSocket y una carga
headless del frontend sin errores de consola.
