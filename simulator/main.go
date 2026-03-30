package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"time"
)

type EventInput struct {
	Category     string `json:"category"`
	SensorLevel  int    `json:"sensor_level"`
	BeltSpeed    int    `json:"belt_speed"`
	SystemStatus string `json:"system_status"`
}

func main() {
	url := flag.String("url", "http://localhost:8080/api/events", "URL del endpoint de eventos")
	minDelay := flag.Int("min", 2, "Delay minimo entre limones (segundos)")
	maxDelay := flag.Int("max", 5, "Delay maximo entre limones (segundos)")
	speed := flag.Int("speed", 75, "Velocidad base de la banda (0-100)")
	flag.Parse()

	log.Println("=== Simulador de Banda Transportadora ===")
	log.Printf("Backend:    %s", *url)
	log.Printf("Intervalo:  %d-%d segundos", *minDelay, *maxDelay)
	log.Printf("Velocidad:  %d%%", *speed)
	log.Println()

	waitForBackend(*url)
	log.Println("Backend disponible. Iniciando simulacion...")
	log.Println()

	// Capturar Ctrl+C para salida limpia.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	count := 0
	for {
		select {
		case <-stop:
			log.Printf("\nSimulacion terminada. Total enviados: %d\n", count)
			return
		default:
		}

		event := generateEvent(*speed)
		if err := sendEvent(*url, event); err != nil {
			log.Printf("[ERROR] %v", err)
		} else {
			count++
			label := map[string]string{"small": "PEQUENO", "medium": "MEDIANO", "large": "GRANDE"}
			log.Printf("#%03d  %-8s  sensor:%d  velocidad:%d%%",
				count, label[event.Category], event.SensorLevel, event.BeltSpeed)
		}

		// Espera aleatoria entre limones.
		delay := *minDelay + rand.Intn(*maxDelay-*minDelay+1)
		time.Sleep(time.Duration(delay) * time.Second)
	}
}

// generateEvent crea un evento con distribucion realista:
// 30% pequenos, 45% medianos, 25% grandes.
func generateEvent(baseSpeed int) EventInput {
	r := rand.Float64()

	var cat string
	var level int
	switch {
	case r < 0.30:
		cat = "small"
		level = 1
	case r < 0.75:
		cat = "medium"
		level = 2
	default:
		cat = "large"
		level = 3
	}

	// Pequena variacion en velocidad (+-5).
	speed := baseSpeed + rand.Intn(11) - 5
	if speed < 0 {
		speed = 0
	}
	if speed > 100 {
		speed = 100
	}

	return EventInput{
		Category:     cat,
		SensorLevel:  level,
		BeltSpeed:    speed,
		SystemStatus: "running",
	}
}

// waitForBackend intenta conectar al backend hasta que responda.
func waitForBackend(eventsURL string) {
	u, err := url.Parse(eventsURL)
	if err != nil {
		log.Printf("URL invalida: %s", eventsURL)
		return
	}
	healthURL := u.Scheme + "://" + u.Host + "/health"

	for {
		resp, err := http.Get(healthURL)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		log.Printf("Esperando backend en %s ...", healthURL)
		time.Sleep(2 * time.Second)
	}
}

func sendEvent(url string, event EventInput) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("conexion fallida (backend encendido?): %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("respuesta inesperada: %d", resp.StatusCode)
	}
	return nil
}
