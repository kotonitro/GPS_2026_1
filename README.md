<p align="center">
  <img src="frontend/src/lib/assets/logo.svg" width="140" alt="Logo de GoMarket" />
</p>

<h1 align="center">GoMarket</h1>

<p align="center">Sistema de punto de venta (POS) para minimarket.</p>

Gestiona ventas, cajas, productos e inventario,
clientes, empleados, promociones, roles y medios de pago, con autenticación por JWT en cookie.

## Stack

| Capa | Tecnología |
| --- | --- |
| Backend | Go 1.26.3, Gin, GORM, PostgreSQL 17 (driver `gorm.io/driver/postgres`), JWT, godotenv |
| Frontend | SvelteKit 2 + Svelte 5 (runes), Vite 8, TypeScript, Tailwind CSS 4 |
| Base de datos | PostgreSQL (`postgres:17.10-alpine`) |
| Orquestación local | Docker Compose (Air para hot-reload del backend) |
| CI | GitHub Actions |

## Estructura del proyecto

```text
.
├── backend/                    # API en Go
│   ├── main.go                 # Entrypoint: carga config, migra, siembra datos y monta /api
│   ├── go.mod / go.sum
│   ├── Dockerfile              # Desarrollo (golang:1.27.5-alpine)
│   ├── Dockerfile.prod         # Producción (multi-stage → alpine:3.22, sin privilegios)
│   ├── .air.toml               # Hot-reload en desarrollo
│   └── internal/
│       ├── auth/               # Login, JWT, middleware de autenticación
│       ├── cajas/              # Cajas registradoras
│       ├── clientes/           # Clientes
│       ├── config/             # Carga de entorno y seed inicial (roles, admin, caja, pagos)
│       ├── database/           # Conexión GORM y AutoMigrate
│       ├── empleados/          # Empleados y roles
│       ├── inventario/         # Categorías y productos (+ tests)
│       ├── promociones/        # Promociones
│       ├── validations/        # Validadores RUT, teléfono, contraseña
│       └── ventas/             # Ventas y detalle
├── frontend/                   # App SvelteKit (cliente, ssr = false)
│   ├── src/routes/             # Páginas: login, dashboard (productos, clientes, ventas, ...)
│   ├── src/lib/                # Cliente API (`api.ts`), stores y componentes
│   ├── package.json
│   ├── Dockerfile              # Desarrollo (node:24-alpine + Vite)
│   ├── Dockerfile.prod         # Build estático + Nginx 1.29 (producción y laboratorio)
│   └── nginx.conf              # SPA con proxy /api y /health al backend
├── docs/                       # Red local, laboratorio y despliegue de producción
├── .github/workflows/
│   └── ci.yml                  # CI: backend (vet, tests, build) y frontend (check, lint, build)
├── docker-compose.yml          # Desarrollo: Postgres + backend (Air) + frontend (Vite)
├── docker-compose.lab.yml      # Laboratorio Fase 0 (ver docs/lab-servidor.md)
├── docker-compose.prod.yml     # Producción (ver docs/despliegue-produccion.md)
└── .env.example                # Plantilla de variables de entorno
```

Cada dominio del backend sigue la misma convención: `modelos.go`, `repositorio.go`,
`controladores.go` y `routes.go`. Las rutas se agrupan bajo `/api` en `backend/main.go`.

## Requisitos

- **Docker** y **Docker Compose** (opción recomendada).
- Para ejecución local sin Docker:
  - Go **1.26.3** (versión definida en `backend/go.mod`).
  - Node.js **22+** y npm.
  - PostgreSQL **17** accesible en `localhost:5432`.
- Archivo `.env` en la raíz, copiado desde `.env.example`.

### Variables de entorno (`.env.example`)

| Variable | Descripción | Ejemplo |
| --- | --- | --- |
| `DB_HOST` | Host de PostgreSQL | `localhost` |
| `DB_USER` | Usuario de PostgreSQL | `postgres` |
| `DB_PASSWORD` | Contraseña de PostgreSQL | `tu_password_seguro_aqui` |
| `DB_NAME` | Nombre de la base de datos | `pos_db` |
| `DB_PORT` | Puerto de PostgreSQL | `5432` |
| `JWT_SECRET` | Clave para firmar los tokens JWT (mínimo 32 caracteres) | cadena aleatoria de 64 caracteres |
| `COOKIE_DOMAIN` | Dominio de la cookie de sesión | `localhost` |
| `COOKIE_SECURE` | Envía la cookie solo por HTTPS (`true`/`false`) | `false` en local/HTTP, `true` con HTTPS |
| `FRONT_URL` | URL del frontend (CORS; admite varios orígenes separados por coma) | `http://localhost:5173` |
| `VITE_API_URL` | URL base de la API que usa el frontend | `http://localhost:8080/api` |
| `INITIAL_ADMIN_USER` | Usuario del admin inicial (solo si no existe ninguno) | vacío o usuario elegido |
| `INITIAL_ADMIN_PASSWORD` | Contraseña del admin inicial (mínimo 8 caracteres) | vacío o contraseña segura |

`backend/internal/config` falla al arrancar si falta alguna variable `DB_*` o `JWT_SECRET`, si
`JWT_SECRET` tiene menos de 32 caracteres, o si se define solo una de las dos variables
`INITIAL_ADMIN_*`. `COOKIE_DOMAIN` y `FRONT_URL` tienen valores por defecto (`localhost` y
`http://localhost:5173`); `COOKIE_SECURE` es `false` por defecto. En producción con HTTPS,
define `COOKIE_SECURE=true`.

**Nunca commitees `.env`**: contiene credenciales y secretos reales. Ya está en `.gitignore`;
versiona solo cambios en `.env.example` con valores de ejemplo.

## Levantar el proyecto con Docker Compose

```bash
cp .env.example .env   # completar credenciales locales
docker compose up --build
```

Servicios:

- PostgreSQL: `localhost:5432`
- Backend (Air, hot-reload): `http://localhost:8080` — API bajo `/api`
- Frontend (Vite): `http://localhost:5173`

Al arrancar, el backend ejecuta `AutoMigrate` y siembra los datos iniciales:
roles `Admin` y `Empleado`, caja `Caja Principal` y los medios de pago `Efectivo`, `Tarjeta` y
`Fiado`. El administrador inicial **solo** se crea si defines `INITIAL_ADMIN_USER` e
`INITIAL_ADMIN_PASSWORD` (mínimo 8 caracteres) y todavía no existe ningún admin; si faltan, el
backend arranca sin crear credenciales por defecto y lo avisa en el log.

## Despliegue en el servidor del local

El stack de producción (`docker-compose.prod.yml`) usa PostgreSQL sin puerto publicado, backend con
imagen multi-stage y frontend estático servido por Nginx con proxy a `/api` y `/health`:

```bash
cp .env.example .env   # completar valores de producción (ver la guía)
docker compose -f docker-compose.prod.yml up -d --build
```

Guía completa (variables, puertos, volumen, verificación en la LAN y solución de problemas):
[docs/despliegue-produccion.md](docs/despliegue-produccion.md).

Para las pruebas de Fase 0 en el laboratorio existe `docker-compose.lab.yml`
(ver [docs/lab-servidor.md](docs/lab-servidor.md)).

## Ejecución local (sin Docker)

### Backend

```bash
cd backend
go mod download
go run .
```

`config.LoadConfig()` lee el `.env` del directorio de trabajo actual. Si ejecutas desde
`backend/`, exporta las variables en tu shell o copia el `.env` a `backend/` (también ignorado
por git). El servidor escucha en `:8080`.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

El frontend es cliente-only (`ssr = false`) y usa `VITE_API_URL` (por defecto
`http://localhost:8080/api`) para llamar a la API con `credentials: 'include'`.

## Comandos de backend

```bash
cd backend

go fmt ./...                        # Formatear (obligatorio antes de abrir un PR)
go vet ./...                        # Análisis estático
go test ./...                       # Tests
go test ./internal/inventario       # Solo un paquete
go build ./...                      # Compilar
go build -o backend .               # Generar binario
```

> **Nota:** los tests de `internal/inventario` (`repository_test.go`) se conectan a un Postgres
> real con DSN fijo:
> `host=localhost user=postgres password=admin123 dbname=pos_db port=5432 sslmode=disable`.
> Por eso `go test ./...` necesita una base de datos PostgreSQL levantada en `localhost:5432`
> con usuario `postgres`, contraseña `admin123` y base `pos_db`. El CI (`.github/workflows/ci.yml`)
> levanta exactamente ese servicio (`postgres:17.10-alpine`) para ejecutar los tests.

## Comandos de frontend

```bash
cd frontend

npm ci                              # Instalar dependencias (lockfile)
npm run dev                         # Servidor de desarrollo
npm run check                       # Type-check (svelte-check)
npm run lint                        # Prettier (--check) + ESLint
npm run format                      # Auto-formatear con Prettier
npm run build                       # Build de producción
npm run preview                     # Previsualizar el build
```

Prettier está configurado con tabs, comillas simples, sin coma final y `printWidth: 100`.

## Integración continua (CI)

`.github/workflows/ci.yml` se ejecuta en cada `pull_request` y en cada `push` a `main`:

- **backend**: PostgreSQL 17.10, Go según `backend/go.mod`, caché con `backend/go.sum`,
  `gofmt -l` sin salida, `go vet ./...`, `go test ./...` y `go build ./...`.
- **frontend**: Node 22, caché npm con `frontend/package-lock.json`, `npm ci`, `npm run check`,
  `npm run lint` y `npm run build`.

No usa `go mod tidy` para no modificar archivos en CI.

## Flujo de ramas y PRs

`main` está protegida en GitHub y solo recibe cambios por Pull Request:

- PR obligatorio (sin push directo ni force-push) y prohibido borrar `main`.
- Checks requeridos: **Backend (formato, vet, tests y build)** y
  **Frontend (check, lint y build)**, con la rama actualizada respecto a `main` (strict).
- Se exige conversación resuelta y la protección también aplica a administradores.
- Al mergear, la rama de origen se borra automáticamente.

Convención de nombres para ramas cortas creadas desde `main`:

| Prefijo | Uso | Ejemplo |
| --- | --- | --- |
| `feat/` | Funcionalidad nueva | `feat/reportes-ventas` |
| `fix/` | Corrección de bug o seguridad | `fix/cors-configurable` |
| `chore/` | Mantenimiento, dependencias, config | `chore/ci-y-readme` |
| `ci/` | Workflows y pipeline | `ci/deploy-tras-ci` |
| `test/` | Tests y cobertura | `test/dsn-configurable-y-cobertura` |
| `docs/` | Documentación | `docs/flujo-ramas-y-deploy` |

Ciclo recomendado:

1. Actualiza `main` y crea la rama: `git checkout main; git pull; git checkout -b fix/mi-fix`.
2. Haz cambios acotados (un tema por rama/PR) con sus tests.
3. Ejecuta los checks locales que apliquen (`gofmt`, `go vet`, `go test`, `npm run lint`, etc.).
4. Abre el PR hacia `main` explicando qué cambia, cómo se verificó y riesgos.
5. Espera CI en verde, revisión y aprobación humana antes de mergear.
6. Tras el merge, borra la rama local (`git branch -d <rama>`); la remota se elimina sola.

Higiene de ramas:

```bash
git fetch --prune                 # limpiar referencias remotas borradas
git branch -vv                    # ramas locales y su seguimiento
git branch -r                     # ramas remotas
```

Las ramas mergeadas o de PRs cerradas se eliminan en local y remoto; las dependencias
(Dependabot) se integran o cierran con su PR asociado, sin dejar ramas huérfanas.

## Despliegue

Este repositorio solo ejecuta CI (`.github/workflows/ci.yml`); no incluye workflow de deploy ni
credenciales de servidores. El despliegue en el servidor del local es manual y se documenta en
[docs/despliegue-produccion.md](docs/despliegue-produccion.md) (`docker-compose.prod.yml`).

## Documentación

- [Red local aislada](docs/red-local.md) — topología, plan de IPs, firewall y NTP (Fase 0).
- [Servidor de laboratorio](docs/lab-servidor.md) — stack de pruebas con Docker (`docker-compose.lab.yml`, Fase 0).
- [Despliegue de producción](docs/despliegue-produccion.md) — stack de producción (`docker-compose.prod.yml`, Fase 1).
