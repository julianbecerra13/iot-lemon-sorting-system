package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"banda-backend/models"
	"banda-backend/store"
	"banda-backend/ws"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// API agrupa los handlers y sus dependencias.
type API struct {
	Store *store.MemoryStore
	Hub   *ws.Hub
}

func NewAPI(s *store.MemoryStore, h *ws.Hub) *API {
	return &API{Store: s, Hub: h}
}

// ── POST /api/events ──────────────────────────────────────────────

func (a *API) PostEvent(c *gin.Context) {
	var input models.EventInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Category != "small" && input.Category != "medium" && input.Category != "large" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category debe ser small, medium o large"})
		return
	}
	if input.SensorLevel < 1 || input.SensorLevel > 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sensor_level debe ser 1, 2 o 3"})
		return
	}

	event := a.Store.AddEvent(input)
	log.Printf("[EVENTO] #%d  %s  sensor:%d  velocidad:%d%%", event.ID, event.Category, event.SensorLevel, event.BeltSpeed)
	a.broadcastUpdate()
	c.JSON(http.StatusCreated, event)
}

// ── GET /api/events ───────────────────────────────────────────────

func (a *API) GetEvents(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 20
	}
	events := a.Store.GetEvents(limit)
	c.JSON(http.StatusOK, events)
}

// ── GET /api/stats ────────────────────────────────────────────────

func (a *API) GetStats(c *gin.Context) {
	stats := a.Store.GetStats()
	c.JSON(http.StatusOK, stats)
}

// ── GET / (Dashboard) ─────────────────────────────────────────────

func (a *API) Dashboard(c *gin.Context) {
	stats := a.Store.GetStats()
	events := a.Store.GetEvents(15)
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"Stats":  stats,
		"Events": events,
	})
}

// ── GET /ws (WebSocket) ───────────────────────────────────────────

func (a *API) HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	a.Hub.Register(conn)
	log.Printf("[WS] Cliente conectado (total: %d)", a.Hub.ClientCount())

	// Enviar estado inicial al conectarse.
	a.sendState(conn)

	// Mantener conexion abierta leyendo mensajes (ping/pong).
	defer func() {
		a.Hub.Unregister(conn)
		log.Printf("[WS] Cliente desconectado (total: %d)", a.Hub.ClientCount())
	}()
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

// ── GET /health ───────────────────────────────────────────────────

func (a *API) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ── Helpers internos ──────────────────────────────────────────────

// broadcastUpdate envía el estado actual a todos los clientes WebSocket.
func (a *API) broadcastUpdate() {
	stats := a.Store.GetStats()
	events := a.Store.GetEvents(15)

	msg := map[string]any{
		"type":   "update",
		"stats":  stats,
		"events": events,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	a.Hub.Broadcast(data)
}

// sendState envía el estado actual a una sola conexión.
func (a *API) sendState(conn *websocket.Conn) {
	stats := a.Store.GetStats()
	events := a.Store.GetEvents(15)

	msg := map[string]any{
		"type":   "update",
		"stats":  stats,
		"events": events,
	}

	data, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, data)
}
