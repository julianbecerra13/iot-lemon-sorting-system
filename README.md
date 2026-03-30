# Banda Transportadora Automatizada para Clasificacion de Limones

Sistema de clasificacion y conteo de limones por tamano mediante sensores digitales, con monitoreo IoT a traves de un dashboard web en tiempo real.

Proyecto academico de ingenieria mecatronica.

---

## Que hace el sistema

Una banda transportadora mueve limones. Al pasar por una zona de sensores, el sistema detecta el tamano del limon (pequeno, mediano o grande), activa un mecanismo de desvio para clasificarlo, y envia el evento a un servidor que lo muestra en un dashboard web en tiempo real.

```
Limon en banda → Sensores IR detectan tamano → ESP32 clasifica
    → Servo desvia al canal correcto → Evento enviado por HTTP
    → Backend lo registra → Dashboard se actualiza via WebSocket
```

---

## Arquitectura

```
┌─────────────────┐         ┌──────────────────┐         ┌─────────────────┐
│   ESP32 / Sim   │──HTTP──▶│  Backend (Go)    │──WS───▶│   Dashboard     │
│                 │  POST   │  Gin + SQLite*   │  push   │  Go Templates   │
│  Sensores IR    │         │  Puerto 8080     │         │  WebSocket JS   │
│  Motor + Servo  │         │                  │         │                 │
└─────────────────┘         └──────────────────┘         └─────────────────┘
                                    │
                            Almacenamiento
                            en memoria (RAM)
```

*Almacenamiento actual en memoria. Preparado para migrar a SQLite.

---

## Estructura del proyecto

```
.
├── backend/
│   ├── main.go              # Punto de entrada, rutas
│   ├── handlers/api.go      # Endpoints REST + WebSocket + Dashboard
│   ├── models/event.go      # Estructuras de datos
│   ├── store/memory.go      # Almacenamiento en memoria
│   ├── ws/hub.go            # Hub WebSocket (broadcast)
│   ├── templates/           # HTML del dashboard
│   ├── static/              # CSS
│   └── Dockerfile
├── simulator/
│   ├── main.go              # Generador de eventos falsos
│   └── Dockerfile
├── docs/
│   ├── ARQUITECTURA.md      # Decisiones tecnicas
│   ├── FLUJO_SISTEMA.md     # Flujos simulado y real
│   ├── GUIA_HARDWARE.md     # Integracion con ESP32
│   └── analisis-critico.md  # Analisis de sensores y hardware
├── docker-compose.yml       # Orquestacion de servicios
├── run.sh                   # Levantar todo con un comando
├── stop.sh                  # Detener todo
└── README.md
```

---

## Requisitos

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) instalado y corriendo
- Bash disponible (Git Bash en Windows, terminal nativa en Linux/Mac)
- Puerto 8080 libre

---

## Como ejecutar

### Opcion 1: Un solo comando (recomendado)

```bash
bash run.sh
```

Esto hace automaticamente:
1. Compila backend y simulador en contenedores Docker
2. Levanta ambos servicios
3. Espera a que el backend este listo
4. Abre el dashboard en el navegador
5. Muestra logs en vivo en la terminal

Para detener:

```bash
bash stop.sh
```

### Opcion 2: Docker Compose manual

```bash
docker compose up --build
```

Luego abrir `http://localhost:8080` en el navegador.

### Opcion 3: Sin Docker (desarrollo local)

Terminal 1 (backend):
```bash
cd backend
go run .
```

Terminal 2 (simulador):
```bash
cd simulator
go run .
```

Dashboard en `http://localhost:8080`.

---

## API REST

### POST /api/events

Registrar un limon clasificado.

```bash
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "category": "medium",
    "sensor_level": 2,
    "belt_speed": 75,
    "system_status": "running"
  }'
```

Respuesta (201 Created):
```json
{
  "id": 1,
  "timestamp": "2026-03-29T21:25:17-06:00",
  "category": "medium",
  "sensor_level": 2,
  "belt_speed": 75,
  "system_status": "running"
}
```

### GET /api/stats

Obtener conteos actuales.

```bash
curl http://localhost:8080/api/stats
```

Respuesta:
```json
{
  "count_small": 3,
  "count_medium": 5,
  "count_large": 2,
  "total": 10,
  "belt_speed": 75,
  "system_status": "running"
}
```

### GET /api/events?limit=10

Ultimos eventos registrados.

```bash
curl http://localhost:8080/api/events?limit=5
```

### GET /health

Verificar que el backend esta vivo.

```bash
curl http://localhost:8080/health
```

### WebSocket ws://localhost:8080/ws

Conexion para recibir actualizaciones en tiempo real. El servidor envia JSON con stats y eventos cada vez que llega un evento nuevo.

---

## Dashboard

El dashboard muestra:

- **Contadores** por categoria: pequenos, medianos, grandes y total
- **Barra de velocidad** de la banda transportadora
- **Estado del sistema**: running / stopped / desconectado
- **Tabla de eventos recientes** con hora, categoria, nivel de sensor y velocidad
- **Actualizacion en tiempo real** via WebSocket (sin recargar pagina)
- **Reconexion automatica** si se pierde la conexion

---

## Modo simulacion

El simulador genera eventos falsos con distribucion realista:
- 30% limones pequenos (sensor nivel 1)
- 45% limones medianos (sensor nivel 2)
- 25% limones grandes (sensor nivel 3)

Intervalo configurable entre eventos (default: 2-5 segundos).

```bash
# Opciones del simulador
./banda-simulator -url http://localhost:8080/api/events -min 1 -max 3 -speed 80
```

El simulador permite demostrar el sistema completo sin hardware fisico.

---

## Integracion con ESP32 (hardware real)

Cuando el hardware este listo, el ESP32 reemplaza al simulador enviando el mismo JSON:

```json
{
  "category": "small",
  "sensor_level": 1,
  "belt_speed": 75,
  "system_status": "running"
}
```

Al endpoint: `POST http://<IP_DEL_SERVIDOR>:8080/api/events`

Ver [docs/GUIA_HARDWARE.md](docs/GUIA_HARDWARE.md) para detalles de integracion.

---

## Componentes de hardware propuestos

| Componente | Modelo | Funcion |
|---|---|---|
| Microcontrolador | ESP32 DevKit V1 | Control general + WiFi |
| Sensor presencia | Barrera IR (beam break) | Detectar paso de limon |
| Sensor tamano | 3 barreras IR escalonadas | Clasificar por altura |
| Motor banda | DC 12V + L298N | Mover la banda |
| Clasificador | Servo SG90 (3 posiciones) | Desviar al canal correcto |
| Alimentacion | Fuente 12V 2A | Motor + regulador para ESP32 |

Presupuesto estimado de electronica: ~$27-37 USD.

Ver [docs/analisis-critico.md](docs/analisis-critico.md) para justificacion de cada decision.

---

## Limitaciones conocidas

- **Almacenamiento en memoria**: los datos se pierden al reiniciar el backend
- **Sin autenticacion**: cualquiera en la red puede enviar eventos
- **Sin validacion de BeltSpeed y SystemStatus**: acepta valores fuera de rango
- **Eventos crecen sin limite**: en sesiones muy largas puede consumir memoria
- **WebSocket sin ping/pong**: conexiones zombi posibles si se cae la red
- **Clasificacion por barreras IR requiere calibracion fisica** con limones reales

---

## Mejoras posibles

- [ ] Migrar almacenamiento a SQLite
- [ ] Validar BeltSpeed (0-100) y SystemStatus (running/stopped)
- [ ] Limitar slice de eventos (mantener ultimos 1000)
- [ ] Agregar ping/pong en WebSocket
- [ ] Autenticacion basica con API key
- [ ] Graficas de tendencia en el dashboard
- [ ] Exportar datos a CSV
- [ ] Control remoto de velocidad de banda desde el dashboard

---

## Uso en presentacion

### Plan A: Demo completa (hardware + software)
1. Banda transportadora funcionando con limones reales
2. Dashboard en proyector mostrando clasificacion en vivo
3. Explicar arquitectura y decisiones tecnicas

### Plan B: Demo parcial (solo software)
1. Ejecutar `bash run.sh`
2. Dashboard se actualiza automaticamente con datos simulados
3. Mostrar API con curl en otra terminal
4. Explicar firmware y hardware con documentacion y diagramas

### Plan C: Respaldo total
1. Video pregrabado del sistema funcionando
2. Dashboard con datos simulados en vivo
3. Documentacion tecnica impresa

**Recomendacion**: siempre grabar un video de prueba antes del dia de la presentacion.

---

## Documentacion tecnica

- [Arquitectura del sistema](docs/ARQUITECTURA.md)
- [Flujo del sistema](docs/FLUJO_SISTEMA.md)
- [Guia de integracion con hardware](docs/GUIA_HARDWARE.md)
- [Analisis critico de sensores y decisiones](docs/analisis-critico.md)

---

## Tecnologias

| Capa | Tecnologia |
|---|---|
| Backend | Go 1.21 + Gin |
| Dashboard | Go Templates + CSS + JavaScript (vanilla) |
| Tiempo real | WebSocket (gorilla/websocket) |
| Simulador | Go (net/http) |
| Contenedores | Docker + Docker Compose |
| Firmware | Arduino/C++ para ESP32 (pendiente) |
