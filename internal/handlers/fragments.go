package handlers

import (
	"net/http"
	"strconv"

	"ardoise/internal/db"
	"ardoise/internal/models"
)

type tabsListFragmentData struct {
	Tabs []models.Tab
}

type tabContentFragmentData struct {
	Tab        models.Tab
	HasPrinter bool
}

type pickerFragmentData struct {
	ActiveCatId    int
	ActiveSubCatId int
	Categories     []models.Category
	SubCategories  []models.SubCategory
	Items          []models.Item
}

type waitersFragmentData struct {
	Waiters []models.Waiter
}

type categoriesFragmentData struct {
	Categories        []models.Category
	SubCategories     []models.SubCategory
	AddonGroups       []models.AddonGroup
	SubCatAddonGroups map[int][]models.AddonGroup
	ActiveCatId       int
}

type itemsFragmentData struct {
	Items          []models.Item
	Categories     []models.Category
	SubCategories  []models.SubCategory
	VariantGroups  []models.VariantGroup
	AddonGroups    []models.AddonGroup
	ActiveCatId    int
	ActiveSubCatId int
	SubCatBar      []models.SubCategory
}

type variantGroupsFragmentData struct {
	VariantGroups        []models.VariantGroup
	ActiveVariantGroupId int
}

type addonGroupsFragmentData struct {
	AddonGroups        []models.AddonGroup
	ActiveAddonGroupId int
}

type itemsFilterFragmentData struct {
	Items          []models.Item
	SubCatBar      []models.SubCategory
	VariantGroups  []models.VariantGroup
	AddonGroups    []models.AddonGroup
	ActiveCatId    int
	ActiveSubCatId int
}

type printerFragmentData struct {
	PrinterSettings *db.PrinterSettings
}

type themePickerFragmentData struct {
	CurrentWaiter *models.Waiter
	Themes        []string
}

type accentPickerFragmentData struct {
	CurrentWaiter *models.Waiter
	Accents       []string
}

func (h *Handler) FragmentTabsList(w http.ResponseWriter, r *http.Request) {
	tabs, err := db.GetActiveTabs(h.db)
	if err != nil {
		http.Error(w, "failed to fetch tabs", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "tabs-list", tabsListFragmentData{Tabs: tabs})
}

func (h *Handler) FragmentTabContent(w http.ResponseWriter, r *http.Request) {
	tabId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid tab id", http.StatusBadRequest)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		http.Error(w, "tab not found", http.StatusBadRequest)
		return
	}

	h.renderFragment(w, "tab-content", tabContentFragmentData{
		Tab:        tab,
		HasPrinter: h.printer != nil,
	})
}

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

	h.renderFragment(w, "picker-fragment", pickerFragmentData{
		ActiveCatId:    catId,
		ActiveSubCatId: activeSubCatId,
		Categories:     categories,
		SubCategories:  subCategories,
		Items:          items,
	})
}

func (h *Handler) FragmentAdminWaiters(w http.ResponseWriter, r *http.Request) {
	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		http.Error(w, "failed to fetch waiters", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "admin-waiters", waitersFragmentData{Waiters: waiters})
}

func (h *Handler) FragmentAdminCategories(w http.ResponseWriter, r *http.Request) {
	activeCatId, _ := strconv.Atoi(r.URL.Query().Get("cat_id"))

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

	subCatAddonGroups := make(map[int][]models.AddonGroup)
	for _, sc := range subCategories {
		groups, _ := db.GetSubCatAddonGroups(h.db, sc.Id)
		subCatAddonGroups[sc.Id] = groups
	}

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "admin-categories", categoriesFragmentData{
		Categories:        categories,
		SubCategories:     subCategories,
		AddonGroups:       addonGroups,
		SubCatAddonGroups: subCatAddonGroups,
		ActiveCatId:       activeCatId,
	})
}

func (h *Handler) FragmentAdminItems(w http.ResponseWriter, r *http.Request) {
	items, err := db.GetItems(h.db, nil, nil, true, true)
	if err != nil {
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
		http.Error(w, "failed to fetch categories", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetAllSubCategories(h.db)
	if err != nil {
		http.Error(w, "failed to fetch subcategories", http.StatusInternalServerError)
		return
	}

	variantGroups, err := db.GetVariantGroups(h.db)
	if err != nil {
		http.Error(w, "failed to fetch variant groups", http.StatusInternalServerError)
		return
	}

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "admin-items", itemsFragmentData{
		Items:         items,
		Categories:    categories,
		SubCategories: subCategories,
		VariantGroups: variantGroups,
		AddonGroups:   addonGroups,
		ActiveCatId:   0,
	})
}

func (h *Handler) FragmentAdminVariantGroups(w http.ResponseWriter, r *http.Request) {
	activeVariantGroupId, _ := strconv.Atoi(r.URL.Query().Get("variant_group_id"))

	variantGroups, err := db.GetVariantGroups(h.db)
	if err != nil {
		http.Error(w, "failed to fetch variant groups", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "admin-variant-groups", variantGroupsFragmentData{
		VariantGroups:        variantGroups,
		ActiveVariantGroupId: activeVariantGroupId,
	})
}

func (h *Handler) FragmentAdminAddonGroups(w http.ResponseWriter, r *http.Request) {
	activeAddonGroupId, _ := strconv.Atoi(r.URL.Query().Get("addon_group_id"))

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
		return
	}

	h.renderFragment(w, "admin-addon-groups", addonGroupsFragmentData{
		AddonGroups:        addonGroups,
		ActiveAddonGroupId: activeAddonGroupId,
	})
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
			http.Error(w, "failed to fetch subcategories", http.StatusInternalServerError)
			return
		}
	}

	variantGroups, err := db.GetVariantGroups(h.db)
	if err != nil {
		http.Error(w, "failed to fetch variant groups", http.StatusInternalServerError)
		return
	}

	addonGroups, err := db.GetAddonGroups(h.db)
	if err != nil {
		http.Error(w, "failed to fetch addon groups", http.StatusInternalServerError)
		return
	}

	templateName := "admin-items-section"
	if activeSubCatId != 0 {
		templateName = "admin-items-list"
	}

	h.renderFragment(w, templateName, itemsFilterFragmentData{
		Items:          items,
		SubCatBar:      subCategories,
		VariantGroups:  variantGroups,
		AddonGroups:    addonGroups,
		ActiveCatId:    activeCatId,
		ActiveSubCatId: activeSubCatId,
	})
}

func (h *Handler) FragmentAdminCSV(w http.ResponseWriter, r *http.Request) {
	h.renderFragment(w, "admin-csv", nil)
}

func (h *Handler) FragmentAdminPrinter(w http.ResponseWriter, r *http.Request) {
	settings := db.GetPrinterSettings(h.db, h.printerDefaults)

	h.renderFragment(w, "admin-printer", printerFragmentData{
		PrinterSettings: &settings,
	})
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

	h.renderFragment(w, "history-tab-rounds", tab)
}
