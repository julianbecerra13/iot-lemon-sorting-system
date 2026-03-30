# Arquitectura del Sistema

---

## Componentes

```
┌─────────────────────────────────────────────────────────────────┐
│                        Docker Compose                           │
│                                                                 │
│  ┌─────────────────────────────┐  ┌──────────────────────────┐  │
│  │  Contenedor: backend        │  │  Contenedor: simulator   │  │
│  │                             │  │                          │  │
│  │  Go + Gin                   │  │  Go (net/http)           │  │
│  │  Puerto 8080                │  │                          │  │
│  │                             │  │  Genera eventos falsos   │  │
│  │  ┌─────────┐ ┌───────────┐ │  │  cada 2-5 segundos       │  │
│  │  │ API REST│ │ WebSocket │ │  │                          │  │
│  │  │ Handler │ │ Hub       │ │  │  POST ──────────────────────▶│
│  │  └────┬────┘ └─────┬─────┘ │  │  http://backend:8080     │  │
│  │       │            │       │  │  /api/events              │  │
│  │  ┌────▼────────────▼─────┐ │  └──────────────────────────┘  │
│  │  │   MemoryStore         │ │                                 │
│  │  │   (sync.RWMutex)      │ │                                 │
│  │  │   events []Event      │ │                                 │
│  │  └───────────────────────┘ │                                 │
│  │                             │                                 │
│  │  ┌───────────────────────┐ │                                 │
│  │  │ Go Templates + Static│ │                                 │
│  │  │ Dashboard HTML/CSS/JS │ │                                 │
│  │  └───────────────────────┘ │                                 │
│  └─────────────────────────────┘                                │
└─────────────────────────────────────────────────────────────────┘
         │              │
    Puerto 8080    WebSocket
    mapeado al     push a
    host           navegador
         │              │
         ▼              ▼
    ┌─────────────────────┐
    │  Navegador          │
    │  Dashboard          │
    │  http://localhost    │
    │  :8080              │
    └─────────────────────┘
```

---

## Modulos del backend

### models/event.go

Define las estructuras de datos compartidas:

- **Event**: un limon clasificado con ID, timestamp, categoria, nivel de sensor, velocidad y estado
- **EventInput**: lo que llega en el POST (sin ID ni timestamp, los asigna el servidor)
- **Stats**: conteos acumulados + estado actual del sistema

### store/memory.go

Almacenamiento en memoria protegido con `sync.RWMutex`:

- `AddEvent()` — agrega evento, asigna ID y timestamp, actualiza estado global
- `GetEvents(limit)` — devuelve los ultimos N eventos (mas reciente primero)
- `GetStats()` — recorre todos los eventos y cuenta por categoria

El mutex permite lecturas concurrentes (RLock) y bloquea solo para escrituras (Lock).

### ws/hub.go

Hub de WebSocket que mantiene conexiones activas:

- `Register()` — agrega una conexion al mapa
- `Unregister()` — elimina y cierra la conexion
- `Broadcast()` — envia un mensaje a todos los clientes conectados

Si un cliente falla al recibir, se elimina automaticamente.

### handlers/api.go

Todos los endpoints en un solo archivo:

| Handler | Ruta | Funcion |
|---|---|---|
| `PostEvent` | POST /api/events | Valida, guarda, broadcast |
| `GetEvents` | GET /api/events | Lista eventos recientes |
| `GetStats` | GET /api/stats | Conteos actuales |
| `Dashboard` | GET / | Renderiza HTML con datos iniciales |
| `HandleWebSocket` | GET /ws | Upgrade a WebSocket |
| `Health` | GET /health | Healthcheck para Docker |

### main.go

Punto de entrada. Crea las dependencias (store, hub, api), configura el router de Gin, registra las rutas y arranca el servidor.

---

## Comunicacion entre componentes

```
Simulador/ESP32                Backend                    Dashboard
      │                           │                           │
      │  HTTP POST JSON           │                           │
      ├──────────────────────────▶│                           │
      │                           │                           │
      │  HTTP 201 + Event JSON    │                           │
      │◀──────────────────────────┤                           │
      │                           │                           │
      │                           │  WebSocket JSON           │
      │                           ├──────────────────────────▶│
      │                           │  {type, stats, events}    │
      │                           │                           │
```

- **Simulador/ESP32 → Backend**: HTTP POST con JSON. Sin estado, sin sesion, sin autenticacion.
- **Backend → Dashboard**: WebSocket push. El backend envia las estadisticas completas y los ultimos 15 eventos cada vez que llega un evento nuevo.
- **Dashboard → Backend**: Solo la conexion WebSocket inicial (GET /ws upgrade). No envia datos de vuelta.

---

## Decisiones tecnicas y justificacion

### Go + Gin (no Node.js, no Python)

- Binario unico sin dependencias de runtime
- Compilacion rapida
- Buen soporte para concurrencia (goroutines para WebSocket)
- Imagen Docker minima (8 MB)
- Curva de aprendizaje razonable para un proyecto academico

### Almacenamiento en memoria (no base de datos)

- Cero configuracion
- Suficiente para una demo de 30-60 minutos
- Elimina dependencias externas (no necesita PostgreSQL, MySQL, etc.)
- Facil de migrar a SQLite despues sin cambiar la interfaz

### WebSocket (no polling, no SSE)

- Actualizacion instantanea del dashboard
- Menos trafico que polling (no hay requests cada N segundos)
- Soporte nativo en todos los navegadores modernos
- gorilla/websocket es el estandar en Go

### HTTP POST (no MQTT)

- El ESP32 tiene soporte HTTP nativo
- No requiere broker MQTT adicional (menos infraestructura)
- Mas facil de probar con curl
- Para un prototipo con un solo dispositivo, MQTT es sobreingenieria

### Barreras IR escalonadas (no ultrasonico)

- Deteccion digital (si/no) en vez de analogica (distancia)
- No afectada por vibracion de la banda
- No requiere calibracion matematica
- Lectura en <1ms (el ultrasonico necesita ~30ms)
- Mas confiable para objetos esfericos pequenos en movimiento
- Documentado en [analisis-critico.md](analisis-critico.md)

### 1 servo con 3 posiciones (no 2 servos con compuertas)

- Menor complejidad mecanica
- Un solo componente a controlar
- Tres angulos (0, 45, 90 grados) desvian a tres canales
- El SG90 es el servo mas barato y disponible

### Docker Compose (no Kubernetes, no deploy manual)

- Un comando levanta todo: `docker compose up`
- Reproducible en cualquier maquina con Docker
- Healthcheck integrado
- Resolucion de nombres entre contenedores (simulator → backend)
- Apropiado para el scope del proyecto

### JavaScript vanilla (no React, no Vue)

- ~50 lineas de JS para el WebSocket y actualizacion del DOM
- Sin build step, sin node_modules, sin bundler
- Cualquier estudiante puede leerlo y entenderlo
- Go templates renderizan el HTML inicial con datos del servidor

---

## Tamano de las imagenes Docker

| Imagen | Tamano |
|---|---|
| backend | ~8 MB |
| simulador | ~6 MB |

Logrado con multi-stage build: Go Alpine para compilar, Alpine puro para ejecutar. Los binarios se compilan con `-ldflags="-s -w"` para eliminar simbolos de debug.
