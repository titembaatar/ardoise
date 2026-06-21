package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) ListAddonGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := db.GetAddonGroups(h.db)
	if err != nil {
		slog.Error("failed to get addon groups", "error", err)
		http.Error(w, "failed to get addon groups", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func (h *Handler) CreateAddonGroup(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	group, err := db.CreateAddonGroup(h.db, name)
	if err != nil {
		slog.Error("failed to create addon group", "error", err)
		http.Error(w, "failed to create addon group", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group created", "id", group.Id, "name", name)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

func (h *Handler) UpdateAddonGroup(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	if err := db.UpdateAddonGroup(h.db, id, name); err != nil {
		slog.Error("failed to update addon group", "id", id, "error", err)
		http.Error(w, "failed to update addon group", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group updated", "id", id, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteAddonGroup(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteAddonGroup(h.db, id); err != nil {
		slog.Error("failed to delete addon group", "id", id, "error", err)
		http.Error(w, "failed to delete addon group", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CreateAddonGroupItem(w http.ResponseWriter, r *http.Request) {
	groupId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	item, err := db.CreateAddonGroupItem(h.db, groupId, name)
	if err != nil {
		slog.Error("failed to create addon group item", "group_id", groupId, "error", err)
		http.Error(w, "failed to create addon group item", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group item created", "id", item.Id, "group_id", groupId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateAddonGroupItem(w http.ResponseWriter, r *http.Request) {
	addonId, err := strconv.Atoi(r.PathValue("addon_id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	if err := db.UpdateAddonGroupItem(h.db, addonId, name); err != nil {
		slog.Error("failed to update addon group item", "id", addonId, "error", err)
		http.Error(w, "failed to update addon group item", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group item updated", "id", addonId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteAddonGroupItem(w http.ResponseWriter, r *http.Request) {
	addonId, err := strconv.Atoi(r.PathValue("addon_id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteAddonGroupItem(h.db, addonId); err != nil {
		slog.Error("failed to delete addon group item", "id", addonId, "error", err)
		http.Error(w, "failed to delete addon group item", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group item deleted", "id", addonId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) LinkAddonGroup(w http.ResponseWriter, r *http.Request) {
	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	groupId, err := strconv.Atoi(r.PathValue("group_id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	if err := db.LinkAddonGroup(h.db, itemId, groupId); err != nil {
		slog.Error("failed to link addon group", "item_id", itemId, "group_id", groupId, "error", err)
		http.Error(w, "failed to link addon group", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group linked", "item_id", itemId, "group_id", groupId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UnlinkAddonGroup(w http.ResponseWriter, r *http.Request) {
	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	groupId, err := strconv.Atoi(r.PathValue("group_id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	if err := db.UnlinkAddonGroup(h.db, itemId, groupId); err != nil {
		slog.Error("failed to unlink addon group", "item_id", itemId, "group_id", groupId, "error", err)
		http.Error(w, "failed to unlink addon group", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group unlinked", "item_id", itemId, "group_id", groupId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) LinkSubCatAddonGroup(w http.ResponseWriter, r *http.Request) {
	subCatId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid sub category id", http.StatusBadRequest)
		return
	}

	groupId, err := strconv.Atoi(r.PathValue("group_id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	if err := db.LinkSubCatAddonGroup(h.db, subCatId, groupId); err != nil {
		slog.Error("failed to link addon group to sub category", "sub_cat_id", subCatId, "group_id", groupId, "error", err)
		http.Error(w, "failed to link addon group", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group linked", "sub_cat_id", subCatId, "group_id", groupId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UnlinkSubCatAddonGroup(w http.ResponseWriter, r *http.Request) {
	subCatId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid sub category id", http.StatusBadRequest)
		return
	}

	groupId, err := strconv.Atoi(r.PathValue("group_id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	if err := db.UnlinkSubCatAddonGroup(h.db, subCatId, groupId); err != nil {
		slog.Error("failed to unlink addon group from sub category", "sub_cat_id", subCatId, "group_id", groupId, "error", err)
		http.Error(w, "failed to unlink addon group", http.StatusInternalServerError)
		return
	}

	slog.Info("addon group unlinked", "sub_cat_id", subCatId, "group_id", groupId)
	w.WriteHeader(http.StatusNoContent)
}
