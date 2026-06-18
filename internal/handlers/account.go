package handlers

import (
	"log/slog"
	"net/http"

	"ardoise/internal/db"
)

func (h *Handler) PageAccount(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	h.render(w, "account.html", templateData{
		Title:         "Mon compte",
		ShowNav:       true,
		ActiveNav:     "account",
		IsAdmin:       waiter.IsAdmin,
		CurrentWaiter: &waiter,
		FirstPin:      r.URL.Query().Get("first") == "1",
	})
}

func (h *Handler) PostAccountPin(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	pin := r.FormValue("pin")
	if len(pin) != 4 {
		http.Error(w, "pin must be 4 digits", http.StatusBadRequest)
		return
	}

	if err := db.SetWaiterPin(h.db, waiterId, pin); err != nil {
		slog.Error("failed to set pin", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to set pin", http.StatusInternalServerError)
		return
	}

	slog.Info("waiter changed their pin", "waiter_id", waiterId)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) PostAccountSortAlpha(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	if err := db.ToggleWaiterSortAlpha(h.db, waiterId); err != nil {
		slog.Error("failed to toggle sort_alpha", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to toggle sort", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
