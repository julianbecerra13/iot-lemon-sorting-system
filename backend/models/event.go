package models

import "time"

// Event representa un limón detectado y clasificado por el sistema.
type Event struct {
	ID           int       `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	Category     string    `json:"category"`      // small | medium | large
	SensorLevel  int       `json:"sensor_level"`   // 1 | 2 | 3
	BeltSpeed    int       `json:"belt_speed"`     // 0-100 (% PWM)
	SystemStatus string    `json:"system_status"`  // running | stopped
}

// EventInput es lo que envía el ESP32 o el simulador.
type EventInput struct {
	Category     string `json:"category"     binding:"required"`
	SensorLevel  int    `json:"sensor_level" binding:"required"`
	BeltSpeed    int    `json:"belt_speed"`
	SystemStatus string `json:"system_status"`
}

// Stats contiene los conteos acumulados del sistema.
type Stats struct {
	CountSmall   int    `json:"count_small"`
	CountMedium  int    `json:"count_medium"`
	CountLarge   int    `json:"count_large"`
	Total        int    `json:"total"`
	BeltSpeed    int    `json:"belt_speed"`
	SystemStatus string `json:"system_status"`
}
