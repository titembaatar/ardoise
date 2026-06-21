package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"ardoise/internal/db"
)

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	categories, err := db.GetCategories(h.db)
	if err != nil {
		slog.Error("failed to fetch categories", "error", err)
		http.Error(w, "failed to fetch categories", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(categories)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	category, err := db.CreateCategory(h.db, name)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			http.Error(w, "a category with that name already exists", http.StatusConflict)
			return
		}

		slog.Error("failed to create category", "name", name, "error", err)
		http.Error(w, "failed to create category", http.StatusInternalServerError)
		return
	}

	slog.Info("category created", "id", category.Id, "name", category.Name)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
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

	if err := db.UpdateCategory(h.db, id, name); err != nil {
		slog.Error("failed to update category", "id", id, "error", err)
		http.Error(w, "failed to update category", http.StatusInternalServerError)
		return
	}

	slog.Info("category updated", "id", id, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteCategory(h.db, id); err != nil {
		slog.Error("failed to delete category", "id", id, "error", err)
		http.Error(w, "failed to delete category", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListSubCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := strconv.Atoi(r.PathValue("id"))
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

func (h *Handler) CreateSubCategory(w http.ResponseWriter, r *http.Request) {
	categoryId, err := strconv.Atoi(r.PathValue("id"))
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

	slog.Info("subcategory created", "id", subCategory.Id, "name", subCategory.Name, "category_id", categoryId)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(subCategory)
}

func (h *Handler) UpdateSubCategory(w http.ResponseWriter, r *http.Request) {
	catId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid category id", http.StatusBadRequest)
		return
	}

	subCatId, err := strconv.Atoi(r.PathValue("sub_cat_id"))
	if err != nil {
		http.Error(w, "invalid subcategory id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	if err := db.UpdateSubCategory(h.db, catId, subCatId, name); err != nil {
		slog.Error("failed to update subcategory", "category_id", catId, "id", subCatId, "error", err)
		http.Error(w, "failed to update subcategory", http.StatusInternalServerError)
		return
	}

	slog.Info("subcategory updated", "category_id", catId, "id", subCatId, "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteSubCategory(w http.ResponseWriter, r *http.Request) {
	catId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid category id", http.StatusBadRequest)
		return
	}

	subCatId, err := strconv.Atoi(r.PathValue("sub_cat_id"))
	if err != nil {
		http.Error(w, "invalid subcategory id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteSubCategory(h.db, catId, subCatId); err != nil {
		slog.Error("failed to delete subcategory", "category_id", catId, "id", subCatId, "error", err)
		http.Error(w, "failed to delete subcategory", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
