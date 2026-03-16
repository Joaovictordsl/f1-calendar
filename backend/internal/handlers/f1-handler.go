package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"f1-calendar/internal/models"
	"f1-calendar/internal/services"

	"github.com/gin-gonic/gin"
)

type F1Handler struct {
	service *services.F1Service
}

func NewF1Handler(service *services.F1Service) *F1Handler {
	return &F1Handler{
		service: service,
	}
}

// GetNextSession retorna a próxima sessão
func (h *F1Handler) GetNextSession(c *gin.Context) {
	session, err := h.service.GetNextSession()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Erro ao buscar próxima sessão: " + err.Error(),
		})
		return
	}

	if session == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Nenhuma sessão futura encontrada",
		})
		return
	}

	now := time.Now().UTC()
	timeRemaining := int64(session.StartTime.Sub(now).Seconds())

	// Formata a data no horário local do cliente
	localTime := session.StartTime.Local().Format("02/01/2006 15:04:05")

	response := models.CountdownResponse{
		Session:       *session,
		TimeRemaining: timeRemaining,
		IsActive:      timeRemaining <= 0,
		LocalTime:     localTime,
		UTCTime:       session.StartTime.Format("2006-01-02T15:04:05Z"), // ← ISO UTC
	}

	c.JSON(http.StatusOK, response)
}

// GetAllSessions retorna todas as sessões
func (h *F1Handler) GetAllSessions(c *gin.Context) {
	sessions, err := h.service.GetAllSessions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Erro ao buscar sessões: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// StreamCountdown transmite o contador em tempo real via SSE
func (h *F1Handler) StreamCountdown(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

	// Verificação inicial
	firstSession, err := h.service.GetNextSession()
	if err != nil || firstSession == nil {
		errorMsg := "Nenhuma sessão disponível"
		if err != nil {
			errorMsg = err.Error()
		}
		errorEvent := fmt.Sprintf("event: error\ndata: %s\n\n", errorMsg)
		fmt.Fprint(c.Writer, errorEvent)
		c.Writer.Flush()
		return
	}

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	clientGone := c.Request.Context().Done()

	for {
		select {
		case <-ticker.C:
			session, err := h.service.GetNextSession()
			if err != nil || session == nil {
				errorEvent := "event: error\ndata: Sessão não encontrada\n\n"
				fmt.Fprint(c.Writer, errorEvent)
				c.Writer.Flush()
				continue
			}

			now := time.Now().UTC()
			remaining := int64(session.StartTime.Sub(now).Seconds())

			response := models.CountdownResponse{
				Session:       *session,
				TimeRemaining: remaining,
				IsActive:      remaining <= 0,
				LocalTime:     session.StartTime.Local().Format("02/01/2006 15:04:05"),
				UTCTime:       session.StartTime.Format("2006-01-02T15:04:05Z"),
			}

			data, err := json.Marshal(response)
			if err != nil {
				continue
			}

			fmt.Fprintf(c.Writer, "data: %s\n\n", data)
			c.Writer.Flush()

		case <-clientGone:
			log.Println("Cliente desconectado do stream")
			return
		}
	}
}
