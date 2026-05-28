package handlers

import (
	"net/http"
    "encoding/json"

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
