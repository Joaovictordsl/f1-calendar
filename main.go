package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
)

type F1Session struct {
	Country     string
	SessionName string
	SessionType string
	StartTime   time.Time
}

type APISession struct {
	SessionKey  int    `json:"session_key"`
	SessionName string `json:"session_name"`
	SessionType string `json:"session_type"`
	DateStart   string `json:"date_start"`
	CountryName string `json:"country_name"`
	MeetingKey  int    `json:"meeting_key"`
	Year        int    `json:"year"`
}

// Encontra a próxima sessão (real ou simulada)
func getNextSession() (*F1Session, error) {
	// Tenta buscar da API (substitua por ano atual se quiser testar com dados reais)
	resp, err := http.Get("https://api.openf1.org/v1/sessions?year=2026")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var apiSessions []APISession
	if err := json.Unmarshal(body, &apiSessions); err != nil {
		return nil, err
	}

	now := time.Now()
	var futureSessions []F1Session

	for _, s := range apiSessions {
		startTime, err := time.Parse(time.RFC3339, s.DateStart)
		if err != nil {
			continue
		}
		// Considera apenas futuras (ou próximas)
		if startTime.After(now) {
			futureSessions = append(futureSessions, F1Session{
				Country:     s.CountryName,
				SessionName: s.SessionName,
				SessionType: s.SessionType,
				StartTime:   startTime,
			})
		}
	}

	if len(futureSessions) > 0 {
		sort.Slice(futureSessions, func(i, j int) bool {
			return futureSessions[i].StartTime.Before(futureSessions[j].StartTime)
		})
		return &futureSessions[0], nil
	}

	// Se não houver sessões futuras na API (ex: 2024 já passou), retorna uma sessão simulada para teste
	// Isso é útil para desenvolvimento. Ajuste a data para algo no futuro.
	simulatedStart := time.Now().Add(2 * time.Minute) // Começa em 2 minutos
	return &F1Session{
		Country:     "Teste",
		SessionName: "Sessão de Teste",
		SessionType: "Test",
		StartTime:   simulatedStart,
	}, nil
}

func main() {
	r := gin.Default()

	// Rota para página HTML simples que mostra o contador
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(200, `
        <!DOCTYPE html>
        <html>
        <head>
            <title>Contador F1</title>
            <style>
                body { font-family: Arial; text-align: center; margin-top: 50px; }
                #countdown { font-size: 48px; margin: 20px; }
                #session { font-size: 24px; color: #555; }
            </style>
        </head>
        <body>
            <h1>Proxima Sessao de F1</h1>
            <div id="session"></div>
            <div id="countdown">--:--:--</div>
            <script>
                const evtSource = new EventSource("/countdown");
                evtSource.onmessage = function(event) {
                    const data = JSON.parse(event.data);
                    document.getElementById("session").innerText = data.session;
                    document.getElementById("countdown").innerText = data.countdown;
                };
                evtSource.onerror = function() {
                    document.getElementById("countdown").innerText = "Conexão perdida";
                };
            </script>
        </body>
        </html>
        `)
	})

	// Endpoint SSE que envia o contador atualizado
	r.GET("/countdown", func(c *gin.Context) {
		// Headers necessários para SSE
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

		// Obtém a próxima sessão
		session, err := getNextSession()
		if err != nil {
			// Envia erro e encerra
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", err.Error())
			c.Writer.Flush()
			return
		}

		// Canal para detectar quando o cliente desconecta
		clientGone := c.Writer.CloseNotify()

		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-clientGone:
				// Cliente desconectou, encerra a goroutine
				return
			case <-ticker.C:
				now := time.Now()
				remaining := session.StartTime.Sub(now)

				if remaining <= 0 {
					// Sessão começou
					fmt.Fprintf(c.Writer, "event: started\ndata: A sessão começou!\n\n")
					c.Writer.Flush()
					return
				}

				// Formata o tempo restante
				hours := int(remaining.Hours())
				minutes := int(remaining.Minutes()) % 60
				seconds := int(remaining.Seconds()) % 60
				countdownStr := fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)

				// Cria objeto JSON para enviar
				msg := struct {
					Session   string `json:"session"`
					Countdown string `json:"countdown"`
				}{
					Session:   fmt.Sprintf("%s - %s", session.Country, session.SessionName),
					Countdown: countdownStr,
				}
				data, _ := json.Marshal(msg)

				// Envia evento SSE
				fmt.Fprintf(c.Writer, "data: %s\n\n", data)
				c.Writer.Flush()
			}
		}
	})

	r.Run(":8080")
}
