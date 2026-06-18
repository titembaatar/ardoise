package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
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

	waiter, pin, err := db.CreateWaiter(h.db, name, false)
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
	json.NewEncoder(w).Encode(map[string]any{
		"id":   waiter.Id,
		"name": waiter.Name,
		"pin":  pin,
	})
}

func (h *Handler) UpdateWaiter(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	if err := db.UpdateWaiter(h.db, id, name); err != nil {
		slog.Error("failed to update waiter", "id", id, "error", err)
		http.Error(w, "failed to update waiter", http.StatusInternalServerError)
		return
	}

	slog.Info("waiter updated", "id", id, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteWaiter(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteWaiter(h.db, id); err != nil {
		slog.Error("failed to delete waiter", "id", id, "error", err)
		http.Error(w, "failed to delete waiter", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ToggleWaiterAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.ToggleWaiterAdmin(h.db, id); err != nil {
		slog.Error("failed to toggle waiter", "id", id, "error", err)
		http.Error(w, "failed to toggle waiter", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ToggleWaiterSortAlpha(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.ToggleWaiterSortAlpha(h.db, id); err != nil {
		slog.Error("failed to toggle sort alpha", "id", id, "error", err)
		http.Error(w, "failed to toggle sort", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ResetWaiterPin(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	waiter, err := db.GetWaiter(h.db, id)
	if err != nil {
		http.Error(w, "waiter not found", http.StatusNotFound)
		return
	}

	pin, err := db.ResetWaiterPin(h.db, id)
	if err != nil {
		slog.Error("failed to reset pin", "id", id, "error", err)
		http.Error(w, "failed to reset pin", http.StatusInternalServerError)
		return
	}

	slog.Info("pin reset", "id", id, "name", waiter.Name)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"name": waiter.Name,
		"pin":  pin,
	})
}
