package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{

	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {

	router := gin.Default()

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

func handleAgentConnection(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Error al establecer WSS:", err)
		return
	}

	defer conn.Close()

	clientIP := c.ClientIP()
	fmt.Printf("⚡ [NUEVO AGENTE] Conexión establecida desde: %s\n", clientIP)

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			fmt.Printf("❌ [AGENTE DESCONECTADO] %s: %v\n", clientIP, err)
			break
		}

		fmt.Printf("📊 [MÉTRICAS RECIBIDAS] %s\n", string(message))

		conn.WriteMessage(messageType, []byte("OK: Métricas recibidas por el Hub"))
	}
}
