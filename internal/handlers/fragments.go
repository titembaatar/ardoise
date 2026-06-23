package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
	"ardoise/internal/models"
)

func (h *Handler) FragmentPicker(w http.ResponseWriter, r *http.Request) {
	catId, err := strconv.Atoi(r.URL.Query().Get("cat_id"))
	if err != nil {
		http.Error(w, "cat ID invalid", http.StatusBadRequest)
		return
	}

	var subCatId *int
	if v := r.URL.Query().Get("sub_cat_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err == nil {
			subCatId = &id
		}
	}

	var activeSubCatId int
	if subCatId != nil {
		activeSubCatId = *subCatId
	}

	categories, err := db.GetCategories(h.db)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetSubCategories(h.db, catId)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	items, err := db.GetItems(h.db, &catId, subCatId, false, h.getSortAlpha(r))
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
	if err := t.ExecuteTemplate(w, "picker-fragment", templateData{
		ActiveCatId:    catId,
		ActiveSubCatId: activeSubCatId,
		Categories:     categories,
		SubCategories:  subCategories,
		Items:          items,
	}); err != nil {
		slog.Error("template error: ", "error", err)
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
	activeCatId, _ := strconv.Atoi(r.URL.Query().Get("cat_id"))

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

	subCatAddonGroups := make(map[int][]models.AddonGroup)
	for _, sc := range subCategories {
		groups, _ := db.GetSubCatAddonGroups(h.db, sc.Id)
		subCatAddonGroups[sc.Id] = groups
	}

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		slog.Error("failed to fetch addon groups", "error", err)
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-categories", templateData{
		Categories:        categories,
		SubCategories:     subCategories,
		AddonGroups:       addonGroups,
		SubCatAddonGroups: subCatAddonGroups,
		ActiveCatId:       activeCatId,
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

	for i, item := range items {
		variants, _ := db.GetVariantsAdmin(h.db, item.Id)
		items[i].Variants = variants
		vgs, _ := db.GetItemVariantGroups(h.db, item.Id)
		items[i].VariantGroups = vgs
		ags, _ := db.GetItemAddonGroups(h.db, item.Id)
		items[i].AddonGroups = ags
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

	variantGroups, err := db.GetVariantGroups(h.db)
	if err != nil {
		slog.Error("failed to fetch variant groups", "error", err)
		http.Error(w, "failed to fetch variant groups", http.StatusInternalServerError)
		return
	}

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		slog.Error("failed to fetch addon groups", "error", err)
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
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
		VariantGroups: variantGroups,
		AddonGroups:   addonGroups,
		ActiveCatId:   0,
	}); err != nil {
		slog.Error("template error", "template", "admin-items", "error", err)
	}
}

func (h *Handler) FragmentAdminVariantGroups(w http.ResponseWriter, r *http.Request) {
	activeVariantGroupId, _ := strconv.Atoi(r.URL.Query().Get("variant_group_id"))

	variantGroups, err := db.GetVariantGroups(h.db)
	if err != nil {
		slog.Error("failed to fetch variant groups", "error", err)
		http.Error(w, "failed to fetch variant groups", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-variant-groups", templateData{
		VariantGroups:        variantGroups,
		ActiveVariantGroupId: activeVariantGroupId,
	}); err != nil {
		slog.Error("template error", "template", "admin-variant-groups", "error", err)
	}
}

func (h *Handler) FragmentAdminAddonGroups(w http.ResponseWriter, r *http.Request) {
	activeAddonGroupId, _ := strconv.Atoi(r.URL.Query().Get("addon_group_id"))

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		slog.Error("failed to fetch addon groups", "error", err)
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-addon-groups", templateData{
		AddonGroups:        addonGroups,
		ActiveAddonGroupId: activeAddonGroupId,
	}); err != nil {
		slog.Error("template error", "template", "admin-addon-groups", "error", err)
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

	for i, item := range items {
		variants, _ := db.GetVariantsAdmin(h.db, item.Id)
		items[i].Variants = variants
		vgs, _ := db.GetItemVariantGroups(h.db, item.Id)
		items[i].VariantGroups = vgs
		ags, _ := db.GetItemAddonGroups(h.db, item.Id)
		items[i].AddonGroups = ags
	}

	var subCategories []models.SubCategory
	if activeCatId != 0 {
		subCategories, err = db.GetSubCategories(h.db, activeCatId)
		if err != nil {
			slog.Error("failed to fetch subcategories", "error", err)
			http.Error(w, "failed to fetch subcategories", http.StatusInternalServerError)
			return
		}
	}

	variantGroups, err := db.GetVariantGroups(h.db)
	if err != nil {
		slog.Error("failed to fetch variant groups", "error", err)
		http.Error(w, "failed to fetch variant groups", http.StatusInternalServerError)
		return
	}

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		slog.Error("failed to fetch addon groups", "error", err)
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
		return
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
		VariantGroups:  variantGroups,
		AddonGroups:    addonGroups,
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

func (h *Handler) FragmentAdminPrinter(w http.ResponseWriter, r *http.Request) {
	settings := db.GetPrinterSettings(h.db, h.printerDefaults)

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "admin-printer", templateData{
		PrinterSettings: &settings,
	}); err != nil {
		slog.Error("template error", "template", "admin-printer", "error", err)
	}
}

func (h *Handler) FragmentHistoryTabRounds(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		http.Error(w, "tab not found", http.StatusNotFound)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "history-tab-rounds", tab); err != nil {
		slog.Error("template error", "template", "history-tab-rounds", "error", err)
	}
}
