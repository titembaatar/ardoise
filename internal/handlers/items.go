package handlers

import (
	"net/http"
    "encoding/json"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    categogies, err := db.GetCategories(h.db)
    if err != nil {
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
        http.Error(w, "failed to fetch sub categories", http.StatusInternalServerError)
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

    items, err := db.GetItems(h.db, categoryId, subCatId)
    if err != nil {
        http.Error(w, "failed to fetch items", http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(items)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
    var input struct {
        Name string `json:"name"`
    }

    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    category, err := db.CreateCategory(h.db, input.Name)
    if err != nil {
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

    var input struct {
        Name string `json:"name"`
    }

    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    subCategory, err := db.CreateSubCategory(h.db, categoryId, input.Name)
    if err != nil {
        http.Error(w, "failed to create sub category", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(subCategory)
}

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
    var input struct {
        Name       string `json:"name"`
        CategoryId int    `json:"category_id"`
        SubCatId   *int   `json:"sub_cat_id"`
        Price      int    `json:"price"`
    }
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    item, err := db.CreateItem(h.db, input.Name, input.CategoryId, input.SubCatId, input.Price)
    if err != nil {
        http.Error(w, "failed to create item", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(item)
}
