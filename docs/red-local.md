# Red local aislada — GoMarket

Documento de referencia para la red del local: un solo minimarket con varias cajas, servidor
local y red cableada aislada de internet (issue #109, Fase 0 del roadmap).

> Estado: **propuesta para validar en la oficina**. Los valores de IP y nombres son los
> acordados; los datos de hardware real se completan durante la prueba de laboratorio (#111).

## Decisiones acordadas

| Tema | Decisión |
| --- | --- |
| Alcance | 1 local, varias cajas (2-3 en el piloto) |
| Instalación | Todo local: PostgreSQL + backend + frontend en un servidor del local |
| Red | LAN cableada aislada; sin internet para vender |
| Comprobante | Ticket interno por ahora; boleta electrónica SII queda como opcional futuro |
| Hardware | Ya existe (PCs, impresora térmica, lector, cajón); se prueba primero en la oficina |

## Topología

```text
[PC Caja 1]   [PC Caja 2]   [PC Caja 3]
.21           .22           .23
     \             |             /
      \      Switch gigabit    /
       \           |           /
        [Mini PC servidor]
        PostgreSQL + Backend + Frontend (Caddy/Nginx)
        IP fija .10  |  respaldo en SSD/USB
                |
        [Router sin salida a internet]
                |
        [UPS: servidor + switch + router]
```

- Las cajas solo necesitan el navegador apuntando a `http://192.168.50.10`.
- El servidor no depende de internet ni de servicios en la nube.
- El router no se conecta al WAN durante la operación; solo se usa para la LAN (o se reemplaza
  por un switch administrable).

## Plan de IPs

| Equipo | IP | Asignación | Notas |
| --- | --- | --- | --- |
| Router / gateway | `192.168.50.1` | Fija | Sin WAN; DHCP solo con reservas |
| Servidor GoMarket | `192.168.50.10` | Fija en la interfaz + reserva DHCP | PostgreSQL, backend, frontend |
| PC Caja 1 | `192.168.50.21` | Reserva DHCP por MAC | Navegador en kiosco |
| PC Caja 2 | `192.168.50.22` | Reserva DHCP por MAC | Navegador en kiosco |
| PC Caja 3 | `192.168.50.23` | Reserva DHCP por MAC | Navegador en kiosco |
| Impresoras / periféricos | — | USB locales en cada caja | No usan red |

Reglas:

- El servidor debe tener IP fija (no solo reserva DHCP) para que las cajas siempre lo encuentren.
- Las reservas DHCP usan la MAC de la interfaz cableada de cada PC.
- Rango DHCP dinámico acotado (p. ej. `.100-.150`) para equipos invitados de prueba; nunca
  para cajas ni servidor.
- Documentar la MAC de cada PC en la etiqueta del equipo.

## Configuración de red

### Router / switch

- Desactivar Wi-Fi si no se usa; si se usa, en red separada para administración.
- Sin reenvío de puertos ni DMZ hacia el servidor.
- Uplink a internet desconectado durante la operación normal.
- Switch gigabit para servidor y cajas; cables certificados y etiquetados.

### Firewall del servidor

- Solo se publican a la LAN los puertos **80/443** (frontend + proxy `/api` y `/health`).
- PostgreSQL (`5432`), backend (`8080`) y cualquier puerto de administración quedan escuchando
  solo en `localhost` o en la interfaz interna del servidor, nunca expuestos a la LAN.
- Regla de firewall del SO: permitir entrada 80/443 desde `192.168.50.0/24`; denegar el resto.
- El tráfico entre cajas y servidor no sale del switch.

### Reloj (NTP)

- Referencia: el servidor local (`192.168.50.10`) o el router.
- Todas las PCs y el servidor usan la misma fuente; sin internet, el servidor sirve la hora
  desde su reloj (mantenido por la batería/RTC del equipo y la UPS).
- Verificar que la diferencia de hora entre equipos sea menor a 1 minuto: importa para JWT,
  fechas de ventas y cierres de caja.
- En Windows las cajas pueden usar `w32tm /config /manualpeerlist:192.168.50.10 /syncfromflags:manual /update`
  (o el router si actúa como servidor NTP).

## Verificación (checklist de laboratorio)

- [ ] Dos PCs de prueba hacen `ping 192.168.50.10`.
- [ ] Las dos PCs abren el sistema en el navegador (`http://192.168.50.10`).
- [ ] El servidor responde con el cable de internet desconectado.
- [ ] PostgreSQL no responde desde las PCs (`Test-NetConnection 192.168.50.10 -Port 5432` falla).
- [ ] Todos los equipos muestran la misma hora (±1 minuto).
- [ ] Una PC fuera de la LAN no alcanza el servidor ni sus puertos.
- [ ] Las IPs coinciden con la tabla y quedaron anotadas (MAC + equipo).
- [ ] El servidor arranca y vuelve a responder tras un reinicio.

## Pendiente de completar en la oficina

- [ ] Marca/modelo de router y switch.
- [ ] MAC de cada PC de caja y del servidor.
- [ ] Instalación de NTP local (servidor o router).
- [ ] Prueba de firewall desde una PC fuera de la LAN.
- [x] Proxy del servidor definido: **Nginx** (frontend estático + proxy `/api` y `/health`; ver
  [despliegue-produccion.md](despliegue-produccion.md)).
