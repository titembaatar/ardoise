package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
	"ardoise/internal/models"
)

func (h *Handler) ListTabs(w http.ResponseWriter, r *http.Request) {
	tabs, err := db.GetActiveTabs(h.db)
	if err != nil {
		slog.Error("failed to fetch tabs", "error", err)
		http.Error(w, "failed to fetch tabs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tabs)
}

func (h *Handler) GetTab(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		slog.Error("failed to fetch tab", "tab_id", tabId, "error", err)
		http.Error(w, "failed to fetch tab", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tab)
}

func (h *Handler) CreateTab(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	waiterId, err := strconv.Atoi(r.FormValue("waiter_id"))
	if err != nil {
		http.Error(w, "invalid waiter id", http.StatusBadRequest)
		return
	}

	tab, err := db.CreateTab(h.db, name, waiterId)
	if err != nil {
		slog.Error("failed to create tab", "name", name, "waiter_id", waiterId, "error", err)
		http.Error(w, "failed to create tab", http.StatusInternalServerError)
		return
	}

	slog.Info("tab created", "id", tab.Id, "display_id", tab.DisplayId, "name", tab.Name)
	h.broadcastTabChanged(tab.Id)
	http.Redirect(w, r, fmt.Sprintf("/tabs/%d/rounds/new", tab.Id), http.StatusSeeOther)
}

func (h *Handler) UpdateTab(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	if err := db.UpdateTab(h.db, tabId, name); err != nil {
		slog.Error("failed to update tab", "tab_id", tabId, "error", err)
		http.Error(w, "failed to update tab", http.StatusInternalServerError)
		return
	}

	slog.Info("tab renamed", "tab_id", tabId, "name", name)
	h.broadcastTabChanged(tabId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CloseTab(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	paymentMethod := r.FormValue("payment_method")

	var tabSnapshot models.Tab
	var waiterName string
	shouldPrint := false
	if h.printer != nil {
		if tab, err := db.GetTab(h.db, tabId); err == nil {
			if waiter, err := db.GetWaiter(h.db, tab.WaiterId); err == nil {
				tabSnapshot = tab
				waiterName = waiter.Name
				shouldPrint = true
			}
		}
	}

	if err := db.CloseTab(h.db, tabId, paymentMethod); err != nil {
		slog.Error("failed to close tab", "tab_id", tabId, "error", err)
		http.Error(w, "failed to close tab", http.StatusInternalServerError)
		return
	}

	slog.Info("tab closed", "tab_id", tabId, "payment_method", paymentMethod)
	h.broadcastTabChanged(tabId)

	if shouldPrint {
		go h.printer.PrintTabPaid(tabSnapshot, waiterName, paymentMethod)
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteTab(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteTab(h.db, tabId); err != nil {
		slog.Error("failed to delete tab", "id", tabId, "error", err)
		http.Error(w, "failed to delete tab", http.StatusInternalServerError)
		return
	}

	slog.Info("tab deleted", "id", tabId)
	h.broadcastTabChanged(tabId)
	http.Redirect(w, r, "/history", http.StatusSeeOther)
}

func (h *Handler) PrintTabPaid(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	if h.printer == nil {
		http.Error(w, "printer not configured", http.StatusServiceUnavailable)
		return
	}

	paymentMethod := r.FormValue("payment_method") // optional for API

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		slog.Error("failed to fetch tab for printing", "tab_id", tabId, "error", err)
		http.Error(w, "failed to fetch tab", http.StatusInternalServerError)
		return
	}

	waiter, err := db.GetWaiter(h.db, tab.WaiterId)
	if err != nil {
		slog.Error("failed to fetch waiter for printing", "waiter_id", tab.WaiterId, "error", err)
		http.Error(w, "failed to fetch waiter", http.StatusInternalServerError)
		return
	}

	if err := h.printer.PrintTabPaid(tab, waiter.Name, paymentMethod); err != nil {
		slog.Error("failed to print tab paid receipt", "tab_id", tabId, "error", err)
		http.Error(w, "failed to print tab paid receipt", http.StatusInternalServerError)
		return
	}

	slog.Info("tab paid receipt printed", "tab_id", tabId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PrintTabDetails(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	if h.printer == nil {
		http.Error(w, "printer not configured", http.StatusServiceUnavailable)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		slog.Error("failed to fetch tab for printing", "tab_id", tabId, "error", err)
		http.Error(w, "failed to fetch tab", http.StatusInternalServerError)
		return
	}

	waiter, err := db.GetWaiter(h.db, tab.WaiterId)
	if err != nil {
		slog.Error("failed to fetch waiter for printing", "waiter_id", tab.WaiterId, "error", err)
		http.Error(w, "failed to fetch waiter", http.StatusInternalServerError)
		return
	}

	if err := h.printer.PrintTabDetails(tab, waiter.Name); err != nil {
		slog.Error("failed to print tab details receipt", "tab_id", tabId, "error", err)
		http.Error(w, "failed to print tab details receipt", http.StatusInternalServerError)
		return
	}

	slog.Info("tab details receipt printed", "tab_id", tabId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PrintTabCustomer(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	if h.printer == nil {
		http.Error(w, "printer not configured", http.StatusServiceUnavailable)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		slog.Error("failed to fetch tab for printing", "tab_id", tabId, "error", err)
		http.Error(w, "failed to fetch tab", http.StatusInternalServerError)
		return
	}

	waiter, err := db.GetWaiter(h.db, tab.WaiterId)
	if err != nil {
		slog.Error("failed to fetch waiter for printing", "waiter_id", tab.WaiterId, "error", err)
		http.Error(w, "failed to fetch waiter", http.StatusInternalServerError)
		return
	}

	if err := h.printer.PrintTabCustomer(tab, waiter.Name); err != nil {
		slog.Error("failed to print customer tab receipt", "tab_id", tabId, "error", err)
		http.Error(w, "failed to print customer tab receipt", http.StatusInternalServerError)
		return
	}

	slog.Info("customer tab receipt printed", "tab_id", tabId)
	w.WriteHeader(http.StatusNoContent)
}
