package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) CreateAddon(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	addon, err := db.CreateAddon(h.db, id, name)
	if err != nil {
		slog.Error("failed to create addon", "id", id, "error", err)
		http.Error(w, "failed to create addon", http.StatusInternalServerError)
		return
	}

	slog.Info("addon created", "id", addon.Id, "name", addon.Name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateAddon(w http.ResponseWriter, r *http.Request) {
	addonId, err := strconv.Atoi(r.PathValue("addon_id"))
	if err != nil {
		http.Error(w, "invalid addon id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	if err := db.UpdateAddon(h.db, addonId, name); err != nil {
		slog.Error("failed to update addon", "id", addonId, "error", err)
		http.Error(w, "failed to update variant", http.StatusInternalServerError)
		return
	}

	slog.Info("addon updated", "id", addonId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteAddon(w http.ResponseWriter, r *http.Request) {
	addonId, err := strconv.Atoi(r.PathValue("addon_id"))
	if err != nil {
		http.Error(w, "invalid addon id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteAddon(h.db, addonId); err != nil {
		slog.Error("failed to delete addon", "id", addonId, "error", err)
		http.Error(w, "failed to delete addon", http.StatusInternalServerError)
		return
	}

	slog.Info("addon deleted", "id", addonId)
	w.WriteHeader(http.StatusNoContent)
}
