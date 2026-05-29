package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) CreateRound(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tabId, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	var input struct {
		WaiterId int             `json:"waiter_id"`
		Items    []db.RoundInput `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	round, err := db.CreateRound(h.db, tabId, input.WaiterId, input.Items)
	if err != nil {
		http.Error(w, "failed to create round", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(round)

	if h.printer != nil {
		tab, err := db.GetTab(h.db, tabId)
		if err != nil {
			log.Printf("print: failed to fetch tab: %v", err)
			return
		}
		waiter, err := db.GetWaiter(h.db, input.WaiterId)
		if err != nil {
			log.Printf("print: failed to fetch waiter: %v", err)
			return
		}
		go h.printer.PrintRound(round, tab.Name, waiter.Name)
	}
}
