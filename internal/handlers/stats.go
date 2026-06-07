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

func (h *Handler) PrintStats(w http.ResponseWriter, r *http.Request) {
	if h.printer == nil {
		http.Error(w, "printer not configured", http.StatusServiceUnavailable)
		return
	}

	periodKey := r.URL.Query().Get("period")
	if periodKey == "" {
		periodKey = "day"
	}

	period := getPeriod(periodKey)
	stats, err := db.GetStats(h.db, period.from, period.to)
	if err != nil {
		slog.Error("failed to get stats for print", "error", err)
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	if err := h.printer.PrintStats(stats, period.label); err != nil {
		slog.Error("failed to print stats", "error", err)
		http.Error(w, "failed to print stats", http.StatusInternalServerError)
		return
	}

	slog.Info("stats printed", "period", periodKey)
	w.WriteHeader(http.StatusNoContent)
}
