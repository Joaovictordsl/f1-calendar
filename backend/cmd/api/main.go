package main

import (
	"log"
	"os"
	"time"

	"f1-calendar/internal/api"
	"f1-calendar/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Configurar fuso padrão para UTC
	time.Local = time.UTC // ← FORÇA UTC COMO PADRÃO

	// Carrega .env apenas em desenvolvimento
	if os.Getenv("RENDER") == "" {
		if err := godotenv.Load(); err != nil {
			log.Println("Arquivo .env não encontrado, usando variáveis de ambiente")
		}
	}

	// Debug - mostrar próxima sessão ao iniciar
	debugService := services.NewF1Service()
	debugService.DebugPrint()

	// Configura o Gin para modo release em produção
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Configura o router
	router := api.SetupRouter()

	// Pega a porta das variáveis de ambiente
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Servidor rodando na porta %s (fuso UTC)", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Erro ao iniciar servidor:", err)
	}
}
