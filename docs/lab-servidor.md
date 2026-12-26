# Servidor de laboratorio — GoMarket

Guía para levantar el stack completo (PostgreSQL + backend + frontend) en un equipo de prueba
antes de tocar el local (issue #110, Fase 0 del roadmap).

El stack de laboratorio usa `docker-compose.lab.yml`:

| Servicio | Imagen / build | Puerto en el servidor | Notas |
| --- | --- | --- | --- |
| `database` | `postgres:17.10-alpine` | `127.0.0.1:5432` | Solo loopback; volumen `gomarket-lab_pg_data_lab` |
| `backend` | `backend/Dockerfile` (Go 1.27.5) | interno `8080` | Sin publicación directa; lo proxea Nginx |
| `frontend` | `frontend/Dockerfile.prod` (Node 24 + Nginx 1.29) | `0.0.0.0:80` | Sirve `build/`, proxy `/api` y `/health` |

Los tres servicios usan `restart: unless-stopped` y healthchecks. No hay hot-reload ni
volúmenes de código: es una ejecución equivalente a producción, sin exponer PostgreSQL.

> El stack de producción vive en `docker-compose.prod.yml` y se documenta en
> [despliegue-produccion.md](despliegue-produccion.md). El laboratorio comparte con producción la
> imagen estática del frontend (`frontend/Dockerfile.prod` + `frontend/nginx.conf`).

## Requisitos

- **Linux recomendado**: Docker Engine 24+ con el plugin `docker compose` (`docker compose version`).
- **Alternativa Windows 11 Pro**: Docker Desktop con backend WSL 2 y "Start Docker Desktop when
  you sign in" activado si el equipo se usará como servidor de laboratorio.
- Puerto `80` libre (o definir `HTTP_PORT` en `.env`). El puerto `5432` solo se publica en
  `127.0.0.1`; si ya hay un PostgreSQL local, definir `DB_PUBLISH_PORT=5433`.
- IP fija o reserva DHCP para el servidor (ver `docs/red-local.md`, p. ej. `192.168.50.10`).

## 1. Configurar `.env`

En la raíz del repositorio:

```bash
cp .env.example .env
```

Editar `.env` con los valores del laboratorio:

```dotenv
DB_USER=postgres
DB_PASSWORD=<contraseña de laboratorio>
DB_NAME=pos_db
JWT_SECRET=<64 caracteres aleatorios, mínimo 32>
COOKIE_DOMAIN=192.168.50.10
COOKIE_SECURE=false
FRONT_URL=http://192.168.50.10
INITIAL_ADMIN_USER=<usuario admin inicial>
INITIAL_ADMIN_PASSWORD=<contraseña de al menos 8 caracteres>
# Opcionales
# HTTP_PORT=80
# DB_PUBLISH_PORT=5432
```

Notas:

- `DB_HOST`, `DB_PORT`, `VITE_API_URL` del `.env` no se usan en este compose: el backend
  usa `database:5432` dentro de la red de Compose y el frontend se compila con `/api`.
- `COOKIE_DOMAIN` y `FRONT_URL` deben coincidir con cómo entran las cajas (IP o nombre). Si las
  cajas usan `http://192.168.50.10`, `COOKIE_DOMAIN=192.168.50.10` y
  `FRONT_URL=http://192.168.50.10`. Para admitir varios orígenes, separarlos con coma en
  `FRONT_URL`.
- `INITIAL_ADMIN_*` solo se usa si la base está vacía y no existe ningún admin; para sembrar el
  primer administrador la primera vez. Luego se puede dejar vacío (y rotar la contraseña).
- Generar un `JWT_SECRET` de 64 hex, por ejemplo:
  - Linux/macOS: `openssl rand -hex 32`
  - PowerShell: `-join ((1..64) | ForEach-Object { '{0:x}' -f (Get-Random -Max 16) })`

`.env` está ignorado por git; no subirlo al repositorio.

## 2. Levantar el stack

```bash
docker compose -f docker-compose.lab.yml up -d --build
```

Verificar estado y salud:

```bash
docker compose -f docker-compose.lab.yml ps
curl http://127.0.0.1/health
# {"status":"ok"}
```

Logs si algo falla:

```bash
docker compose -f docker-compose.lab.yml logs -f backend
docker compose -f docker-compose.lab.yml logs -f database
```

## 3. Probar desde otra PC de la LAN

En un PC conectado al mismo switch (sin internet):

1. Abrir `http://192.168.50.10` en el navegador.
2. Iniciar sesión con el admin inicial.
3. Confirmar que el healthcheck responde: `http://192.168.50.10/health`.
4. Comprobar que PostgreSQL **no** responde desde la LAN
   (PowerShell: `Test-NetConnection 192.168.50.10 -Port 5432` debe fallar).
5. Repetir el login desde una segunda PC y crear una venta de prueba.

## 4. Datos, reinicio y arranque automático

- Los datos viven en el volumen Docker `gomarket-lab_pg_data_lab` y sobreviven a `restart`,
  `down` y reinicios del equipo.
- `docker compose -f docker-compose.lab.yml down` detiene y quita los contenedores, pero **no**
  borra el volumen. No usar `down -v` salvo que se quiera borrar la base de laboratorio.
- **Linux**: el demonio de Docker debe arrancar con el sistema:
  ```bash
  sudo systemctl enable --now docker
  ```
  Los contenedores con `restart: unless-stopped` vuelven solos al iniciar Docker.
- **Windows 11 Pro**: Docker Desktop debe iniciarse al iniciar sesión (Settings → General →
  Start Docker Desktop when you sign in); el equipo de laboratorio puede usar auto-login.
  Validar el reinicio completo en el laboratorio antes del piloto.
- Tras cambiar código: `git pull` y repetir `docker compose -f docker-compose.lab.yml up -d --build`.
- Antes de actualizar, respaldar la base (ver Fase 1, issue #115).

## 5. Solución de problemas

| Síntoma | Causa probable | Acción |
| --- | --- | --- |
| `port is already allocated` en `80` | Otro servicio usa el puerto 80 | Definir `HTTP_PORT=8088` en `.env` (y usar esa URL en las cajas) |
| `port is already allocated` en `127.0.0.1:5432` | PostgreSQL local en el servidor | Definir `DB_PUBLISH_PORT=5433` en `.env` |
| El login falla desde otra PC | `COOKIE_DOMAIN`/`FRONT_URL` con `localhost` | Ajustar ambos a la IP/nombre usado por las cajas y reiniciar backend |
| El backend reinicia en bucle | Falta variable o `JWT_SECRET` corto | Revisar `docker compose -f docker-compose.lab.yml logs backend` |
| `frontend` no pasa el healthcheck | Backend no sano aún | Esperar el `start_period` o revisar logs del backend |

## Verificación de aceptación (#110)

- [ ] `docker compose -f docker-compose.lab.yml up -d --build` funciona en un equipo limpio.
- [ ] El sistema responde tras reiniciar el servidor sin pasos manuales.
- [ ] Dos PCs de la LAN pueden iniciar sesión y vender a la vez.
- [ ] `/health` responde y PostgreSQL no está expuesto a la LAN.
- [ ] Versiones, puertos y comandos quedaron documentados (este archivo y `docker-compose.lab.yml`).

Las casillas se marcan al validar en la oficina; la prueba local de escritorio solo cubre el
levantamiento del stack.
