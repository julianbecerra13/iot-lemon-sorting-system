# Flujo del Sistema

---

## Flujo actual (modo simulacion)

Este es el flujo que funciona ahora, sin hardware fisico.

```
┌───────────────┐       ┌───────────────┐       ┌───────────────┐
│  SIMULADOR    │       │   BACKEND     │       │  DASHBOARD    │
│  (Go)         │       │   (Go + Gin)  │       │  (HTML + JS)  │
└───────┬───────┘       └───────┬───────┘       └───────┬───────┘
        │                       │                       │
        │  1. Genera evento     │                       │
        │     aleatorio         │                       │
        │     (small/med/large) │                       │
        │                       │                       │
        ├──POST /api/events────▶│                       │
        │   {category, sensor,  │                       │
        │    speed, status}     │                       │
        │                       │  2. Valida evento     │
        │                       │  3. Guarda en memoria │
        │                       │  4. Calcula stats     │
        │                       │                       │
        │                       ├──WebSocket push──────▶│
        │                       │  {stats + events}     │
        │                       │                       │  5. Actualiza
        │                       │                       │     contadores
        │                       │                       │     tabla
        │                       │                       │     velocidad
        │                       │                       │
        │  6. Espera 2-5s       │                       │
        │  7. Repite desde 1    │                       │
        │                       │                       │
```

### Paso a paso

1. El simulador genera un evento con categoria aleatoria (30% pequeno, 45% mediano, 25% grande)
2. Envia HTTP POST al backend con el JSON del evento
3. El backend valida los campos (categoria, sensor_level)
4. Guarda el evento en memoria y recalcula estadisticas
5. Envia las estadisticas actualizadas a todos los dashboards via WebSocket
6. El dashboard actualiza contadores, tabla y barra de velocidad sin recargar
7. El simulador espera 2-5 segundos y repite

---

## Flujo real (con hardware)

Este es el flujo cuando la banda transportadora esta construida y el ESP32 esta conectado.

```
┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐
│  LIMON   │   │ SENSORES │   │  ESP32   │   │ BACKEND  │   │DASHBOARD │
│  en banda│   │  IR x4   │   │          │   │          │   │          │
└────┬─────┘   └────┬─────┘   └────┬─────┘   └────┬─────┘   └────┬─────┘
     │              │              │              │              │
     │  1. Pasa por │              │              │              │
     │     sensores │              │              │              │
     │              │              │              │              │
     │         2. Barrera de       │              │              │
     │            presencia se     │              │              │
     │            interrumpe       │              │              │
     │              │              │              │              │
     │              ├──señal──────▶│              │              │
     │              │              │              │              │
     │         3. Barreras de      │              │              │
     │            altura indican   │              │              │
     │            tamano           │              │              │
     │              │              │              │              │
     │              ├──3 señales──▶│              │              │
     │              │              │  4. Clasifica│              │
     │              │              │     segun    │              │
     │              │              │     barreras │              │
     │              │              │     cortadas │              │
     │              │              │              │              │
     │              │              │  5. Espera   │              │
     │              │              │     tiempo   │              │
     │              │              │     calculado│              │
     │              │              │              │              │
     │              │              │  6. Activa   │              │
     │              │              │     servo    │              │
     │              │              │     (posicion│              │
     │              │              │      segun   │              │
     │              │              │      tamano) │              │
     │              │              │              │              │
     │  ←─── limon desviado ──────│              │              │
     │       al canal correcto    │              │              │
     │              │              │              │              │
     │              │              ├──HTTP POST──▶│              │
     │              │              │  {category,  │              │
     │              │              │   sensor,    │  7. Guarda   │
     │              │              │   speed}     │     evento   │
     │              │              │              │              │
     │              │              │              ├──WebSocket──▶│
     │              │              │              │   push       │  8. Muestra
     │              │              │              │              │     en vivo
```

### Paso a paso

1. Un limon entra a la banda transportadora
2. La barrera IR de presencia detecta que algo esta pasando
3. Las 3 barreras IR a diferentes alturas indican cuales se cortaron
4. El ESP32 lee los 3 pines digitales y clasifica:
   - Solo barrera baja → pequeno (sensor_level: 1)
   - Baja + media → mediano (sensor_level: 2)
   - Las 3 → grande (sensor_level: 3)
5. Espera el tiempo calculado para que el limon llegue al servo
6. Activa el servo en la posicion correspondiente al tamano
7. Envia HTTP POST al backend con los datos del evento
8. El backend guarda, recalcula y empuja al dashboard via WebSocket

### Diferencia clave

| Aspecto | Simulacion | Hardware real |
|---|---|---|
| Origen del evento | Generado aleatoriamente | Detectado por sensores |
| Clasificacion | Aleatoria (30/45/25%) | Basada en barreras IR cortadas |
| Desvio fisico | No existe | Servo mueve limon al canal |
| Calibracion | No necesaria | Requiere ajuste con limones reales |
| Confiabilidad | 100% (datos inventados) | Depende de sensores y mecanica |

### Que NO cambia entre simulacion y hardware

- El formato JSON del evento es identico
- El endpoint del backend es el mismo
- El dashboard funciona igual
- La logica del backend no se modifica

El simulador fue disenado para producir exactamente los mismos datos que produciria el ESP32 real.

---

## Flujo del WebSocket

```
Dashboard abre conexion
        │
        ▼
   GET /ws (upgrade)
        │
        ▼
   Servidor registra cliente
        │
        ▼
   Envia estado inicial ──────▶ Dashboard muestra datos actuales
        │
        │
   (llega un POST /api/events)
        │
        ▼
   Servidor hace broadcast ────▶ Dashboard actualiza en vivo
        │
        │
   (cliente cierra pestaña)
        │
        ▼
   Servidor desregistra cliente
```

Si el WebSocket se desconecta, el JavaScript del dashboard reintenta la conexion automaticamente cada 2 segundos.
