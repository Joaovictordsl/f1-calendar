package models

import "time"

// F1Session representa uma sessão de F1 (sempre armazenada em UTC)
type F1Session struct {
	ID          int       `json:"id"`
	Country     string    `json:"country"`
	Circuit     string    `json:"circuit"`
	SessionName string    `json:"sessionName"`
	SessionType string    `json:"sessionType"`
	StartTime   time.Time `json:"startTime"` // Sempre UTC
	EndTime     time.Time `json:"endTime"`   // Sempre UTC
	Round       int       `json:"round"`
	Year        int       `json:"year"`
}

// CountdownResponse é a resposta para o contador
type CountdownResponse struct {
	Session       F1Session `json:"session"`
	TimeRemaining int64     `json:"timeRemaining"` // em segundos
	IsActive      bool      `json:"isActive"`
	LocalTime     string    `json:"localTime"` // Formatado para o cliente
	UTCTime       string    `json:"utcTime"`   // ISO 8601 UTC
}

// ToLocalTime retorna a hora local formatada
func (s *F1Session) ToLocalTime() string {
	return s.StartTime.Local().Format("02/01/2006 15:04:05")
}

// ToUTCTime retorna a hora UTC formatada
func (s *F1Session) ToUTCTime() string {
	return s.StartTime.Format("2006-01-02T15:04:05Z")
}
