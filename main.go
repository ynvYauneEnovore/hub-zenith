package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Configuramos el Upgrader de WebSockets
var upgrader = websocket.Upgrader{
	// Por ahora permitimos conexiones de cualquier origen (CORS)
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	// Inicializamos Gin
	router := gin.Default()

	// Ruta REST de prueba para el Frontend
	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "online",
			"message": "Master Hub operando al 100%",
		})
	})

	router.GET("/ws/agent", handleAgentConnection)

	fmt.Println("🚀 Master Hub iniciado en http://localhost:8081")
	if err := router.Run(":8081"); err != nil {
		log.Fatal("Error al iniciar el servidor:", err)
	}
}

// Función que maneja la conexión WebSocket de cada Agente
func handleAgentConnection(c *gin.Context) {
	// Transformamos la petición HTTP normal en un túnel WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Error al establecer WSS:", err)
		return
	}
	// Cerramos la conexión cuando el Agente se desconecte
	defer conn.Close()

	clientIP := c.ClientIP()
	fmt.Printf("⚡ [NUEVO AGENTE] Conexión establecida desde: %s\n", clientIP)

	// Bucle infinito: Goroutine escuchando a este Agente
	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			fmt.Printf("❌ [AGENTE DESCONECTADO] %s: %v\n", clientIP, err)
			break
		}

		fmt.Printf("📊 [MÉTRICAS RECIBIDAS] %s\n", string(message))

		// Le respondemos al Agente que recibimos todo bien
		conn.WriteMessage(messageType, []byte("OK: Métricas recibidas por el Hub"))
	}
}
