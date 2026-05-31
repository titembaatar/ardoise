package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) ListTabs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tabs, err := db.GetActiveTabs(h.db)
	if err != nil {
		http.Error(w, "failed to fetch tabs", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(tabs)
}

func (h *Handler) GetTab(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tabId, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		http.Error(w, "failed to fetch tab", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tab)
}

func (h *Handler) CreateTab(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	waiterIdStr := r.FormValue("waiter_id")

	waiterId, err := strconv.Atoi(waiterIdStr)
	if err != nil {
		http.Error(w, "invalid waiter id", http.StatusBadRequest)
		return
	}

	tab, err := db.CreateTab(h.db, name, waiterId)
	if err != nil {
		http.Error(w, "failed to create tab", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tab)
}

func (h *Handler) CloseTab(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tabId, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	err = db.CloseTab(h.db, tabId)
	if err != nil {
		http.Error(w, "failed to close tab", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
