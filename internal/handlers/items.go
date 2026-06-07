package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"ardoise/internal/db"
)

func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var categoryId *int
	var subCatId *int
	if v := r.URL.Query().Get("category_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, "invalid category_id", http.StatusBadRequest)
			return
		}

		categoryId = &id
	}

	if v := r.URL.Query().Get("sub_cat_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, "invalid sub_cat_id", http.StatusBadRequest)
			return
		}

		subCatId = &id
	}

	items, err := db.GetItems(h.db, categoryId, subCatId, false, true)
	if err != nil {
		slog.Error("failed to fetch items", "error", err)
		http.Error(w, "failed to fetch items", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(items)
}

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	categoryIdStr := r.FormValue("category_id")
	priceStr := r.FormValue("price")
	subCatIdStr := r.FormValue("sub_cat_id")
	if name == "" || categoryIdStr == "" || priceStr == "" {
		http.Error(w, "name, category_id and price required", http.StatusBadRequest)
		return
	}

	categoryId, err := strconv.Atoi(categoryIdStr)
	if err != nil {
		http.Error(w, "invalid category_id", http.StatusBadRequest)
		return
	}

	price, err := strconv.Atoi(priceStr)
	if err != nil {
		http.Error(w, "invalid price", http.StatusBadRequest)
		return
	}

	if price < 0 {
		http.Error(w, "price must be greater than 0", http.StatusBadRequest)
		return
	}

	var subCatId *int
	if subCatIdStr != "" {
		id, err := strconv.Atoi(subCatIdStr)
		if err != nil {
			http.Error(w, "invalid sub_cat_id", http.StatusBadRequest)
			return
		}

		subCatId = &id
	}

	item, err := db.CreateItem(h.db, name, categoryId, subCatId, price)
	if err != nil {
		slog.Error("failed to create item", "name", name, "category_id", categoryId, "error", err)
		http.Error(w, "failed to create item", http.StatusInternalServerError)
		return
	}

	slog.Info("item created", "id", item.Id, "name", item.Name, "price", item.Price)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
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

	price, err := strconv.Atoi(r.FormValue("price"))
	if err != nil || price < 0 {
		http.Error(w, "invalid price", http.StatusBadRequest)
		return
	}

	if err := db.UpdateItem(h.db, id, name, price); err != nil {
		slog.Error("failed to update item", "id", id, "error", err)
		http.Error(w, "failed to update item", http.StatusInternalServerError)
		return
	}

	slog.Info("item updated", "id", id, "name", name, "price", price)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteItem(h.db, id); err != nil {
		slog.Error("failed to delete item", "id", id, "error", err)
		if strings.Contains(err.Error(), "FOREIGN KEY") {
			http.Error(w, "impossible de supprimer: cet article a été commandé", http.StatusConflict)
			return
		}

		http.Error(w, "failed to delete item", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ToggleItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.ToggleItemAvailable(h.db, id); err != nil {
		slog.Error("failed to toggle item", "id", id, "error", err)
		http.Error(w, "failed to toggle item", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
