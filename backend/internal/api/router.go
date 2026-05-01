package api

import (
	"os"
	"time"

	"f1-calendar/internal/handlers"
	"f1-calendar/internal/services"

	"github.com/gin-gonic/gin"
)

// SetupRouter configura todas as rotas da API
func SetupRouter() *gin.Engine {
	router := gin.Default()

	// Configurar CORS
	router.Use(corsMiddleware())

	// Inicializar serviços e handlers
	f1Service := services.NewF1Service()          // Cria o serviço
	f1Handler := handlers.NewF1Handler(f1Service) // Passa o serviço pro handler

	// Rotas da API
	api := router.Group("/api")
	{
		api.GET("/health", healthCheck)

		// Rotas de F1
		api.GET("/next-session", f1Handler.GetNextSession)
		api.GET("/sessions", f1Handler.GetAllSessions)
		api.GET("/sessions/stream", f1Handler.StreamCountdown)
	}

	return router
}

// healthCheck retorna o status da API
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
		"time":   time.Now().Format("02/01/2006 15:04:05"),
	})
}

// corsMiddleware configura o CORS
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		frontendURL := os.Getenv("FRONTEND_URL")
		if frontendURL == "" {
			frontendURL = "http://localhost:3000"
		}

		c.Writer.Header().Set("Access-Control-Allow-Origin", frontendURL)
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
