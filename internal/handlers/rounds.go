package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
	"ardoise/internal/models"
)

func (h *Handler) CreateRound(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	var input struct {
		WaiterId int             `json:"waiter_id"`
		Items    []db.RoundInput `json:"items"`
		ClientId string          `json:"client_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if input.WaiterId <= 0 {
		http.Error(w, "invalid waiter_id", http.StatusBadRequest)
		return
	}
	if len(input.Items) == 0 {
		http.Error(w, "round must contain at least one item", http.StatusBadRequest)
		return
	}

	round, isReplay, err := db.CreateRound(h.db, tabId, input.WaiterId, input.Items, input.ClientId)
	if err != nil {
		slog.Error("failed to create round", "tab_id", tabId, "waiter_id", input.WaiterId, "error", err)
		http.Error(w, "failed to create round", http.StatusInternalServerError)
		return
	}

	if isReplay {
		slog.Info("round create replayed, returning original", "tab_id", tabId, "round_id", round.Id, "client_id", input.ClientId)
	} else {
		slog.Info("round created", "tab_id", tabId, "round_id", round.Id, "round_num", round.RoundNum, "sub_total", round.SubTotal)
		h.broadcastTabChanged(tabId)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(round)

	if !isReplay && h.printer != nil {
		tab, err := db.GetTab(h.db, tabId)
		if err != nil {
			slog.Error("print: failed to fetch tab", "tab_id", tabId, "error", err)
			return
		}

		waiter, err := db.GetWaiter(h.db, input.WaiterId)
		if err != nil {
			slog.Error("print: failed to fetch waiter", "waiter_id", input.WaiterId, "error", err)
			return
		}

		go h.printer.PrintRound(round, tab.Name, waiter.Name)
	}
}

func (h *Handler) CreateRoundWithTab(w http.ResponseWriter, r *http.Request) {
	var input struct {
		TabName  string          `json:"tab_name"`
		WaiterId int             `json:"waiter_id"`
		Items    []db.RoundInput `json:"items"`
		ClientId string          `json:"client_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if input.WaiterId <= 0 {
		http.Error(w, "invalid waiter_id", http.StatusBadRequest)
		return
	}

	if len(input.Items) == 0 {
		http.Error(w, "round must contain at least one item", http.StatusBadRequest)
		return
	}

	tab, round, isReplay, err := db.CreateTabWithRound(h.db, input.TabName, input.WaiterId, input.Items, input.ClientId)
	if err != nil {
		slog.Error("failed to create tab with round", "error", err)
		http.Error(w, "failed to create tab with round", http.StatusInternalServerError)
		return
	}

	if isReplay {
		slog.Info("tab+round create replayed, returning original", "tab_id", tab.Id, "round_id", round.Id, "client_id", input.ClientId)
	} else {
		slog.Info("tab created with round", "tab_id", tab.Id, "round_id", round.Id, "sub_total", round.SubTotal)
		h.broadcastTabChanged(tab.Id)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tab)

	if !isReplay && h.printer != nil {
		waiter, err := db.GetWaiter(h.db, input.WaiterId)
		if err != nil {
			slog.Error("print: failed to fetch waiter", "error", err)
			return
		}

		go h.printer.PrintRound(round, tab.Name, waiter.Name)
	}
}

func (h *Handler) CancelRound(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	roundId, err := strconv.Atoi(r.PathValue("round_id"))
	if err != nil {
		http.Error(w, "invalid round id", http.StatusBadRequest)
		return
	}

	if err := db.CancelRound(h.db, roundId); err != nil {
		slog.Error("failed to cancel round", "round_id", roundId, "error", err)
		http.Error(w, "failed to cancel round", http.StatusInternalServerError)
		return
	}

	slog.Info("round cancelled", "round_id", roundId)
	h.broadcastTabChanged(tabId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CloseRound(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	roundId, err := strconv.Atoi(r.PathValue("round_id"))
	if err != nil {
		http.Error(w, "invalid round id", http.StatusBadRequest)
		return
	}

	paymentMethod := r.FormValue("payment_method")

	var roundSnapshot models.Round
	var tabDisplayId string
	var waiterName string
	shouldPrint := false
	if h.printer != nil {
		if round, displayId, err := db.GetRoundForPrint(h.db, roundId); err == nil {
			if waiter, err := db.GetWaiter(h.db, round.WaiterId); err == nil {
				roundSnapshot = round
				tabDisplayId = displayId
				waiterName = waiter.Name
				shouldPrint = true
			}
		}
	}

	if err := db.CloseRound(h.db, roundId, paymentMethod); err != nil {
		slog.Error("failed to close round", "round_id", roundId, "error", err)
		http.Error(w, "failed to close round", http.StatusInternalServerError)
		return
	}

	slog.Info("round closed", "round_id", roundId, "payment_method", paymentMethod)
	h.broadcastTabChanged(tabId)

	if shouldPrint {
		go h.printer.PrintRoundPaid(roundSnapshot, tabDisplayId, waiterName, paymentMethod)
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateRoundItem(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	roundId, err := strconv.Atoi(r.PathValue("round_id"))
	if err != nil {
		http.Error(w, "invalid round id", http.StatusBadRequest)
		return
	}

	itemId, err := strconv.Atoi(r.PathValue("item_id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	qty, err := strconv.Atoi(r.FormValue("quantity"))
	if err != nil {
		http.Error(w, "invalid quantity", http.StatusBadRequest)
		return
	}

	if err := db.UpdateRoundItem(h.db, roundId, itemId, qty); err != nil {
		slog.Error("failed to update round item", "round_id", roundId, "item_id", itemId, "error", err)
		http.Error(w, "failed to update round item", http.StatusInternalServerError)
		return
	}

	slog.Info("round item updated", "round_id", roundId, "item_id", itemId, "quantity", qty)
	h.broadcastTabChanged(tabId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteRoundItem(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	roundId, err := strconv.Atoi(r.PathValue("round_id"))
	if err != nil {
		http.Error(w, "invalid round id", http.StatusBadRequest)
		return
	}

	itemId, err := strconv.Atoi(r.PathValue("item_id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteRoundItem(h.db, roundId, itemId); err != nil {
		slog.Error("failed to delete round item", "round_id", roundId, "item_id", itemId, "error", err)
		http.Error(w, "failed to delete round item", http.StatusInternalServerError)
		return
	}

	slog.Info("round item deleted", "round_id", roundId, "item_id", itemId)
	h.broadcastTabChanged(tabId)
	w.WriteHeader(http.StatusNoContent)
}
