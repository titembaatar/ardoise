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

	period := getPeriod(r)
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

	slog.Info("stats printed", "label", period.label)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PrintDetailStats(w http.ResponseWriter, r *http.Request) {
	if h.printer == nil {
		http.Error(w, "printer not configured", http.StatusServiceUnavailable)
		return
	}

	period := getPeriod(r)
	stats, err := db.GetStats(h.db, period.from, period.to)
	if err != nil {
		slog.Error("failed to get stats for detail print", "error", err)
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	if err := h.printer.PrintDetailStats(stats, period.label); err != nil {
		slog.Error("failed to print detail stats", "error", err)
		http.Error(w, "failed to print detail stats", http.StatusInternalServerError)
		return
	}

	slog.Info("detail stats printed", "label", period.label)
	w.WriteHeader(http.StatusNoContent)
}
