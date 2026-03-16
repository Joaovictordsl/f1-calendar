package main

// import (
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"net/http"
// 	"sort"
// 	"time"

// 	"github.com/gin-gonic/gin"
// )

// // F1Session is the internal representation of an F1 session.
// type F1Session struct {
// 	Country     string    `json:"country"`
// 	SessionName string    `json:"session_name"`
// 	SessionType string    `json:"session_type"`
// 	StartTime   time.Time `json:"start_time"`
// }

// // APISession maps the OpenF1 API response fields.
// type APISession struct {
// 	SessionKey  int    `json:"session_key"`
// 	SessionName string `json:"session_name"`
// 	SessionType string `json:"session_type"`
// 	DateStart   string `json:"date_start"`
// 	CountryName string `json:"country_name"`
// 	MeetingKey  int    `json:"meeting_key"`
// 	Year        int    `json:"year"`
// }

// // CountdownMessage is the payload sent over SSE every second.
// type CountdownMessage struct {
// 	Session     string `json:"session"`
// 	Country     string `json:"country"`
// 	SessionName string `json:"session_name"`
// 	SessionType string `json:"session_type"`
// 	Countdown   string `json:"countdown"`
// 	Days        int    `json:"days"`
// 	Hours       int    `json:"hours"`
// 	Minutes     int    `json:"minutes"`
// 	Seconds     int    `json:"seconds"`
// 	Started     bool   `json:"started"`
// }

// // fetchSessions retrieves all upcoming sessions for the given year from the OpenF1 API.
// func fetchSessions(year int) ([]F1Session, error) {
// 	url := fmt.Sprintf("https://api.openf1.org/v1/sessions?year=%d", year)
// 	resp, err := http.Get(url)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer resp.Body.Close()

// 	body, _ := io.ReadAll(resp.Body)
// 	var apiSessions []APISession
// 	if err := json.Unmarshal(body, &apiSessions); err != nil {
// 		return nil, err
// 	}

// 	now := time.Now()
// 	var upcoming []F1Session
// 	for _, s := range apiSessions {
// 		startTime, err := time.Parse(time.RFC3339, s.DateStart)
// 		if err != nil {
// 			continue
// 		}
// 		if startTime.After(now) {
// 			upcoming = append(upcoming, F1Session{
// 				Country:     s.CountryName,
// 				SessionName: s.SessionName,
// 				SessionType: s.SessionType,
// 				StartTime:   startTime,
// 			})
// 		}
// 	}

// 	sort.Slice(upcoming, func(i, j int) bool {
// 		return upcoming[i].StartTime.Before(upcoming[j].StartTime)
// 	})
// 	return upcoming, nil
// }

// // getNextSession returns the soonest upcoming session, or a simulated one for local dev.
// func getNextSession() (*F1Session, error) {
// 	sessions, err := fetchSessions(2026)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if len(sessions) > 0 {
// 		return &sessions[0], nil
// 	}
// 	// Fallback: simulated session 2 minutes from now (useful during off-season dev)
// 	simulated := time.Now().Add(2 * time.Minute)
// 	return &F1Session{
// 		Country:     "Test",
// 		SessionName: "Test Session",
// 		SessionType: "Test",
// 		StartTime:   simulated,
// 	}, nil
// }

// // remainingParts breaks a duration into days, hours, minutes, seconds.
// func remainingParts(d time.Duration) (days, hours, minutes, seconds int) {
// 	total := int(d.Seconds())
// 	days = total / 86400
// 	hours = (total % 86400) / 3600
// 	minutes = (total % 3600) / 60
// 	seconds = total % 60
// 	return
// }

// // corsMiddleware allows cross-origin requests from the Next.js dev server.
// func corsMiddleware() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
// 		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
// 		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
// 		if c.Request.Method == http.MethodOptions {
// 			c.AbortWithStatus(http.StatusNoContent)
// 			return
// 		}
// 		c.Next()
// 	}
// }

// func main() {
// 	r := gin.Default()
// 	r.Use(corsMiddleware())

// 	// GET /api/next-session – returns the next upcoming session as JSON.
// 	r.GET("/api/next-session", func(c *gin.Context) {
// 		session, err := getNextSession()
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 			return
// 		}
// 		c.JSON(http.StatusOK, session)
// 	})

// 	// GET /api/sessions – returns all upcoming sessions for 2026 as JSON.
// 	r.GET("/api/sessions", func(c *gin.Context) {
// 		sessions, err := fetchSessions(2026)
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 			return
// 		}
// 		c.JSON(http.StatusOK, sessions)
// 	})

// 	// GET /countdown – SSE stream that pushes a countdown tick every second.
// 	r.GET("/countdown", func(c *gin.Context) {
// 		c.Writer.Header().Set("Content-Type", "text/event-stream")
// 		c.Writer.Header().Set("Cache-Control", "no-cache")
// 		c.Writer.Header().Set("Connection", "keep-alive")

// 		session, err := getNextSession()
// 		if err != nil {
// 			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", err.Error())
// 			c.Writer.Flush()
// 			return
// 		}

// 		clientGone := c.Writer.CloseNotify()
// 		ticker := time.NewTicker(1 * time.Second)
// 		defer ticker.Stop()

// 		for {
// 			select {
// 			case <-clientGone:
// 				return
// 			case <-ticker.C:
// 				remaining := time.Until(session.StartTime)
// 				if remaining <= 0 {
// 					msg := CountdownMessage{
// 						Session:     fmt.Sprintf("%s - %s", session.Country, session.SessionName),
// 						Country:     session.Country,
// 						SessionName: session.SessionName,
// 						SessionType: session.SessionType,
// 						Countdown:   "00:00:00:00",
// 						Started:     true,
// 					}
// 					data, _ := json.Marshal(msg)
// 					fmt.Fprintf(c.Writer, "event: started\ndata: %s\n\n", data)
// 					c.Writer.Flush()
// 					return
// 				}

// 				d, h, m, s := remainingParts(remaining)
// 				msg := CountdownMessage{
// 					Session:     fmt.Sprintf("%s - %s", session.Country, session.SessionName),
// 					Country:     session.Country,
// 					SessionName: session.SessionName,
// 					SessionType: session.SessionType,
// 					Countdown:   fmt.Sprintf("%02d:%02d:%02d:%02d", d, h, m, s),
// 					Days:        d,
// 					Hours:       h,
// 					Minutes:     m,
// 					Seconds:     s,
// 					Started:     false,
// 				}
// 				data, _ := json.Marshal(msg)
// 				fmt.Fprintf(c.Writer, "data: %s\n\n", data)
// 				c.Writer.Flush()
// 			}
// 		}
// 	})

// 	r.Run(":8080")
// }
