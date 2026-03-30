# Análisis Crítico del Sistema de Clasificación de Limones

## Documento de decisiones técnicas para prototipo universitario

---

## 1. CÓMO SE DETECTA EXACTAMENTE UN LIMÓN

### El problema real
Un sensor no "sabe" que hay un limón. Solo detecta que algo interrumpió una señal.

### Solución: Sensor infrarrojo de barrera (beam break)

```
        Banda (vista lateral)
        =========================>  dirección de movimiento

   [Emisor IR] --------haz-------> [Receptor IR]
        |                                |
        |         (limón pasa)           |
        |       ____                     |
        |      /    \                    |
   -----+-----( limón )--------haz-cortado
              \____/
        |                                |
   [montado en un lado]        [montado en el otro lado]
```

**Cómo funciona:**
- Un LED infrarrojo emite un haz continuo hacia un fototransistor al otro lado de la banda.
- Cuando un limón pasa, corta el haz.
- El ESP32 detecta la caída de señal en el pin digital: HIGH → LOW.
- Cuando el limón termina de pasar, la señal vuelve: LOW → HIGH.

**Componente concreto:** Sensor de barrera IR tipo "break beam" (como el Adafruit #2167)
o más barato: un LED IR 940nm + fototransistor IR montados uno frente al otro.

**Por qué NO usar el FC-51 (sensor IR de obstáculo reflexivo):**
- El FC-51 depende de que el objeto REFLEJE la luz IR de vuelta.
- Un limón verde/amarillo tiene superficie irregular y color variable.
- La reflectividad cambia con la humedad del limón.
- Distancia de detección muy corta y poco confiable (~2-30cm ajustable, pero errático).
- En un prototipo real, va a fallar de forma intermitente.

**Decisión:** Usar barrera IR (emisor + receptor separados) en lugar de reflexivo.
Costo: ~$1 USD. Confiabilidad: alta.

---

## 2. CÓMO ESTIMAR TAMAÑO SIN VISIÓN ARTIFICIAL

### Opción A: Sensor ultrasónico desde arriba (HC-SR04)

```
   [HC-SR04 apuntando hacia abajo]
         |
         |  distancia_base = 15cm (sin limón)
         |
         |  distancia_medida = 10cm (con limón grande)
         |  distancia_medida = 12cm (con limón pequeño)
         |
   ======|========= banda =========
         |
       (limón)
```

**Cálculo:**
```
diametro_estimado = distancia_base - distancia_medida
```

Si la base es 15cm y mide 10cm → el limón tiene ~5cm de alto.

### Opción B: Múltiples barreras IR a diferentes alturas (MÁS CONFIABLE)

```
   Vista frontal de la banda:

   Barrera 3 (alta):    [E]---h=7cm---[R]   solo limones grandes la cortan
   Barrera 2 (media):   [E]---h=5cm---[R]   medianos y grandes la cortan
   Barrera 1 (baja):    [E]---h=3cm---[R]   todos los limones la cortan

   ================================= banda
```

**Lógica de clasificación:**

| Barrera 1 | Barrera 2 | Barrera 3 | Clasificación |
|-----------|-----------|-----------|---------------|
| cortada   | no        | no        | PEQUEÑO       |
| cortada   | cortada   | no        | MEDIANO       |
| cortada   | cortada   | cortada   | GRANDE        |

**Ventajas de la Opción B sobre la A:**
- No depende de precisión milimétrica.
- Es digital (corta / no corta), no analógico.
- No le afecta la forma irregular del limón.
- Cero calibración matemática: solo ajustar alturas físicas.
- Componentes más baratos ($3 USD total por 3 barreras).
- El código es trivial: leer 3 pines digitales.

---

## 3. RIESGOS REALES DEL SENSOR ULTRASÓNICO (HC-SR04)

Voy a ser directo: **para este prototipo, el ultrasónico es una mala elección.**

### Problema 1: Resolución insuficiente
- El HC-SR04 tiene precisión de ±3mm en condiciones ideales.
- La diferencia entre un limón pequeño (4cm) y mediano (5.5cm) es ~15mm.
- Con ±3mm de error, hay un 30-40% de zona de incertidumbre entre categorías.
- En la práctica, con vibraciones de la banda, el error sube a ±5mm o más.

### Problema 2: Cono de emisión
- El HC-SR04 emite un cono de ~15° de apertura.
- A 15cm de distancia, el área de detección tiene ~4cm de diámetro.
- Un limón pequeño (~4cm) puede no cubrir todo el cono.
- El sensor puede "ver" la banda alrededor del limón y dar lecturas mixtas.

### Problema 3: Superficie curva
- El sonido rebota en la superficie curva del limón en múltiples direcciones.
- No toda la energía vuelve al receptor.
- Las lecturas fluctúan entre mediciones consecutivas.

### Problema 4: Vibración de la banda
- El motor genera vibración.
- El limón se mueve mientras es medido.
- Necesitarías múltiples lecturas y promedio, pero el limón está en movimiento.

### Problema 5: Velocidad de medición
- El HC-SR04 necesita ~30ms por medición.
- Si la banda va a 10cm/s, el limón se mueve 3mm entre mediciones.
- Para tomar 5 muestras necesitas 150ms → el limón ya se movió 1.5cm.

### Veredicto
El HC-SR04 PUEDE funcionar si:
- La banda va MUY lenta (~5cm/s).
- Tomas muchas muestras y promedias.
- Aceptas un margen de error del 20-30% en clasificación.

Para una demo donde "más o menos funciona", puede servir.
Para un prototipo que clasifique de forma confiable, NO es la mejor opción.

---

## 4. ALTERNATIVA RECOMENDADA: BARRERAS IR ESCALONADAS

Ya explicada en el punto 2 (Opción B). Resumo por qué es superior:

| Criterio              | Ultrasónico       | Barreras IR (x3)  |
|-----------------------|--------------------|--------------------|
| Costo                 | ~$2                | ~$3                |
| Precisión             | ±3-5mm             | Binario (sí/no)    |
| Afectado por vibración| Sí                 | No                 |
| Complejidad de código | Media (promedios)  | Trivial (3 pines)  |
| Calibración           | Matemática         | Física (alturas)   |
| Confiabilidad         | 70-80%             | 95%+               |
| Velocidad de lectura  | ~30ms              | <1ms               |

**Decisión final: usar 3 barreras IR a diferentes alturas.**

Si el profesor pide justificación de por qué no usaste ultrasónico,
la respuesta es: "lo evaluamos y tiene limitaciones documentadas
para objetos esféricos pequeños en movimiento" (y lo tienes documentado aquí).

---

## 5. CÁLCULO DE TIEMPO ENTRE DETECCIÓN Y DESVÍO

### El problema
El limón se detecta en un punto y se desvía en otro punto más adelante.
Si activas el servo demasiado temprano o tarde, el limón no se desvía.

```
   Dirección de movimiento =====>

   [Zona de detección]          [Zona de desvío]
   (sensores IR)                (servo + compuerta)
         |                            |
         |<------ distancia_d ------->|
         |                            |
         punto A                   punto B
```

### Cálculo

```
tiempo_espera = distancia_d / velocidad_banda
```

**Ejemplo concreto:**
- distancia_d = 20 cm (medida física con regla)
- velocidad_banda = 10 cm/s (medida con cronómetro)
- tiempo_espera = 20 / 10 = 2.0 segundos

**En el firmware:**

```cpp
// Constantes medidas físicamente
const float DISTANCIA_DETECCION_A_DESVIO_CM = 20.0;
const float VELOCIDAD_BANDA_CM_S = 10.0;

// Cálculo
unsigned long tiempo_espera_ms = (DISTANCIA_DETECCION_A_DESVIO_CM / VELOCIDAD_BANDA_CM_S) * 1000;

// Cuando se detecta un limón:
// 1. Clasificar (instantáneo con barreras IR)
// 2. Guardar: { categoria, timestamp_deteccion }
// 3. Después de tiempo_espera_ms, activar servo correspondiente
```

### Cómo calibrar esto en la práctica

1. Medir distancia_d con una regla (dato fijo del prototipo).
2. Poner un objeto en la banda y medir cuánto tarda en ir de A a B con cronómetro.
3. Ajustar la constante en el código hasta que el servo se active en el momento justo.
4. **Esto REQUIERE pruebas físicas.** No se puede calcular exactamente sin el prototipo armado.

### Mecanismo de desvío: ¿compuerta o rampa?

**Opción recomendada: compuerta lateral con servo**

```
   Vista superior:

   =====[banda]=====================
        |                     |
        | limón →    servo →  |___  canal 1 (pequeño)
        |            ↓        |
        |            servo →  |___  canal 2 (mediano)
        |                     |
        ====================== ___  canal 3 (grande, sigue recto)
```

- Dos servos: uno para desviar a canal 1, otro para canal 2.
- Si no se activa ninguno, el limón sigue recto al canal 3.
- Cada servo mueve una paleta/compuerta que empuja el limón al canal lateral.
- Los servos se posicionan a la misma distancia del sensor pero en ángulos distintos,
  o se ponen secuencialmente con tiempos de espera diferentes.

**Versión más simple (1 solo servo con 3 posiciones):**

```
   Vista superior:

        servo en posición 0°  → limón cae a canal PEQUEÑO
        servo en posición 45° → limón cae a canal MEDIANO
        servo en posición 90° → limón cae a canal GRANDE

   El servo mueve una rampa/guía al final de la banda.
```

**Decisión:** Para la versión mínima, 1 servo con 3 posiciones angulares al final de la banda.
Es más simple mecánicamente y requiere un solo servo SG90.

---

## 6. CÓMO EVITAR ERRORES CON DOS LIMONES MUY JUNTOS

### El problema real

```
   =====[banda]========>

   (limón B)(limón A)     ← pasan casi juntos
       ↑
   El sensor puede ver esto como UN SOLO objeto largo
```

### Solución 1: Separación mecánica (la mejor)

Poner una sección de la banda con "topes" o divisiones que fuerzan separación:

```
   |  tope  |  espacio  |  tope  |  espacio  |
   |________|___________|________|___________|

   Cada espacio solo cabe un limón.
```

Esto es una decisión MECÁNICA, no de software.
Es la solución más confiable. La usan las máquinas industriales reales.

### Solución 2: Lógica de software (complementaria)

```cpp
// Tiempo mínimo entre detecciones
const unsigned long TIEMPO_MINIMO_ENTRE_LIMONES_MS = 800;

// Variables de estado
unsigned long ultima_deteccion = 0;
bool sensor_activo = false;

void loop() {
    bool sensor_cortado = digitalRead(PIN_BARRERA_1) == LOW;
    unsigned long ahora = millis();

    if (sensor_cortado && !sensor_activo) {
        // Flanco de entrada: el limón empieza a pasar
        if (ahora - ultima_deteccion > TIEMPO_MINIMO_ENTRE_LIMONES_MS) {
            // Es un limón nuevo, procesarlo
            clasificar_limon();
            ultima_deteccion = ahora;
        }
        // Si no pasó el tiempo mínimo, lo ignoramos (probablemente es el mismo)
        sensor_activo = true;
    }

    if (!sensor_cortado && sensor_activo) {
        // Flanco de salida: el limón terminó de pasar
        sensor_activo = false;
    }
}
```

### Solución 3: Detección de duración anómala

```cpp
// Un limón tarda ~200-400ms en pasar por el sensor
// Si el sensor está cortado por >600ms, probablemente son dos juntos
const unsigned long DURACION_MAX_UN_LIMON_MS = 600;

void detectar_limon() {
    unsigned long inicio = millis();

    // Esperar a que el sensor se libere
    while (digitalRead(PIN_BARRERA_1) == LOW) {
        if (millis() - inicio > DURACION_MAX_UN_LIMON_MS) {
            // ALERTA: posible doble limón
            // Opción: contar como 2, o alertar al dashboard
            registrar_alerta("posible_doble_limon");
            break;
        }
    }

    unsigned long duracion = millis() - inicio;
    // Puedes usar la duración como dato adicional
}
```

### Recomendación práctica

1. **Mecánica:** separadores en la banda (solución raíz).
2. **Software:** tiempo mínimo entre detecciones + detección por flancos.
3. **Dashboard:** mostrar alertas de "posible doble detección" para revisión.
4. **Aceptar la limitación:** en la documentación, declarar que el sistema
   asume un limón a la vez y que la separación mecánica es parte del diseño.

---

## 7. VERSIÓN MÍNIMA VIABLE (MVP) PARA DEMOSTRACIÓN REAL

### Lo que SÍ necesitas que funcione en la demo

| Componente | Qué hace | Imprescindible |
|---|---|---|
| Banda con motor DC | Mueve limones | SÍ |
| 1 barrera IR baja | Detecta presencia | SÍ |
| 3 barreras IR escalonadas | Clasifica tamaño | SÍ (o al menos 2) |
| 1 servo SG90 | Desvía a canales | SÍ |
| ESP32 | Controla todo | SÍ |
| Backend Go | Recibe eventos | SÍ |
| Dashboard | Muestra datos | SÍ |

### Lo que puedes SIMPLIFICAR para el MVP

1. **Velocidad de banda fija** — no necesitas control variable PWM en la demo.
   Conecta el motor a un voltaje fijo que dé una velocidad cómoda (~8-10 cm/s).
   El "control de velocidad" del dashboard puede controlar solo el arranque/parada.

2. **2 categorías en vez de 3** — si 3 barreras son difíciles de montar,
   usa 2 (pequeño vs grande) y agrega "mediano" en una fase posterior.
   Es mejor que funcione con 2 categorías a que falle con 3.

3. **Clasificación manual como respaldo** — si el sensor falla en la demo,
   ten un botón físico en el ESP32 para registrar limones manualmente.
   "Sistema semiautomático" sigue siendo válido académicamente.

4. **Simulador siempre listo** — el simulador de software SIEMPRE debe funcionar.
   Si la banda falla el día de la presentación, demuestras el backend +
   dashboard con datos simulados y explicas el firmware por separado.

### Presupuesto estimado del MVP

| Componente | Cantidad | Costo aprox. |
|---|---|---|
| ESP32 DevKit | 1 | $5 USD |
| LED IR + fototransistor | 4 pares | $4 USD |
| Servo SG90 | 1 | $2 USD |
| Motor DC 12V + L298N | 1+1 | $6 USD |
| Fuente 12V 2A | 1 | $5 USD |
| Protoboard + cables | 1 kit | $5 USD |
| Banda (material) | — | $10-20 USD (varía) |
| **TOTAL electrónica** | | **~$27-37 USD** |

### Cronograma sugerido (6 semanas)

```
Semana 1-2:  Backend + Dashboard + Simulador (100% software, sin hardware)
Semana 3:    Firmware (escribir y compilar, probar con LEDs como mock)
Semana 4:    Ensamblar prototipo físico + primeras pruebas
Semana 5:    Calibración + integración completa + pruebas reales
Semana 6:    Documentación + ensayo de presentación
```

### Lo que debes tener el día de la presentación

1. **Prototipo físico funcionando** (aunque sea lento y con margen de error).
2. **Dashboard en vivo** mostrando los eventos en tiempo real.
3. **Simulador** como plan B.
4. **Documentación** con todo lo que decidiste, por qué, y qué limitaciones tiene.
5. **Video de prueba** grabado antes de la presentación (por si algo falla el día).

---

## RESUMEN DE DECISIONES TÉCNICAS FINALES

| Decisión | Elegido | Razón |
|---|---|---|
| Detección de presencia | Barrera IR (beam break) | Confiable, digital, barata |
| Estimación de tamaño | 3 barreras IR a alturas escalonadas | Más confiable que ultrasónico para este caso |
| Microcontrolador | ESP32 DevKit V1 | WiFi integrado, Arduino compatible |
| Motor de banda | DC 12V + L298N | Simple, suficiente para prototipo |
| Mecanismo de desvío | 1 servo SG90 con 3 posiciones | Mínimo hardware, máxima simplicidad |
| Comunicación | HTTP POST al backend | Más simple que MQTT para este caso |
| Backend | Go + Gin + SQLite | Rápido, sin dependencias externas pesadas |
| Dashboard | Go templates + HTMX + WebSocket | Sin frameworks JS, tiempo real |
| Anti-colisión | Separadores mecánicos + debounce software | Doble protección |

---

## ADVERTENCIAS REALES

1. **La calibración de alturas de las barreras IR es CRÍTICA.**
   Debes medir limones reales con un vernier/calibrador y ajustar las alturas.
   No confíes en valores de internet. Compra limones y mide.

2. **El servo SG90 tiene torque limitado (1.8 kg·cm).**
   Si el limón es pesado o la rampa tiene fricción, el servo no lo moverá.
   Prueba primero a mano si el servo puede empujar un limón real.

3. **La banda no debe vibrar demasiado.**
   Si el motor no está bien montado, las vibraciones harán que los limones
   brinquen y las lecturas de los sensores fallen.

4. **El WiFi del ESP32 puede desconectarse.**
   Implementa reconexión automática en el firmware.
   Guarda eventos en buffer local si no hay conexión.

5. **La fuente de alimentación importa más de lo que crees.**
   Si el motor y el servo se alimentan de la misma fuente sin desacoplar,
   el arranque del motor puede causar caídas de voltaje que reinician el ESP32.
   Usa un capacitor electrolítico (470µF) en la alimentación del ESP32.
