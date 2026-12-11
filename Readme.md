# Relay Chat

MVP de chat bidireccional con salas persistentes, presencia en tiempo real y
conexiones WebSocket autenticadas. El repositorio conserva tambien las
aplicaciones Java/Swing originales como legado de referencia.

## Demo pública

[Probar la demo de reconexión](https://relay-chat-demo-0xstyx507.famouswallaby5.chatgpt.site).
Simula dos participantes con datos ficticios. Puedes cortar la conexión de Ana,
enviar como Bruno y restaurarla para ver cómo se recupera el historial. La demo
es estática: no inicia sesión, no se conecta al backend Go y no guarda contenido
al recargar. Su código está en `demo/`.

## Arquitectura actual

- `backend/`: API y WebSocket en Go 1.27 con Chi, PostgreSQL, Redis/Asynq,
  JWT, Argon2id, Prometheus y OpenTelemetry.
- `frontend/`: interfaz Next.js 16 con React 19, TypeScript, Tailwind,
  Zustand, TanStack Query, React Hook Form y Zod.
- PostgreSQL: persistencia de usuarios, salas y mensajes.
- Redis: cola Asynq para auditoria de mensajes en segundo plano.
- Observabilidad: Prometheus, OpenTelemetry, Loki, Promtail y Grafana.
- `infra/terraform/`: baseline AWS para ECS Fargate, ALB, RDS, ElastiCache,
  ECR, Secrets Manager, WAF, CloudWatch y autoscaling.

## Inicio rápido desde un clon limpio

Necesitas Git y Docker Compose v2. En Linux/CachyOS, usa Docker Engine con el
plugin Compose y el servicio Docker activo. En Windows, usa Docker Desktop con
contenedores Linux. No hace falta instalar Go, Node.js ni Java para este arranque.

Los mismos comandos funcionan en Bash, Fish y PowerShell:

```text
git clone https://github.com/0xStyx507/Chat_WebSocket_Bidireccional.git
cd Chat_WebSocket_Bidireccional
docker compose up -d backend frontend
docker compose ps
```

1. Espera a que [el backend responda](http://localhost:8080/health) con
   `"status":"ok"` y abre [Relay Chat](http://localhost:3000).
   El primer arranque instala dependencias en los contenedores. Para seguir el
   progreso, usa `docker compose logs -f backend frontend`.
2. Registra una cuenta ficticia y crea una sala. En una ventana privada (o en
   otro perfil del navegador), registra una segunda cuenta y entra a la misma
   sala.
3. Envía un mensaje en cada sentido. Ambos deben verse en las dos ventanas sin
   recargar y volver a aparecer en el historial al abrir la sala.

Usa `localhost` en el navegador (no `127.0.0.1`): el origen permitido y las
URLs de desarrollo están configurados con ese nombre.

`docker compose up -d` sin nombres de servicio también levanta el stack completo
de observabilidad.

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

Cada usuario entra a una sala por REST. La conexión WebSocket usa la sesión del
navegador; cuando llega un evento `message.send`, el backend guarda el mensaje
en PostgreSQL y publica `message.created` a las conexiones de esa sala. Al abrir
la sala, REST recupera el historial. Consulta [el contrato](docs/contracts.md).

### Reconexión en la aplicación real

El servidor envía `connection.ready` una vez registrada la suscripción. Tras
un corte, la interfaz reintenta con pausas crecientes y vuelve a pedir los
últimos 50 mensajes. Los combina por ID con los eventos en vivo, por lo que
el mismo mensaje no aparece dos veces. El borrador se puede seguir editando;
el botón Enviar se deshabilita hasta que la sala esté conectada. Si se agotan
los reintentos, la interfaz permite reintentar manualmente. No se reenvían
automáticamente mensajes que se intentaron enviar justo al cortarse la red.

## Desarrollo y validacion

### Backend

```powershell
Set-Location backend
go test ./...
go vet ./...
go run github.com/securego/gosec/v2/cmd/gosec@v2.30.0 ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

La suite de integración requiere Compose activo. Comprueba el flujo REST y el
intercambio WebSocket con dos sesiones independientes, incluida la persistencia
en el historial. Ejecuta desde `backend/`:

```bash
INTEGRATION_BASE_URL=http://localhost:8080 go test ./internal/integration -v -count=1
```

En PowerShell:

```powershell
$env:INTEGRATION_BASE_URL = "http://localhost:8080"
go test ./internal/integration -v -count=1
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

### Validación en Chromium

Con Compose levantado desde la raíz, ejecuta desde `frontend/`:

```bash
npm ci
npx playwright install chromium
npm run test:reconnect
npm run test:demo
```

La primera prueba usa dos cuentas ficticias con el backend real. Interrumpe
solo el transporte de una de ellas y verifica la recuperación del historial,
la conservación del borrador y la entrega tras restablecer la conexión.
La segunda prueba las mismas interacciones en la demo estática a 390 px.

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

Referencia medida en [GitHub Actions, sprint 1](https://github.com/0xStyx507/Chat_WebSocket_Bidireccional/actions/runs/48454085635),
con Docker Compose y 5 usuarios virtuales:

| Smoke | Comprobaciones | p95 |
| --- | --- | --- |
| HTTP | 378 de 378 | 266,28 ms por petición |
| WebSocket | 340 de 340 | 5,81 ms para conectar |

Es una prueba corta en CI, no una prueba de capacidad de producción ni una medición en AWS.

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

El baseline Terraform se encuentra en `infra/terraform/`. El CI comprueba el
formato y la configuración, pero no despliega ni verifica recursos en AWS.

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

## Laboratorio CloudOps (sin AWS)

Con Docker Engine, Compose v2, Bash, Git, OpenSSL y jq, ejecuta desde un clon de
este repositorio:

```bash
bash labs/floci-rollback/run.sh
```

El laboratorio usa una red interna y volúmenes desechables, sin puertos
publicados, socket Docker dentro de los contenedores ni credenciales AWS. El
primer build necesita internet para descargar imágenes y dependencias.

1. Inicia las imágenes de Go y Next.js con PostgreSQL y Redis reales. Comprueba
   que Next.js sirva el login; inicia sesión con dos cuentas ficticias vía API,
   crea una sala, envía un mensaje WebSocket y lo consulta en el historial.
2. Sustituye la imagen Go por una candidata de la misma fuente con una
   configuración deliberadamente inválida. Comprueba la salida esperada,
   el motivo en el log y que la API dejó de responder.
3. Restaura exactamente el ID anterior de imagen Go y conserva los mismos
   contenedores de Next.js, PostgreSQL y Redis. Vuelve a iniciar sesión, comprueba
   la sala y el mensaje originales y entrega un mensaje nuevo usando nuevas
   conexiones autenticadas.
4. Lee de CloudWatch Logs emulado en Floci 1.6.0 tres marcadores sintéticos
   (inicio, fallo y restauración) con los IDs de imagen correspondientes.

El [workflow CloudOps Lab](.github/workflows/cloudops-lab.yml) repite la prueba
en GitHub Actions. Es evidencia de rollback de imagen y configuración, no de
reconexión automática del navegador, rollback de migraciones o datos, ni AWS
real. No usa ni modifica las demos públicas. Para producción quedan pendientes
la validación en ECS/RDS/ElastiCache/CloudWatch, IAM, TLS y procedimientos de
respaldo y restauración.

## CI y seguridad

El workflow [`.github/workflows/ci.yml`](.github/workflows/ci.yml) ejecuta en
cada push y pull request:

- pruebas y analisis estatico Go;
- `gosec` y `govulncheck`;
- `npm ci`, `npm audit`, typecheck y build;
- pruebas Maven legacy;
- integración con Docker Compose: flujo REST y dos clientes WebSocket;
- Chromium: reconexión real y demo estática en móvil;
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

## Estado de validación

Consulta los [resultados de CI](https://github.com/0xStyx507/Chat_WebSocket_Bidireccional/actions/workflows/ci.yml)
para verificar una revisión concreta. El arranque y las pruebas son locales al
entorno de desarrollo o al runner de CI; no acreditan un despliegue real en AWS.
