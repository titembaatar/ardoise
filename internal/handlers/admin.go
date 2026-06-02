package handlers

import (
	"log"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) basicAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// FIXME: if password is empty, auth is skipped for dev
		if h.adminPassword == "" {
			next(w, r)
			return
		}

		_, pass, ok := r.BasicAuth()
		if !ok || pass != h.adminPassword {
			w.Header().Set("WWW-Authenticate", `Basic realm="Ardoise Admin"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func (h *Handler) PageAdmin(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin.html", templateData{
		Title:   "Admin",
		BackURL: "/",
		IsAdmin: true,
	})
}

func (h *Handler) FragmentAdminWaiters(w http.ResponseWriter, r *http.Request) {
	waiters, err := db.GetWaiters(h.db)
	if err != nil {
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
		log.Printf("template error: %v", err)
	}
}

func (h *Handler) FragmentAdminCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := db.GetCategories(h.db)
	if err != nil {
		http.Error(w, "failed to fetch categories", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetAllSubCategories(h.db)
	if err != nil {
		http.Error(w, "failed to fetch sub categories", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-categories",
		templateData{
			Categories:    categories,
			SubCategories: subCategories,
		}); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (h *Handler) FragmentAdminItems(w http.ResponseWriter, r *http.Request) {
	items, err := db.GetItems(h.db, nil, nil, true)
	if err != nil {
		http.Error(w, "failed to fetch items", http.StatusInternalServerError)
		return
	}

	categories, err := db.GetCategories(h.db)
	if err != nil {
		http.Error(w, "failed to fetch categories", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetAllSubCategories(h.db)
	if err != nil {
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
	}); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (h *Handler) ToggleItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.ToggleItemAvailable(h.db, id); err != nil {
		log.Printf("failed to toggle item: %v", err)
		http.Error(w, "failed to toggle item", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ToggleWaiter(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.ToggleWaiterAdmin(h.db, id); err != nil {
		log.Printf("failed to toggle waiter: %v", err)
		http.Error(w, "failed to toggle waiter", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AdminDeleteItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteItem(h.db, id); err != nil {
		log.Printf("failed to delete item: %v", err)
		http.Error(w, "failed to delete item", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AdminDeleteWaiter(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteWaiter(h.db, id); err != nil {
		log.Printf("failed to delete waiter: %v", err)
		http.Error(w, "failed to delete waiter", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AdminDeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteCategory(h.db, id); err != nil {
		log.Printf("failed to delete category: %v", err)
		http.Error(w, "failed to delete category", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AdminDeleteSubCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := db.DeleteSubCategory(h.db, id); err != nil {
		log.Printf("failed to delete subcategory: %v", err)
		http.Error(w, "failed to delete subcategory", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
