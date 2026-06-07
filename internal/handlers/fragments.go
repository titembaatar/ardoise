package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) FragmentItems(w http.ResponseWriter, r *http.Request) {
	catIdStr := r.URL.Query().Get("category_id")
	catId, err := strconv.Atoi(catIdStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	items, err := db.GetItems(h.db, &catId, nil, false, h.getSortAlpha(r))
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetSubCategories(h.db, catId)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "items-fragment", templateData{
		Items:         items,
		SubCategories: subCategories,
		ActiveCatId:   catId,
	}); err != nil {
		slog.Error("template error: ", "error", err)
	}
}

func (h *Handler) FragmentItemsFiltered(w http.ResponseWriter, r *http.Request) {
	catIdStr := r.URL.Query().Get("category_id")
	subCatIdStr := r.URL.Query().Get("sub_cat_id")
	catId, err := strconv.Atoi(catIdStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	subCatId, err := strconv.Atoi(subCatIdStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	items, err := db.GetItems(h.db, &catId, &subCatId, false, h.getSortAlpha(r))
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "items-only", templateData{
		Items: items,
	}); err != nil {
		slog.Error("template error", "error", err)
	}
}

func (h *Handler) FragmentAdminWaiters(w http.ResponseWriter, r *http.Request) {
	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		slog.Error("failed to fetch waiters", "error", err)
		http.Error(w, "failed to fetch waiters", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-waiters", templateData{Waiters: waiters}); err != nil {
		slog.Error("template error", "template", "admin-waiters", "error", err)
	}
}

func (h *Handler) FragmentAdminCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := db.GetCategories(h.db)
	if err != nil {
		slog.Error("failed to fetch categories", "error", err)
		http.Error(w, "failed to fetch categories", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetAllSubCategories(h.db)
	if err != nil {
		slog.Error("failed to fetch subcategories", "error", err)
		http.Error(w, "failed to fetch subcategories", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-categories", templateData{
		Categories:    categories,
		SubCategories: subCategories,
	}); err != nil {
		slog.Error("template error", "template", "admin-categories", "error", err)
	}
}

func (h *Handler) FragmentAdminItems(w http.ResponseWriter, r *http.Request) {
	items, err := db.GetItems(h.db, nil, nil, true, true)
	if err != nil {
		slog.Error("failed to fetch items", "error", err)
		http.Error(w, "failed to fetch items", http.StatusInternalServerError)
		return
	}

	categories, err := db.GetCategories(h.db)
	if err != nil {
		slog.Error("failed to fetch categories", "error", err)
		http.Error(w, "failed to fetch categories", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetAllSubCategories(h.db)
	if err != nil {
		slog.Error("failed to fetch subcategories", "error", err)
		http.Error(w, "failed to fetch subcategories", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-items", templateData{
		Items:         items,
		Categories:    categories,
		SubCategories: subCategories,
		ActiveCatId:   0,
	}); err != nil {
		slog.Error("template error", "template", "admin-items", "error", err)
	}
}

func (h *Handler) FragmentAdminItemsFilter(w http.ResponseWriter, r *http.Request) {
	var categoryId *int
	var subCatId *int
	var activeCatId int
	var activeSubCatId int
	if v := r.URL.Query().Get("category_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, "invalid category_id", http.StatusBadRequest)
			return
		}

		categoryId = &id
		activeCatId = id
	}

	if v := r.URL.Query().Get("sub_cat_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, "invalid sub_cat_id", http.StatusBadRequest)
			return
		}

		subCatId = &id
		activeSubCatId = id
	}

	items, err := db.GetItems(h.db, categoryId, subCatId, true, true)
	if err != nil {
		slog.Error("failed to fetch items", "error", err)
		http.Error(w, "failed to fetch items", http.StatusInternalServerError)
		return
	}

	var subCategories any
	if activeCatId != 0 {
		subCategories, err = db.GetSubCategories(h.db, activeCatId)
		if err != nil {
			slog.Error("failed to fetch subcategories", "error", err)
			http.Error(w, "failed to fetch subcategories", http.StatusInternalServerError)
			return
		}
	}

	templateName := "admin-items-section"
	if activeSubCatId != 0 {
		templateName = "admin-items-list"
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, templateName, templateData{
		Items:          items,
		SubCatBar:      subCategories,
		ActiveCatId:    activeCatId,
		ActiveSubCatId: activeSubCatId,
	}); err != nil {
		slog.Error("template error", "template", templateName, "error", err)
	}
}

func (h *Handler) FragmentAdminCSV(w http.ResponseWriter, r *http.Request) {
	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-csv", templateData{}); err != nil {
		slog.Error("template error", "template", "admin-csv", "error", err)
	}
}
