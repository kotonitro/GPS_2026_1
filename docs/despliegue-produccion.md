# Despliegue de producción — GoMarket

Guía del stack de producción para el servidor del local (issue #113, Fase 1 del roadmap):
PostgreSQL + backend + frontend estático servido por Nginx, sin hot-reload ni volúmenes de código.

El stack usa `docker-compose.prod.yml`:

| Servicio | Imagen / build | Puerto en el servidor | Volumen | Notas |
| --- | --- | --- | --- | --- |
| `database` | `postgres:17.10-alpine` | ninguno | `gomarket_pg_data` → `/var/lib/postgresql/data` | Solo red interna de Compose; healthcheck `pg_isready` |
| `backend` | `backend/Dockerfile.prod` (Go 1.27.5 multi-stage → Alpine 3.22) | interno `8080` | — | `restart: unless-stopped`, `GIN_MODE=release`, usuario `gomarket`, healthcheck `/health` |
| `frontend` | `frontend/Dockerfile.prod` (Node 24 + Nginx 1.29) | `${HTTP_PORT:-80}` → `80` | — | Sirve `build/`, proxy `/api` y `/health` |

- Único puerto publicado al host y a la LAN: `HTTP_PORT` (`80` por defecto).
- PostgreSQL y backend no publican puertos: solo son accesibles desde la red interna de Compose
  (`gomarket_default`). La base se administra con `docker compose exec database ...`.
- Los tres servicios usan `restart: unless-stopped` y rotación de logs de Docker
  (`json-file`, 10 MB × 3 archivos por servicio).

## Requisitos

- **Linux recomendado**: Docker Engine 24+ con el plugin `docker compose` (`docker compose version`).
- **Alternativa Windows 11 Pro**: Docker Desktop con backend WSL 2, iniciado al encender el equipo.
- Puerto `80` libre en el servidor (o definir `HTTP_PORT` en `.env`).
- IP fija o reserva DHCP para el servidor (ver `docs/red-local.md`, p. ej. `192.168.50.10`).
- Copia del repositorio en el servidor.

## 1. Configurar `.env`

En la raíz del repositorio, crear `.env` (ignorado por git) con los valores de producción:

```dotenv
DB_USER=gomarket
DB_PASSWORD=<contraseña larga y única>
DB_NAME=gomarket
JWT_SECRET=<64 caracteres aleatorios, mínimo 32>
COOKIE_DOMAIN=192.168.50.10
COOKIE_SECURE=false
FRONT_URL=http://192.168.50.10
INITIAL_ADMIN_USER=<usuario admin inicial>
INITIAL_ADMIN_PASSWORD=<contraseña de al menos 8 caracteres>
# Opcional: solo si el puerto 80 está ocupado
# HTTP_PORT=8080
```

Notas:

- `docker compose` falla al instante si falta `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `JWT_SECRET`,
  `COOKIE_DOMAIN` o `FRONT_URL` (`required variable ... is missing a value`).
- `DB_HOST`, `DB_PORT` y `VITE_API_URL` del `.env` no se usan en este compose: el backend usa
  `database:5432` dentro de la red de Compose y el frontend se compila con `/api`.
- `COOKIE_DOMAIN` y `FRONT_URL` deben coincidir con cómo entran las cajas (IP o nombre). Si las
  cajas usan `http://192.168.50.10`, usar `COOKIE_DOMAIN=192.168.50.10` y
  `FRONT_URL=http://192.168.50.10`. Para admitir varios orígenes, separarlos con coma en `FRONT_URL`.
- `COOKIE_SECURE=false` porque la LAN aislada opera por HTTP. Con `true` la cookie no se envía por
  HTTP y el login no persiste; activarlo solo cuando el sitio se sirva por HTTPS. Riesgo aceptado:
  en HTTP la cookie de sesión viaja sin cifrar dentro de la LAN aislada.
- `INITIAL_ADMIN_*` solo se usa si la base todavía no tiene ningún admin. Tras el primer arranque
  conviene vaciarlos (o cambiar la contraseña) y recrear el backend; no hay credenciales por defecto.
- Generar `JWT_SECRET` de 64 hex:
  - Linux/macOS/Git Bash: `openssl rand -hex 32`
  - PowerShell (5.1 y 7): `$b = New-Object 'byte[]' 32; [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); -join ($b | ForEach-Object { $_.ToString('x2') })`

`.env` está ignorado por git; no subirlo al repositorio ni compartirlo.

## 2. Levantar el stack

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

La primera vez construye las imágenes (`gomarket-backend` y `gomarket-frontend`) y crea el
volumen `gomarket_pg_data`. Verificar estado y salud:

```bash
docker compose -f docker-compose.prod.yml ps
curl http://127.0.0.1/health
# {"status":"ok"}
```

Logs si algo falla:

```bash
docker compose -f docker-compose.prod.yml logs -f backend
docker compose -f docker-compose.prod.yml logs -f database
```

## 3. Probar desde otra PC de la LAN

En un PC conectado al mismo switch (sin internet):

1. Abrir `http://192.168.50.10` en el navegador.
2. Iniciar sesión con el admin inicial.
3. Confirmar que el healthcheck responde: `http://192.168.50.10/health`.
4. Comprobar que PostgreSQL y el backend **no** responden desde la LAN
   (PowerShell: `Test-NetConnection 192.168.50.10 -Port 5432` y `-Port 8080` deben fallar).
5. Repetir el login desde una segunda PC y crear una venta de prueba.

## 4. Datos, volumen y reinicio

- Volumen: `gomarket_pg_data` (clave `pg_data` del compose, proyecto `gomarket`).
- `docker compose -f docker-compose.prod.yml down` detiene y quita los contenedores, pero **no**
  borra el volumen: los datos sobreviven a `down`, `restart` y reinicios del servidor.
- **No usar `down -v`** salvo que se quiera borrar la base de datos completa.
- Arranque automático: los contenedores usan `restart: unless-stopped`, así que vuelven solos
  cuando arranca el demonio de Docker. En Linux: `sudo systemctl enable --now docker`; en Windows,
  Docker Desktop debe iniciarse al iniciar sesión (ver `docs/lab-servidor.md`, sección 4).
- Respaldos: antes de actualizar o tocar la base, generar un respaldo (issue #115).
- Actualización: `git pull`, `docker compose -f docker-compose.prod.yml up -d --build` y
  verificar `/health`. Para volver atrás, hacer checkout del commit anterior y repetir el comando.
- Logs: Docker rota los logs de cada contenedor (`10 MB × 3`); ver
  `docker compose -f docker-compose.prod.yml logs`.

## 5. Diferencias con el laboratorio (`docker-compose.lab.yml`)

| Tema | Laboratorio (#110) | Producción (#113) |
| --- | --- | --- |
| Proyecto / contenedores | `gomarket-lab` / `gomarket_lab_*` | `gomarket` / `gomarket_*` |
| PostgreSQL | Publicado en `127.0.0.1:5432` (loopback) | Sin puerto publicado |
| Variables obligatorias | Las valida el backend al arrancar | Compose falla antes de crear contenedores |
| Imagen backend | `backend/Dockerfile` (toolchain Go, ~1 GB) | `backend/Dockerfile.prod` (multi-stage, Alpine, sin privilegios, ~51 MB) |
| Frontend | `frontend/Dockerfile.prod` + `frontend/nginx.conf` | Los mismos |
| Volumen | `gomarket-lab_pg_data_lab` | `gomarket_pg_data` |
| Logs | Sin límite | Rotación `10 MB × 3` por servicio |
| `GIN_MODE` | Por defecto (`debug`) | `release` |

Ambos stacks pueden coexistir en el mismo servidor si usan distinto `HTTP_PORT`.

## 6. Solución de problemas

| Síntoma | Causa probable | Acción |
| --- | --- | --- |
| `required variable ... is missing a value` | Falta una variable obligatoria en `.env` | Completarla en `.env` (ver sección 1) |
| `port is already allocated` en `80` | Otro servicio usa el puerto 80 | Definir `HTTP_PORT=8088` en `.env` y usar esa URL en las cajas |
| El login falla desde otra PC | `COOKIE_DOMAIN`/`FRONT_URL` con `localhost` | Ajustar ambos a la IP/nombre que usan las cajas y recrear el backend (`up -d`) |
| El backend reinicia en bucle | `JWT_SECRET` con menos de 32 caracteres o `INITIAL_ADMIN_*` incompleto | Revisar `docker compose -f docker-compose.prod.yml logs backend` y corregir `.env` |
| `frontend` no pasa el healthcheck | El backend aún no está sano | Esperar el `start_period` o revisar los logs del backend |
| La base quedó vacía tras `down` | Se ejecutó `down -v` | Restaurar el respaldo (issue #115) |
| No se puede conectar a PostgreSQL desde el servidor | Es intencional: no publica puertos | Usar `docker compose -f docker-compose.prod.yml exec database psql -U <DB_USER> -d <DB_NAME>` (con los valores del `.env`) |

## Verificación de aceptación (#113)

- [ ] `docker compose -f docker-compose.prod.yml up -d --build` levanta todo en un equipo limpio.
- [ ] `docker compose -f docker-compose.prod.yml ps` muestra los tres servicios `healthy`.
- [ ] Solo el frontend publica `HTTP_PORT`; PostgreSQL y backend no son alcanzables desde la LAN.
- [ ] La app funciona desde otra PC de la LAN (`http://192.168.50.10`).
- [ ] Los datos sobreviven a `down` (sin `-v`), `up` y un reinicio del servidor.
- [ ] Puertos, volumen y diferencias con el laboratorio quedaron documentados (este archivo).

Las casillas se marcan al validar en la oficina; la prueba local de escritorio cubre el levantamiento
del stack, el login vía Nginx y la persistencia tras `down`/`up`.
