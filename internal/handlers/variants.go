package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) CreateVariant(w http.ResponseWriter, r *http.Request) {
	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	price, priceMod := parsePriceFields(r)
	variant, err := db.CreateVariant(h.db, itemId, name, price, priceMod)
	if err != nil {
		slog.Error("failed to create variant", "item_id", itemId, "error", err)
		http.Error(w, "failed to create variant", http.StatusInternalServerError)
		return
	}

	slog.Info("variant created", "id", variant.Id, "item_id", itemId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateVariant(w http.ResponseWriter, r *http.Request) {
	variantId, err := strconv.Atoi(r.PathValue("variant_id"))
	if err != nil {
		http.Error(w, "invalid variant id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	price, priceMod := parsePriceFields(r)
	if err := db.UpdateVariant(h.db, variantId, name, price, priceMod); err != nil {
		slog.Error("failed to update variant", "id", variantId, "error", err)
		http.Error(w, "failed to update variant", http.StatusInternalServerError)
		return
	}

	slog.Info("variant updated", "id", variantId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteVariant(w http.ResponseWriter, r *http.Request) {
	variantId, err := strconv.Atoi(r.PathValue("variant_id"))
	if err != nil {
		http.Error(w, "invalid variant id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteVariant(h.db, variantId); err != nil {
		slog.Error("failed to delete variant", "id", variantId, "error", err)
		http.Error(w, "failed to delete variant", http.StatusInternalServerError)
		return
	}

	slog.Info("variant deleted", "id", variantId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SetVariantDefault(w http.ResponseWriter, r *http.Request) {
	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	variantId, err := strconv.Atoi(r.PathValue("variant_id"))
	if err != nil {
		http.Error(w, "invalid variant id", http.StatusBadRequest)
		return
	}

	if err := db.SetVariantDefault(h.db, itemId, variantId); err != nil {
		slog.Error("failed to set variant default", "item_id", itemId, "variant_id", variantId, "error", err)
		http.Error(w, "failed to set variant default", http.StatusInternalServerError)
		return
	}

	slog.Info("variant default set", "item_id", itemId, "variant_id", variantId)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ClearVariantDefault(w http.ResponseWriter, r *http.Request) {
	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	if err := db.SetVariantDefault(h.db, itemId, 0); err != nil {
		slog.Error("failed to clear variant default", "item_id", itemId, "error", err)
		http.Error(w, "failed to clear variant default", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
