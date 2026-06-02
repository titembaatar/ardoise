package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"ardoise/internal/db"
)

func (h *Handler) ListWaiters(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		slog.Error("failed to fetch waiters", "error", err)
		http.Error(w, "failed to fetch waiters", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(waiters)
}

func (h *Handler) CreateWaiter(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	waiter, err := db.CreateWaiter(h.db, name, false)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			http.Error(w, "a waiter with that name already exists", http.StatusConflict)
			return
		}

		slog.Error("failed to create waiter", "name", name, "error", err)
		http.Error(w, "failed to create waiter", http.StatusInternalServerError)
		return
	}

	slog.Info("waiter created", "id", waiter.Id, "name", waiter.Name)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(waiter)
}
