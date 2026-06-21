package handlers

import (
	"database/sql"
	"net/http"

	"ardoise/internal/db"
	"ardoise/internal/printer"
)

type Handler struct {
	db              *sql.DB
	printer         *printer.Printer
	barName         string
	printerDefaults db.PrinterSettings
}

func New(database *sql.DB, p *printer.Printer, barName string, printerDefaults db.PrinterSettings) *Handler {
	return &Handler{
		db:              database,
		printer:         p,
		barName:         barName,
		printerDefaults: printerDefaults,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	h.registerPageRoutes(mux)
	h.registerTabRoutes(mux)
	h.registerWaiterRoutes(mux)
	h.registerCategoryRoutes(mux)
	h.registerItemRoutes(mux)
	h.registerVariantRoutes(mux)
	h.registerAddonRoutes(mux)
	h.registerAdminRoutes(mux)
	h.registerStatsRoutes(mux)
}

func (h *Handler) registerPageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.PageTabs)
	mux.HandleFunc("GET /setup", h.PageSetup)
	mux.HandleFunc("GET /history", h.PageHistory)
	mux.HandleFunc("GET /tabs/{id}", h.PageTab)
	mux.HandleFunc("GET /tabs/{id}/rounds/new", h.PageNewRound)
	mux.HandleFunc("GET /rounds/new", h.PageNewRound)

	mux.HandleFunc("GET /fragments/history/tabs/{id}/rounds", h.FragmentHistoryTabRounds)
	mux.HandleFunc("GET /fragments/picker", h.FragmentPicker)

	mux.HandleFunc("POST /setup", h.PostSetup)
	mux.HandleFunc("GET /login", h.PageLogin)
	mux.HandleFunc("POST /login", h.PostLogin)
	mux.HandleFunc("POST /logout", h.PostLogout)

	mux.HandleFunc("GET /account", h.requireLogin(h.PageAccount))
	mux.HandleFunc("POST /account/pin", h.requireLogin(h.PostAccountPin))
	mux.HandleFunc("POST /account/sort-alpha", h.requireLogin(h.PostAccountSortAlpha))
}

func (h *Handler) registerTabRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tabs", h.ListTabs)
	mux.HandleFunc("GET /api/tabs/{id}", h.GetTab)
	mux.HandleFunc("POST /api/tabs", h.CreateTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/update", h.UpdateTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/close", h.CloseTab)

	mux.HandleFunc("POST /api/tabs/{id}/rounds", h.CreateRound)
	mux.HandleFunc("POST /api/rounds", h.CreateRoundWithTab)
	mux.HandleFunc("DELETE /api/tabs/{id}/rounds/{round_id}", h.CancelRound)
	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/close", h.CloseRound)
	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/items/{item_id}", h.requireAdmin(h.UpdateRoundItem))
	mux.HandleFunc("DELETE /api/tabs/{id}/rounds/{round_id}/items/{item_id}", h.requireAdmin(h.DeleteRoundItem))

	mux.HandleFunc("POST /api/tabs/{id}/print", h.PrintTab)
	mux.HandleFunc("POST /api/tabs/{id}/print/detail", h.PrintDetailTab)
}

func (h *Handler) registerWaiterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/waiters", h.ListWaiters)
	mux.HandleFunc("POST /api/waiters", h.CreateWaiter)
}

func (h *Handler) registerCategoryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/categories", h.ListCategories)
	mux.HandleFunc("GET /api/categories/{id}/subcategories", h.ListSubCategories)
	mux.HandleFunc("POST /api/categories", h.CreateCategory)
	mux.HandleFunc("POST /api/categories/{id}/subcategories", h.CreateSubCategory)
}

func (h *Handler) registerItemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/items", h.ListItems)
	mux.HandleFunc("POST /api/items", h.CreateItem)
}

func (h *Handler) registerVariantRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/items/{id}/variants", h.requireAdmin(h.CreateVariant))
	mux.HandleFunc("PATCH /api/items/{id}/variants/{variant_id}", h.requireAdmin(h.UpdateVariant))
	mux.HandleFunc("DELETE /api/items/{id}/variants/{variant_id}", h.requireAdmin(h.DeleteVariant))

	mux.HandleFunc("PATCH /api/items/{id}/variants/{variant_id}/default", h.requireAdmin(h.SetVariantDefault))
	mux.HandleFunc("DELETE /api/items/{id}/variants/default", h.requireAdmin(h.ClearVariantDefault))

	mux.HandleFunc("GET /api/variant-groups", h.requireAdmin(h.ListVariantGroups))
	mux.HandleFunc("POST /api/variant-groups", h.requireAdmin(h.CreateVariantGroup))
	mux.HandleFunc("PATCH /api/variant-groups/{id}", h.requireAdmin(h.UpdateVariantGroup))
	mux.HandleFunc("DELETE /api/variant-groups/{id}", h.requireAdmin(h.DeleteVariantGroup))

	mux.HandleFunc("POST /api/items/{id}/variant-groups/{group_id}/link", h.requireAdmin(h.LinkVariantGroup))
	mux.HandleFunc("DELETE /api/items/{id}/variant-groups/{group_id}/link", h.requireAdmin(h.UnlinkVariantGroup))
	mux.HandleFunc("POST /api/subcategories/{id}/variant-groups/{group_id}/link", h.requireAdmin(h.LinkVariantGroup))
	mux.HandleFunc("DELETE /api/subcategories/{id}/variant-groups/{group_id}/link", h.requireAdmin(h.UnlinkVariantGroup))

	mux.HandleFunc("POST /api/variant-groups/{id}/items", h.requireAdmin(h.CreateVariantGroupItem))
	mux.HandleFunc("PATCH /api/variant-groups/{id}/items/{variant_id}", h.requireAdmin(h.UpdateVariantGroupItem))
	mux.HandleFunc("DELETE /api/variant-groups/{id}/items/{variant_id}", h.requireAdmin(h.DeleteVariantGroupItem))

	mux.HandleFunc("PATCH /api/variant-groups/{id}/items/{variant_id}/default", h.requireAdmin(h.SetVariantGroupItemDefault))
	mux.HandleFunc("DELETE /api/variant-groups/{id}/items/default", h.requireAdmin(h.ClearVariantGroupItemDefault))
}

func (h *Handler) registerAddonRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/items/{id}/addons", h.requireAdmin(h.CreateAddon))
	mux.HandleFunc("PATCH /api/items/{id}/addons/{addon_id}", h.requireAdmin(h.UpdateAddon))
	mux.HandleFunc("DELETE /api/items/{id}/addons/{addon_id}", h.requireAdmin(h.DeleteAddon))

	mux.HandleFunc("GET /api/addon-groups", h.requireAdmin(h.ListAddonGroups))
	mux.HandleFunc("POST /api/addon-groups", h.requireAdmin(h.CreateAddonGroup))
	mux.HandleFunc("PATCH /api/addon-groups/{id}", h.requireAdmin(h.UpdateAddonGroup))
	mux.HandleFunc("DELETE /api/addon-groups/{id}", h.requireAdmin(h.DeleteAddonGroup))

	mux.HandleFunc("POST /api/items/{id}/addon-groups/{group_id}/link", h.requireAdmin(h.LinkAddonGroup))
	mux.HandleFunc("DELETE /api/items/{id}/addon-groups/{group_id}/link", h.requireAdmin(h.UnlinkAddonGroup))
	mux.HandleFunc("POST /api/subcategories/{id}/addon-groups/{group_id}/link", h.requireAdmin(h.LinkSubCatAddonGroup))
	mux.HandleFunc("DELETE /api/subcategories/{id}/addon-groups/{group_id}/link", h.requireAdmin(h.UnlinkSubCatAddonGroup))

	mux.HandleFunc("POST /api/addon-groups/{id}/items", h.requireAdmin(h.CreateAddonGroupItem))
	mux.HandleFunc("PATCH /api/addon-groups/{id}/items/{addon_id}", h.requireAdmin(h.UpdateAddonGroupItem))
	mux.HandleFunc("DELETE /api/addon-groups/{id}/items/{addon_id}", h.requireAdmin(h.DeleteAddonGroupItem))
}

func (h *Handler) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /stats", h.requireAdmin(h.PageStats))
	mux.HandleFunc("POST /api/stats/print", h.requireAdmin(h.PrintStats))
	mux.HandleFunc("POST /api/stats/print/detail", h.requireAdmin(h.PrintDetailStats))
}

func (h *Handler) registerAdminRoutes(mux *http.ServeMux) {
	// pages
	mux.HandleFunc("GET /admin", h.requireAdmin(h.PageAdmin))
	mux.HandleFunc("GET /admin/waiters", h.requireAdmin(h.PageAdminWaiters))
	mux.HandleFunc("GET /admin/categories", h.requireAdmin(h.PageAdminCategories))
	mux.HandleFunc("GET /admin/items", h.requireAdmin(h.PageAdminItems))
	mux.HandleFunc("GET /admin/variants", h.requireAdmin(h.PageAdminVariants))
	mux.HandleFunc("GET /admin/addons", h.requireAdmin(h.PageAdminAddons))
	mux.HandleFunc("GET /admin/csv", h.requireAdmin(h.PageAdminCSV))
	mux.HandleFunc("GET /admin/printer", h.requireAdmin(h.PageAdminPrinter))

	// fragments
	mux.HandleFunc("GET /fragments/admin/waiters", h.requireAdmin(h.FragmentAdminWaiters))
	mux.HandleFunc("GET /fragments/admin/categories", h.requireAdmin(h.FragmentAdminCategories))
	mux.HandleFunc("GET /fragments/admin/items", h.requireAdmin(h.FragmentAdminItems))
	mux.HandleFunc("GET /fragments/admin/items/filter", h.requireAdmin(h.FragmentAdminItemsFilter))
	mux.HandleFunc("GET /fragments/admin/variant-groups", h.requireAdmin(h.FragmentAdminVariantGroups))
	mux.HandleFunc("GET /fragments/admin/addon-groups", h.requireAdmin(h.FragmentAdminAddonGroups))
	mux.HandleFunc("GET /fragments/admin/csv", h.requireAdmin(h.FragmentAdminCSV))
	mux.HandleFunc("GET /fragments/admin/printer", h.requireAdmin(h.FragmentAdminPrinter))

	// waiters
	mux.HandleFunc("POST /api/admin/waiters/{id}/toggle", h.requireAdmin(h.ToggleWaiterAdmin))
	mux.HandleFunc("POST /api/admin/waiters/{id}/toggle-sort", h.requireAdmin(h.ToggleWaiterSortAlpha))
	mux.HandleFunc("PATCH /api/admin/waiters/{id}", h.requireAdmin(h.UpdateWaiter))
	mux.HandleFunc("DELETE /api/admin/waiters/{id}", h.requireAdmin(h.DeleteWaiter))
	mux.HandleFunc("POST /api/admin/waiters/{id}/reset-pin", h.requireAdmin(h.ResetWaiterPin))

	//tabs
	mux.HandleFunc("DELETE /api/admin/tabs/{id}", h.requireAdmin(h.DeleteTab))

	// categories
	mux.HandleFunc("PATCH /api/admin/categories/{id}", h.requireAdmin(h.UpdateCategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", h.requireAdmin(h.DeleteCategory))
	mux.HandleFunc("PATCH /api/admin/subcategories/{id}", h.requireAdmin(h.UpdateSubCategory))
	mux.HandleFunc("DELETE /api/admin/subcategories/{id}", h.requireAdmin(h.DeleteSubCategory))

	// items
	mux.HandleFunc("POST /api/admin/items/{id}/toggle", h.requireAdmin(h.ToggleItem))
	mux.HandleFunc("PATCH /api/admin/items/{id}", h.requireAdmin(h.UpdateItem))
	mux.HandleFunc("DELETE /api/admin/items/{id}", h.requireAdmin(h.DeleteItem))

	// csv
	mux.HandleFunc("GET /api/admin/csv/export", h.requireAdmin(h.ExportCSV))
	mux.HandleFunc("POST /api/admin/csv/import", h.requireAdmin(h.ImportCSV))

	// settings
	mux.HandleFunc("PATCH /api/admin/settings/printer", h.requireAdmin(h.UpdatePrinterSettings))
}
