package handlers

import (
	"fmt"
	"log/slog"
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
	items, err := db.GetItems(h.db, nil, nil, true)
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

func (h *Handler) ToggleWaiter(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.ToggleWaiterAdmin(h.db, id); err != nil {
		slog.Error("failed to toggle waiter", "id", id, "error", err)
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
		slog.Error("failed to delete item", "id", id, "error", err)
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
		slog.Error("failed to delete waiter", "id", id, "error", err)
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
		slog.Error("failed to delete category", "id", id, "error", err)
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
		slog.Error("failed to delete subcategory", "id", id, "error", err)
		http.Error(w, "failed to delete subcategory", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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

	items, err := db.GetItems(h.db, categoryId, subCatId, true)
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

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="ardoise-items.csv"`)
	if err := db.ExportItems(h.db, w); err != nil {
		slog.Error("failed to export items", "error", err)
	}
}

func (h *Handler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "failed to read uploaded file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	imported, skipped, warned, err := db.ImportItems(h.db, file)
	if err != nil {
		slog.Error("csv import failed", "error", err)
		http.Error(w, "import failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("csv import complete", "imported", imported, "skipped", skipped, "warned", warned)

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"imported":%d,"skipped":%d,"warned":%d}`, imported, skipped, warned)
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
    if err != nil || price <= 0 {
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
