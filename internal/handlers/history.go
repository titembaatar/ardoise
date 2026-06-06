package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ardoise/internal/db"
)

func (h *Handler) PageHistory(w http.ResponseWriter, r *http.Request) {
	if _, ok := getWaiterIdFromCookie(r); !ok {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	isAdmin := h.getIsAdmin(r)
	date := time.Now()

	if isAdmin {
		if d := r.URL.Query().Get("date"); d != "" {
			parsed, err := time.Parse("2006-01-02", d)
			if err == nil {
				date = parsed
			}
		}
	}

	tabs, err := db.GetClosedTabs(h.db, date)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	h.render(w, "history.html", templateData{
		Title:     "Historique",
		ShowNav:   true,
		ActiveNav: "history",
		IsAdmin:   isAdmin,
		Tabs:      tabs,
		Date:      date,
	})
}

func (h *Handler) PageHistoryTab(w http.ResponseWriter, r *http.Request) {
	if _, ok := getWaiterIdFromCookie(r); !ok {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		http.Error(w, "ardoise introuvable", http.StatusNotFound)
		return
	}

	if tab.Status != "paid" {
		http.Error(w, "ardoise introuvable", http.StatusNotFound)
		return
	}

	h.render(w, "history_tab.html", templateData{
		Title:   tab.Name,
		BackURL: "/history",
		Tab:     tab,
		IsAdmin: h.getIsAdmin(r),
	})
}

func (h *Handler) DeleteTab(w http.ResponseWriter, r *http.Request) {
    tabId, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        http.Error(w, "identifiant invalide", http.StatusBadRequest)
        return
    }

    if err := db.DeleteTab(h.db, tabId); err != nil {
        slog.Error("failed to delete tab", "id", tabId, "error", err)
        http.Error(w, "failed to delete tab", http.StatusInternalServerError)
        return
    }

    slog.Info("tab deleted", "id", tabId)

    http.Redirect(w, r, "/history", http.StatusSeeOther)
}
