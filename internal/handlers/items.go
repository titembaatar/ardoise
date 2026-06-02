package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	categogies, err := db.GetCategories(h.db)
	if err != nil {
		slog.Error("failed to fetch categories", "error", err)
		http.Error(w, "failed to fetch categories", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(categogies)
}

func (h *Handler) ListSubCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid category id", http.StatusBadRequest)
		return
	}

	subCategories, err := db.GetSubCategories(h.db, id)
	if err != nil {
		slog.Error("failed to fetch subcategories", "category_id", id, "error", err)
		http.Error(w, "failed to fetch subcategories", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(subCategories)
}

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

	items, err := db.GetItems(h.db, categoryId, subCatId, false)
	if err != nil {
		slog.Error("failed to fetch items", "error", err)
		http.Error(w, "failed to fetch items", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(items)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	category, err := db.CreateCategory(h.db, name)
	if err != nil {
		slog.Error("failed to create category", "name", name, "error", err)
		http.Error(w, "failed to create category", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}

func (h *Handler) CreateSubCategory(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	categoryId, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid category id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	subCategory, err := db.CreateSubCategory(h.db, categoryId, name)
	if err != nil {
		slog.Error("failed to create subcategory", "category_id", categoryId, "name", name, "error", err)
		http.Error(w, "failed to create subcategory", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(subCategory)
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
		slog.Error("failed to create item", "name", name, "error", err)
		http.Error(w, "failed to create item", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}
