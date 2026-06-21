package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) ListVariantGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := db.GetVariantGroups(h.db)
	if err != nil {
		slog.Error("failed to get variant groups", "error", err)
		http.Error(w, "failed to get variant groups", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func (h *Handler) CreateVariantGroup(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	group, err := db.CreateVariantGroup(h.db, name)
	if err != nil {
		slog.Error("failed to create variant group", "error", err)
		http.Error(w, "failed to create variant group", http.StatusInternalServerError)
		return
	}

	slog.Info("variant group created", "id", group.Id, "name", name)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

func (h *Handler) UpdateVariantGroup(w http.ResponseWriter, r *http.Request) {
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

	if err := db.UpdateVariantGroup(h.db, id, name); err != nil {
		slog.Error("failed to update variant group", "id", id, "error", err)
		http.Error(w, "failed to update variant group", http.StatusInternalServerError)
		return
	}

	slog.Info("variant group updated", "id", id, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteVariantGroup(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteVariantGroup(h.db, id); err != nil {
		slog.Error("failed to delete variant group", "id", id, "error", err)
		http.Error(w, "failed to delete variant group", http.StatusInternalServerError)
		return
	}

	slog.Info("variant group deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CreateVariantGroupItem(w http.ResponseWriter, r *http.Request) {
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

	price, priceMod := parsePriceFields(r)
	item, err := db.CreateVariantGroupItem(h.db, groupId, name, price, priceMod)
	if err != nil {
		slog.Error("failed to create variant group item", "group_id", groupId, "error", err)
		http.Error(w, "failed to create variant group item", http.StatusInternalServerError)
		return
	}

	if err := db.PropagateNewVariantGroupItem(h.db, groupId, name, price, priceMod); err != nil {
		slog.Warn("failed to propagate variant group item", "group_id", groupId, "error", err)
	}

	slog.Info("variant group item created", "id", item.Id, "group_id", groupId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateVariantGroupItem(w http.ResponseWriter, r *http.Request) {
	groupId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	variantId, err := strconv.Atoi(r.PathValue("variant_id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	items, err := db.GetVariantGroupItems(h.db, groupId)
	if err != nil {
		http.Error(w, "failed to get group items", http.StatusInternalServerError)
		return
	}

	var oldName string
	for _, item := range items {
		if item.Id == variantId {
			oldName = item.Name
			break
		}
	}

	price, priceMod := parsePriceFields(r)
	if err := db.UpdateVariantGroupItem(h.db, variantId, name, price, priceMod); err != nil {
		slog.Error("failed to update variant group item", "id", variantId, "error", err)
		http.Error(w, "failed to update variant group item", http.StatusInternalServerError)
		return
	}

	if oldName != "" {
		if err := db.PropagateVariantGroupItem(h.db, groupId, oldName, name, price, priceMod); err != nil {
			slog.Warn("failed to propagate variant group item update", "group_id", groupId, "error", err)
		}
	}

	slog.Info("variant group item updated", "id", variantId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteVariantGroupItem(w http.ResponseWriter, r *http.Request) {
	groupId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	variantId, err := strconv.Atoi(r.PathValue("variant_id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	items, err := db.GetVariantGroupItems(h.db, groupId)
	if err != nil {
		http.Error(w, "failed to get group items", http.StatusInternalServerError)
		return
	}

	var name string
	for _, item := range items {
		if item.Id == variantId {
			name = item.Name
			break
		}
	}

	if err := db.DeleteVariantGroupItem(h.db, variantId); err != nil {
		slog.Error("failed to delete variant group item", "id", variantId, "error", err)
		http.Error(w, "failed to delete variant group item", http.StatusInternalServerError)
		return
	}

	if name != "" {
		if err := db.PropagateDeleteVariantGroupItem(h.db, groupId, name); err != nil {
			slog.Warn("failed to propagate variant group item delete", "group_id", groupId, "error", err)
		}
	}

	slog.Info("variant group item deleted", "id", variantId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) LinkVariantGroup(w http.ResponseWriter, r *http.Request) {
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

	if err := db.LinkVariantGroup(h.db, itemId, groupId); err != nil {
		slog.Error("failed to link variant group", "item_id", itemId, "group_id", groupId, "error", err)
		http.Error(w, "failed to link variant group", http.StatusInternalServerError)
		return
	}

	slog.Info("variant group linked", "item_id", itemId, "group_id", groupId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UnlinkVariantGroup(w http.ResponseWriter, r *http.Request) {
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

	if err := db.UnlinkVariantGroup(h.db, itemId, groupId); err != nil {
		slog.Error("failed to unlink variant group", "item_id", itemId, "group_id", groupId, "error", err)
		http.Error(w, "failed to unlink variant group", http.StatusInternalServerError)
		return
	}

	slog.Info("variant group unlinked", "item_id", itemId, "group_id", groupId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SetVariantGroupItemDefault(w http.ResponseWriter, r *http.Request) {
	groupId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	variantId, err := strconv.Atoi(r.PathValue("variant_id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	if err := db.SetVariantGroupItemDefault(h.db, groupId, variantId); err != nil {
		slog.Error("failed to set variant group item default", "group_id", groupId, "variant_id", variantId, "error", err)
		http.Error(w, "failed to set variant group item default", http.StatusInternalServerError)
		return
	}

	slog.Info("variant group item default set", "group_id", groupId, "variant_id", variantId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ClearVariantGroupItemDefault(w http.ResponseWriter, r *http.Request) {
	groupId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}

	if err := db.SetVariantGroupItemDefault(h.db, groupId, 0); err != nil {
		slog.Error("failed to clear variant group item default", "group_id", groupId, "error", err)
		http.Error(w, "failed to clear variant group item default", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
