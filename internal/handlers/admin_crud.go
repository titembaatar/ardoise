package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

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
