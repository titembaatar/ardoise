package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"ardoise/internal/db"
)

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

func (h *Handler) ToggleWaiterSortAlpha(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := db.ToggleWaiterSortAlpha(h.db, id); err != nil {
		slog.Error("failed to toggle sort alpha", "id", id, "error", err)
		http.Error(w, "failed to toggle sort", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateWaiter(w http.ResponseWriter, r *http.Request) {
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
	if err := db.UpdateWaiter(h.db, id, name); err != nil {
		slog.Error("failed to update waiter", "id", id, "error", err)
		http.Error(w, "failed to update waiter", http.StatusInternalServerError)
		return
	}
	slog.Info("waiter updated", "id", id, "name", name)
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

func (h *Handler) UpdateSubCategory(w http.ResponseWriter, r *http.Request) {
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
	if err := db.UpdateSubCategory(h.db, id, name); err != nil {
		slog.Error("failed to update subcategory", "id", id, "error", err)
		http.Error(w, "failed to update subcategory", http.StatusInternalServerError)
		return
	}
	slog.Info("subcategory updated", "id", id, "name", name)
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

func (h *Handler) AdminDeleteItem(w http.ResponseWriter, r *http.Request) {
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

	var price *int
	if v := r.FormValue("price"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 0 {
			http.Error(w, "invalid price", http.StatusBadRequest)
			return
		}
		price = &p
	}

	variant, err := db.CreateVariant(h.db, itemId, name, price)
	if err != nil {
		slog.Error("failed to create variant", "item_id", itemId, "error", err)
		http.Error(w, "failed to create variant", http.StatusInternalServerError)
		return
	}

	slog.Info("variant created", "id", variant.Id, "item_id", itemId, "name", name)

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SetVariantDefault(w http.ResponseWriter, r *http.Request) {
	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	variantId, err := strconv.Atoi(r.PathValue("vid"))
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
func (h *Handler) UpdateVariant(w http.ResponseWriter, r *http.Request) {
	variantId, err := strconv.Atoi(r.PathValue("vid"))
	if err != nil {
		http.Error(w, "invalid variant id", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	var price *int
	if v := r.FormValue("price"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 0 {
			http.Error(w, "invalid price", http.StatusBadRequest)
			return
		}
		price = &p
	}

	if err := db.UpdateVariant(h.db, variantId, name, price); err != nil {
		slog.Error("failed to update variant", "id", variantId, "error", err)
		http.Error(w, "failed to update variant", http.StatusInternalServerError)
		return
	}

	slog.Info("variant updated", "id", variantId, "name", name)

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteVariant(w http.ResponseWriter, r *http.Request) {
	variantId, err := strconv.Atoi(r.PathValue("vid"))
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
