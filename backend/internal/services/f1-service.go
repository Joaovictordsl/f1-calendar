package services

import (
	"fmt"
	"sort"
	"time"

	"f1-calendar/internal/models"
)

type F1Service struct {
	sessions []models.F1Session
}

func NewF1Service() *F1Service {
	return &F1Service{
		sessions: generateF1Sessions2026(),
	}
}

func (s *F1Service) GetNextSession() (*models.F1Session, error) {
	now := time.Now()
	s.sortSessions()

	for _, session := range s.sessions {
		if session.StartTime.After(now) {
			return &session, nil
		}
	}

	return nil, fmt.Errorf("nenhuma sessão futura encontrada para 2026")
}

func (s *F1Service) GetAllSessions() ([]models.F1Session, error) {
	s.sortSessions()
	return s.sessions, nil
}

func (s *F1Service) sortSessions() {
	sort.Slice(s.sessions, func(i, j int) bool {
		return s.sessions[i].StartTime.Before(s.sessions[j].StartTime)
	})
}

// generateF1Sessions2026 gera o calendário REAL de 2026, filtrando apenas sessões futuras
func generateF1Sessions2026() []models.F1Session {
	var sessions []models.F1Session
	sessionID := 1
	now := time.Now() // AGORA ESTÁ SENDO USADO!

	// Ano fixo: 2026
	targetYear := 2026

	// CALENDÁRIO OFICIAL F1 2026
	calendar := []struct {
		Country   string
		Circuit   string
		Round     int
		Month     time.Month
		StartDay  int
		EndDay    int
		HasSprint bool
		Location  string
	}{
		// MARÇO 2026
		{"Austrália", "Melbourne", 1, time.March, 13, 15, false, "Australia/Melbourne"},
		{"China", "Xangai", 2, time.March, 13, 15, true, "Asia/Shanghai"},

		// ABRIL 2026
		{"Japão", "Suzuka", 3, time.April, 3, 5, false, "Asia/Tokyo"},
		{"Bahrein", "Sakhir", 4, time.April, 10, 12, false, "Asia/Bahrain"},
		{"Arábia Saudita", "Jeddah", 5, time.April, 24, 26, false, "Asia/Riyadh"},

		// MAIO 2026
		{"Miami", "Miami", 6, time.May, 1, 3, true, "America/New_York"},
		{"Emilia-Romagna", "Imola", 7, time.May, 15, 17, false, "Europe/Rome"},
		{"Mônaco", "Monte Carlo", 8, time.May, 22, 24, false, "Europe/Monaco"},

		// JUNHO 2026
		{"Espanha", "Barcelona", 9, time.June, 5, 7, false, "Europe/Madrid"},
		{"Canadá", "Montreal", 10, time.June, 12, 14, true, "America/Toronto"},
		{"Áustria", "Spielberg", 11, time.June, 26, 28, true, "Europe/Vienna"},

		// JULHO 2026
		{"Grã-Bretanha", "Silverstone", 12, time.July, 3, 5, false, "Europe/London"},
		{"Bélgica", "Spa-Francorchamps", 13, time.July, 17, 19, false, "Europe/Brussels"},
		{"Hungria", "Budapeste", 14, time.July, 24, 26, false, "Europe/Budapest"},

		// AGOSTO 2026
		{"Holanda", "Zandvoort", 15, time.August, 21, 23, true, "Europe/Amsterdam"},

		// SETEMBRO 2026
		{"Itália", "Monza", 16, time.September, 4, 6, false, "Europe/Rome"},
		{"Madri", "Madri", 17, time.September, 11, 13, false, "Europe/Madrid"},
		{"Azerbaijão", "Baku", 18, time.September, 18, 20, false, "Asia/Baku"},
		{"Singapura", "Singapura", 19, time.September, 25, 27, true, "Asia/Singapore"},

		// OUTUBRO 2026
		{"EUA", "Austin", 20, time.October, 16, 18, false, "America/Chicago"},
		{"México", "Cidade do México", 21, time.October, 23, 25, false, "America/Mexico_City"},

		// NOVEMBRO 2026
		{"Brasil", "Interlagos", 22, time.November, 6, 8, false, "America/Sao_Paulo"},
		{"Las Vegas", "Las Vegas", 23, time.November, 20, 22, false, "America/Los_Angeles"},

		// DEZEMBRO 2026
		{"Abu Dhabi", "Yas Marina", 24, time.December, 4, 6, false, "Asia/Dubai"},
	}

	// Horários típicos de sessões
	type sessionTime struct {
		name     string
		stype    string
		hour     int
		minute   int
		duration int
	}

	normalWeekend := []sessionTime{
		{"Treino Livre 1", "FP1", 12, 30, 1},
		{"Treino Livre 2", "FP2", 16, 0, 1},
		{"Treino Livre 3", "FP3", 11, 30, 1},
		{"Classificação", "Qualifying", 15, 0, 1},
		{"Corrida", "Race", 14, 0, 2},
	}

	sprintWeekend := []sessionTime{
		{"Treino Livre 1", "FP1", 12, 30, 1},
		{"Sprint Qualifying", "SQ", 16, 30, 1},
		{"Sprint", "Sprint", 15, 0, 1},
		{"Classificação", "Qualifying", 12, 0, 1},
		{"Corrida", "Race", 14, 0, 2},
	}

	for _, gp := range calendar {
		loc, err := time.LoadLocation(gp.Location)
		if err != nil {
			loc = time.Local
		}

		var times []sessionTime
		if gp.HasSprint {
			times = sprintWeekend
		} else {
			times = normalWeekend
		}

		for i, session := range times {
			dayOffset := calculateDayOffset(i, gp.HasSprint)

			sessionDate := time.Date(targetYear, gp.Month, gp.StartDay+dayOffset,
				session.hour, session.minute, 0, 0, loc)

			// 🟢 CORREÇÃO: Só adiciona se a sessão for no futuro
			if sessionDate.After(now) {
				sessions = append(sessions, models.F1Session{
					ID:          sessionID,
					Country:     gp.Country,
					Circuit:     gp.Circuit,
					SessionName: session.name,
					SessionType: session.stype,
					StartTime:   sessionDate,
					EndTime:     sessionDate.Add(time.Duration(session.duration) * time.Hour),
					Round:       gp.Round,
					Year:        targetYear,
				})
				sessionID++
			}
		}
	}

	return sessions
}

func calculateDayOffset(sessionIndex int, isSprint bool) int {
	if !isSprint {
		switch sessionIndex {
		case 0, 1: // FP1, FP2 - Sexta
			return 0
		case 2: // FP3 - Sábado
			return 1
		case 3: // Qualifying - Sábado
			return 1
		case 4: // Race - Domingo
			return 2
		}
	} else {
		switch sessionIndex {
		case 0, 1: // FP1, SQ - Sexta
			return 0
		case 2: // Sprint - Sábado
			return 1
		case 3: // Qualifying - Sábado
			return 1
		case 4: // Race - Domingo
			return 2
		}
	}
	return 0
}

// DebugPrint mostra a próxima sessão
func (s *F1Service) DebugPrint() {
	now := time.Now()
	fmt.Printf("🔍 DATA ATUAL: %s\n", now.Format("02/01/2006 15:04:05"))
	fmt.Printf("🏁 TEMPORADA: 2026\n")
	fmt.Printf("📅 Total de sessões futuras: %d\n\n", len(s.sessions))

	if len(s.sessions) == 0 {
		fmt.Println("❌ Nenhuma sessão futura encontrada!")
		return
	}

	next, err := s.GetNextSession()
	if err != nil {
		fmt.Printf("❌ Erro: %v\n", err)
		return
	}

	fmt.Printf("✅ PRÓXIMA SESSÃO:\n")
	fmt.Printf("   País: %s\n", next.Country)
	fmt.Printf("   Circuito: %s\n", next.Circuit)
	fmt.Printf("   Sessão: %s\n", next.SessionName)
	fmt.Printf("   Data: %s\n", next.StartTime.Format("02/01/2006 15:04:05"))
	fmt.Printf("   Round: %d\n", next.Round)

	// Mostra as próximas 5 sessões
	fmt.Printf("\n📅 PRÓXIMAS 5 SESSÕES:\n")
	count := 0
	for _, s := range s.sessions {
		if count >= 5 {
			break
		}
		if s.StartTime.After(now) {
			fmt.Printf("   %d. %s - %s (%s)\n",
				count+1,
				s.Country,
				s.SessionName,
				s.StartTime.Format("02/01 15:04"))
			count++
		}
	}
}
