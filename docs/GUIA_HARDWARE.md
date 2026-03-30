# Guia de Integracion con Hardware (ESP32)

Esta guia explica como conectar el hardware real con el backend del sistema.

---

## Que hace el sistema fisico

1. Un **motor DC** mueve la banda transportadora
2. Un limon entra a la banda y pasa por una zona de sensores
3. Una **barrera IR de presencia** detecta que algo esta pasando
4. **3 barreras IR a diferentes alturas** determinan el tamano:
   - Solo barrera baja cortada → pequeno
   - Barrera baja + media cortadas → mediano
   - Las 3 cortadas → grande
5. El **ESP32** procesa esta informacion y clasifica el limon
6. Un **servo** desvia el limon al canal correspondiente
7. El ESP32 envia un **HTTP POST** al backend con los datos del evento
8. El **dashboard** se actualiza automaticamente

---

## Que debe enviar el ESP32

Un JSON al endpoint del backend cada vez que clasifica un limon.

### Endpoint

```
POST http://<IP_DEL_SERVIDOR>:8080/api/events
Content-Type: application/json
```

Si el backend corre en la misma red local (lo mas comun en un prototipo), la IP sera algo como `192.168.1.100`. Si corre en la misma computadora con Docker, sera `localhost`.

### JSON del evento

```json
{
  "category": "medium",
  "sensor_level": 2,
  "belt_speed": 75,
  "system_status": "running"
}
```

### Campos

| Campo | Tipo | Valores | Obligatorio |
|---|---|---|---|
| `category` | string | `"small"`, `"medium"`, `"large"` | Si |
| `sensor_level` | int | `1`, `2`, `3` | Si |
| `belt_speed` | int | `0` a `100` (% PWM del motor) | No (default: ultimo valor) |
| `system_status` | string | `"running"`, `"stopped"` | No (default: ultimo valor) |

### Respuesta exitosa

```
HTTP 201 Created
```

```json
{
  "id": 42,
  "timestamp": "2026-03-29T21:25:17-06:00",
  "category": "medium",
  "sensor_level": 2,
  "belt_speed": 75,
  "system_status": "running"
}
```

### Respuesta de error

```
HTTP 400 Bad Request
```

```json
{
  "error": "category debe ser small, medium o large"
}
```

---

## Ejemplo de codigo para ESP32 (Arduino)

```cpp
#include <WiFi.h>
#include <HTTPClient.h>

const char* WIFI_SSID = "TU_RED";
const char* WIFI_PASS = "TU_PASSWORD";
const char* BACKEND_URL = "http://192.168.1.100:8080/api/events";

void enviarEvento(const char* categoria, int nivelSensor, int velocidad) {
    if (WiFi.status() != WL_CONNECTED) return;

    HTTPClient http;
    http.begin(BACKEND_URL);
    http.addHeader("Content-Type", "application/json");

    String json = "{\"category\":\"" + String(categoria) +
                  "\",\"sensor_level\":" + String(nivelSensor) +
                  ",\"belt_speed\":" + String(velocidad) +
                  ",\"system_status\":\"running\"}";

    int codigo = http.POST(json);

    if (codigo == 201) {
        Serial.println("Evento enviado OK");
    } else {
        Serial.printf("Error enviando evento: %d\n", codigo);
    }

    http.end();
}
```

---

## Que cambiar cuando se use hardware real

### 1. IP del backend

En el firmware del ESP32, cambiar `BACKEND_URL` a la IP real del servidor:

```cpp
// Ejemplo: computadora en la misma red WiFi
const char* BACKEND_URL = "http://192.168.1.100:8080/api/events";
```

Para encontrar la IP del servidor:
- **Windows**: abrir CMD y ejecutar `ipconfig`
- **Linux/Mac**: ejecutar `ifconfig` o `ip addr`

### 2. Red WiFi

El ESP32 y la computadora con el backend deben estar en la **misma red WiFi**.

```cpp
const char* WIFI_SSID = "Nombre_de_tu_red";
const char* WIFI_PASS = "password_de_tu_red";
```

### 3. Calibrar alturas de sensores

Las alturas de las barreras IR dependen del tamano real de los limones. Procedimiento:

1. Medir 10 limones con un vernier/calibrador
2. Anotar los diametros
3. Definir rangos: pequeno < X cm, mediano X-Y cm, grande > Y cm
4. Ajustar las alturas fisicas de las barreras IR

### 4. Calibrar tiempo de desvio

El tiempo entre deteccion y activacion del servo depende de:
- Distancia fisica entre sensor y servo
- Velocidad de la banda

```cpp
// Medir con regla y cronometro, luego ajustar:
const float DISTANCIA_SENSOR_A_SERVO_CM = 20.0;
const float VELOCIDAD_BANDA_CM_S = 10.0;
unsigned long tiempoEspera = (DISTANCIA_SENSOR_A_SERVO_CM / VELOCIDAD_BANDA_CM_S) * 1000;
```

### 5. Detener el simulador

Cuando el hardware real este conectado, ya no necesitas el simulador. Levanta solo el backend:

```bash
docker compose up backend --build -d
```

O sin Docker:

```bash
cd backend && go run .
```

---

## Diagrama de conexion ESP32

```
ESP32 DevKit V1
├── GPIO 4  ← Barrera IR presencia (digital)
├── GPIO 16 ← Barrera IR baja - 3cm (digital)
├── GPIO 17 ← Barrera IR media - 5cm (digital)
├── GPIO 18 ← Barrera IR alta - 7cm (digital)
├── GPIO 25 → Servo SG90 (PWM)
├── GPIO 26 → L298N IN1 (motor)
├── GPIO 27 → L298N IN2 (motor)
├── GPIO 14 → L298N ENA (PWM velocidad)
├── 3.3V    → Alimentacion sensores IR
├── GND     → GND comun
└── WiFi    → Conexion al backend
```

**Importante**: El motor y el servo se alimentan desde la fuente de 12V/5V, NO desde el ESP32. El ESP32 solo envia senales de control. Usar un capacitor de 470uF en la alimentacion del ESP32 para protegerlo de caidas de voltaje cuando el motor arranca.

---

## Verificar que funciona

1. Subir firmware al ESP32
2. Abrir monitor serial (115200 baud)
3. Verificar que se conecta al WiFi
4. Verificar que envia eventos al backend
5. Abrir dashboard y ver los eventos en tiempo real

Si el ESP32 no puede conectar al backend:
- Verificar que estan en la misma red WiFi
- Verificar que el firewall no bloquea el puerto 8080
- Probar con `curl` desde otra computadora en la misma red
