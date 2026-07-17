package handlers

import (
	"log/slog"
	"net/http"

	"ardoise/internal/db"
)

func (h *Handler) PageAccount(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	base := h.base(r, "Mon compte")
	base.ShowNav = true
	base.ActiveNav = "account"
	base.IsAdmin = waiter.IsAdmin

	h.render(w, "pages/account.html", AccountData{
		Base:          base,
		CurrentWaiter: &waiter,
		FirstPin:      r.URL.Query().Get("first") == "1",
		Themes:        h.themes,
		Accents:       []string{"pink", "red", "orange", "yellow", "green", "blue", "cyan", "purple"},
	})
}

func (h *Handler) PostAccountPin(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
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
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := db.ToggleWaiterSortAlpha(h.db, waiterId); err != nil {
		slog.Error("failed to toggle sort_alpha", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to toggle sort", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PostWaiterTheme(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	theme := r.FormValue("theme")
	if theme == "" {
		http.Error(w, "theme required", http.StatusBadRequest)
		return
	}

	if err := db.SetWaiterTheme(h.db, waiterId, theme); err != nil {
		slog.Error("failed to set waiter theme", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to set theme", http.StatusInternalServerError)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		slog.Error("failed to fetch waiter after theme change", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to fetch waiter", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "theme-picker", themePickerFragmentData{
		CurrentWaiter: &waiter,
		Themes:        h.themes,
	})
}

func (h *Handler) PostWaiterAccent(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	accent := r.FormValue("accent")
	if accent == "" {
		http.Error(w, "accent required", http.StatusBadRequest)
		return
	}

	if err := db.SetWaiterAccent(h.db, waiterId, accent); err != nil {
		slog.Error("failed to set waiter accent", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to set accent", http.StatusInternalServerError)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		slog.Error("failed to fetch waiter after accent change", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to fetch waiter", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "accent-picker", accentPickerFragmentData{
		CurrentWaiter: &waiter,
		Accents:       []string{"pink", "red", "orange", "yellow", "green", "blue", "cyan", "purple"},
	})
}

func (h *Handler) PostWaiterLightMode(w http.ResponseWriter, r *http.Request) {
	waiterId, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := db.ToggleWaiterLightMode(h.db, waiterId); err != nil {
		slog.Error("failed to toggle light mode", "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to toggle light mode", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
