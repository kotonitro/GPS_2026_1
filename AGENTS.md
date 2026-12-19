# Agent Notes

Compact, high-signal guidance for working in this repo.

## Stack & Layout

- Monorepo: `backend/` (Go 1.26.3, Gin, GORM, PostgreSQL) and `frontend/` (SvelteKit 2, Svelte 5 runes, Vite 8, Tailwind CSS 4).
- `.env.example` is versioned (`.env` is ignored by git); environment variables are loaded by the backend via `godotenv` in local runs.
- Backend entrypoint: `backend/main.go`. API routes are grouped under `/api`.
- Frontend is client-only: `frontend/src/routes/+layout.ts` sets `ssr = false`.

## Running Locally

Use Docker Compose for the full stack:

```bash
docker compose up --build
```

- PostgreSQL: `localhost:5432`
- Backend dev server (with Air hot-reload): `http://localhost:8080`
- Frontend dev server: `http://localhost:5173`

Backend Air config enables polling (`poll = true`) because the source is bind-mounted into the container.

## Backend

### Commands

```bash
cd backend

# Build binary
go build -o backend .

# Format (PR checklist requirement)
go fmt ./...

# Run tests (some require Postgres — see Testing)
go test ./...

# Run a single package
go test ./internal/inventario
```

### Important Runtime Behavior

- `backend/internal/database/database.go` runs GORM `AutoMigrate` on startup.
- `backend/internal/config/setup.go` seeds initial data if tables are empty:
  - Roles: `Admin`, `Empleado`
  - Cash register: `Caja Principal`
  - Payment methods: `Efectivo`, `Tarjeta`, `Fiado`
  - Initial admin: only created when `INITIAL_ADMIN_USER` and `INITIAL_ADMIN_PASSWORD` (min 8 chars) are set, both or neither, and no admin exists yet. There are no default credentials; if the variables are absent, the backend starts with a warning.
- `config.LoadConfig()` fails fatally if any `DB_*` variable or `JWT_SECRET` is missing, `JWT_SECRET` is shorter than 32 characters, `COOKIE_SECURE` is not a boolean, or only one of `INITIAL_ADMIN_USER` / `INITIAL_ADMIN_PASSWORD` is set.
- Auth cookies use `Secure` according to `COOKIE_SECURE` (default `false`; enable it only when the site is served over HTTPS).

### Package Conventions

Each domain lives under `backend/internal/<domain>/` with roughly:

- `models.go` / `modelos.go` — GORM models
- `repository.go` / `repositorio.go` — data access
- `controller.go` / `controladores.go` — HTTP handlers
- `routes.go` — route wiring

Existing domains: `auth`, `cajas`, `clientes`, `empleados`, `inventario`, `promociones`, `ventas`.

## Frontend

### Commands

```bash
cd frontend
npm install

# Dev server
npm run dev

# Type-check Svelte/TS
npm run check

# Lint = prettier check + eslint
npm run lint

# Auto-format
npm run format
```

### Important Conventions

- **Runes mode is forced** in `vite.config.ts` for all non-`node_modules` files. Use `$state`, `$derived`, `$props`, etc.
- **Tailwind 4 is CSS-first**: imported in `src/routes/layout.css` with `@import 'tailwindcss'` and `@theme` custom properties.
- Prettier config is in `frontend/.prettierrc`: tabs, single quotes, no trailing commas, `printWidth: 100`, Svelte + Tailwind plugins.
- API base URL comes from `import.meta.env.VITE_API_URL` (fallback `http://localhost:8080/api`). Calls use `credentials: 'include'`.
- `$lib/api.ts` is the central API client. Error messages come from fields like `detalle`, `error`, `mensaje`.

## Testing

- Backend tests are in `backend/internal/inventario/`:
  - `controller_test.go` — unit tests with `gin.TestMode`, no DB needed.
  - `repository_test.go` — **requires a local Postgres** with hardcoded DSN:
    ```
    host=localhost user=postgres password=admin123 dbname=pos_db port=5432 sslmode=disable
    ```
    It auto-migrates `Categoria` and `Producto` for the test.
- No frontend test framework is configured.

## Deployment

- `.github/workflows/deploy-cd.yaml` runs after `Integración Continua (CI)` succeeds on a push to `main` (`workflow_run`), or manually via `workflow_dispatch`; it checks out the CI-tested `head_sha`.
- It SSHs into the production server, builds `gps-backend` in `~/GPS_2026_1/backend`, restarts it with `nohup`, checks `http://localhost:8080/health` and rolls back to the previous binary if the check fails.
- It also builds the frontend (`npm ci && npm run build`), copies `frontend/build/` via `scp` and reloads Nginx. Requires `SERVER_HOST`, `SERVER_USER`, `SERVER_SSH_KEY` and `SERVER_PORT` secrets and the `production` environment.

## PR Checklist (from `.github/pull_request_template.md`)

Before requesting review:

- Code compiles locally.
- Run `go fmt ./...`.
- Add validations to prevent corrupt DB data.
- Add `_test.go` unit tests when applicable.
