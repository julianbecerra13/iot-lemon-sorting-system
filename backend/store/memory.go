package store

import (
	"sync"
	"time"

	"banda-backend/models"
)

// MemoryStore guarda todos los eventos en memoria (slice protegido con mutex).
// No usa base de datos: al reiniciar el servidor se pierden los datos.
type MemoryStore struct {
	mu           sync.RWMutex
	events       []models.Event
	nextID       int
	BeltSpeed    int
	SystemStatus string
}

func New() *MemoryStore {
	return &MemoryStore{
		events:       make([]models.Event, 0, 256),
		nextID:       1,
		BeltSpeed:    75,
		SystemStatus: "running",
	}
}

// AddEvent agrega un evento nuevo y devuelve el evento completo con ID y timestamp.
func (s *MemoryStore) AddEvent(input models.EventInput) models.Event {
	s.mu.Lock()
	defer s.mu.Unlock()

	event := models.Event{
		ID:           s.nextID,
		Timestamp:    time.Now(),
		Category:     input.Category,
		SensorLevel:  input.SensorLevel,
		BeltSpeed:    input.BeltSpeed,
		SystemStatus: input.SystemStatus,
	}

	// Si el evento no trae velocidad o estado, usar los del sistema.
	if event.BeltSpeed == 0 {
		event.BeltSpeed = s.BeltSpeed
	}
	if event.SystemStatus == "" {
		event.SystemStatus = s.SystemStatus
	}

	s.nextID++
	s.events = append(s.events, event)

	// Actualizar estado global del sistema.
	s.BeltSpeed = event.BeltSpeed
	s.SystemStatus = event.SystemStatus

	return event
}

// GetEvents devuelve los últimos `limit` eventos, del más reciente al más antiguo.
func (s *MemoryStore) GetEvents(limit int) []models.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	n := len(s.events)
	if limit <= 0 || limit > n {
		limit = n
	}

	result := make([]models.Event, limit)
	for i := 0; i < limit; i++ {
		result[i] = s.events[n-1-i]
	}
	return result
}

// GetStats calcula los conteos recorriendo todos los eventos.
func (s *MemoryStore) GetStats() models.Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := models.Stats{
		BeltSpeed:    s.BeltSpeed,
		SystemStatus: s.SystemStatus,
	}

	for _, e := range s.events {
		switch e.Category {
		case "small":
			stats.CountSmall++
		case "medium":
			stats.CountMedium++
		case "large":
			stats.CountLarge++
		}
	}
	stats.Total = stats.CountSmall + stats.CountMedium + stats.CountLarge
	return stats
}
