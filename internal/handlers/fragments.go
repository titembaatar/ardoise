package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) getSortAlpha(r *http.Request) bool {
	id, ok := getWaiterIdFromCookie(r)
	if !ok {
		return true
	}

	waiter, err := db.GetWaiter(h.db, id)
	if err != nil {
		return true
	}

	return waiter.SortAlpha
}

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
