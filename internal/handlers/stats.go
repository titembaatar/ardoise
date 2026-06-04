package handlers

import (
	"log/slog"
	"net/http"
	"time"

	"ardoise/internal/db"
)

type statsPeriod struct {
	label string
	from  time.Time
	to    time.Time
}

func getPeriod(key string) statsPeriod {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	switch key {
	case "week":
		weekday := int(today.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		from := today.AddDate(0, 0, -(weekday - 1))
		return statsPeriod{"Cette semaine", from, today}
	case "month":
		from := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		return statsPeriod{"Ce mois", from, today}
	default:
		return statsPeriod{"Aujourd'hui", today, today}
	}
}

func (h *Handler) PageStats(w http.ResponseWriter, r *http.Request) {
	periodKey := r.URL.Query().Get("period")
	if periodKey == "" {
		periodKey = "day"
	}

	period := getPeriod(periodKey)

	stats, err := db.GetStats(h.db, period.from, period.to)
	if err != nil {
		slog.Error("failed to get stats", "error", err)
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	h.render(w, "stats.html", templateData{
		Title:        "Stats",
		ShowNav:      true,
		ActiveNav:    "stats",
		IsAdmin:      true,
		Stats:        &stats,
		ActivePeriod: periodKey,
	})
}
