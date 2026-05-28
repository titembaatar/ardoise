package handlers

import (
	"net/http"
    "encoding/json"

	"ardoise/internal/db"
)

func (h *Handler) ListWaiters(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    waiters, err := db.GetWaiters(h.db)
    if err != nil {
        http.Error(w, "failed to fetch waiters", http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(waiters)
}

func (h *Handler) CreateWaiter(w http.ResponseWriter, r *http.Request) {
    var input struct {
        Name string `json:"name"`
    }
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    waiter, err := db.CreateWaiter(h.db, input.Name)
    if err != nil {
        http.Error(w, "failed to create waiter", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(waiter)
}
