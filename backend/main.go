package main

import (
	"html/template"
	"log"

	"banda-backend/handlers"
	"banda-backend/store"
	"banda-backend/ws"

	"github.com/gin-gonic/gin"
)

func main() {
	// Dependencias compartidas.
	s := store.New()
	hub := ws.NewHub()
	api := handlers.NewAPI(s, hub)

	r := gin.Default()

	// Funciones disponibles dentro de los templates HTML.
	r.SetFuncMap(template.FuncMap{
		"catLabel": func(cat string) string {
			m := map[string]string{
				"small": "Pequeño", "medium": "Mediano", "large": "Grande",
			}
			if l, ok := m[cat]; ok {
				return l
			}
			return cat
		},
	})

	r.LoadHTMLGlob("templates/*")
	r.Static("/static", "./static")

	// Rutas.
	r.GET("/", api.Dashboard)
	r.POST("/api/events", api.PostEvent)
	r.GET("/api/events", api.GetEvents)
	r.GET("/api/stats", api.GetStats)
	r.GET("/ws", api.HandleWebSocket)
	r.GET("/health", api.Health)

	log.Println("=== Banda Transportadora - Backend ===")
	log.Println("Dashboard:  http://localhost:8080")
	log.Println("API:        http://localhost:8080/api/stats")
	log.Println("WebSocket:  ws://localhost:8080/ws")

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
