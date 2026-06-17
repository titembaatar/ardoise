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
	adminPassword   string
	printerDefaults db.PrinterSettings
}

func New(database *sql.DB, p *printer.Printer, barName string, adminPassword string, printerDefaults db.PrinterSettings) *Handler {
	return &Handler{
		db:              database,
		printer:         p,
		barName:         barName,
		adminPassword:   adminPassword,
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
	mux.HandleFunc("POST /logout", h.PostLogout)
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
	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/items/{item_id}", h.basicAuth(h.UpdateRoundItem))
	mux.HandleFunc("DELETE /api/tabs/{id}/rounds/{round_id}/items/{item_id}", h.basicAuth(h.DeleteRoundItem))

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
	mux.HandleFunc("POST /api/admin/items/{id}/variants", h.basicAuth(h.CreateVariant))
	mux.HandleFunc("PATCH /api/admin/items/{id}/variants/{vid}", h.basicAuth(h.UpdateVariant))
	mux.HandleFunc("DELETE /api/admin/items/{id}/variants/{vid}", h.basicAuth(h.DeleteVariant))

	mux.HandleFunc("PATCH /api/admin/items/{id}/variants/{vid}/default", h.basicAuth(h.SetVariantDefault))
	mux.HandleFunc("DELETE /api/admin/items/{id}/variants/default", h.basicAuth(h.ClearVariantDefault))
	mux.HandleFunc("POST /api/admin/items/{id}/variant-groups/{gid}/link", h.basicAuth(h.LinkVariantGroup))
	mux.HandleFunc("DELETE /api/admin/items/{id}/variant-groups/{gid}/link", h.basicAuth(h.UnlinkVariantGroup))

	mux.HandleFunc("GET /api/admin/variant-groups", h.ListVariantGroups)
	mux.HandleFunc("POST /api/admin/variant-groups", h.CreateVariantGroup)
	mux.HandleFunc("PATCH /api/admin/variant-groups/{id}", h.UpdateVariantGroup)
	mux.HandleFunc("DELETE /api/admin/variant-groups/{id}", h.DeleteVariantGroup)

	mux.HandleFunc("POST /api/admin/variant-groups/{id}/items", h.CreateVariantGroupItem)
	mux.HandleFunc("PATCH /api/admin/variant-groups/{id}/items/{vid}", h.UpdateVariantGroupItem)
	mux.HandleFunc("DELETE /api/admin/variant-groups/{id}/items/{vid}", h.DeleteVariantGroupItem)
	mux.HandleFunc("PATCH /api/admin/variant-groups/{id}/items/{vid}/default", h.basicAuth(h.SetVariantGroupItemDefault))
	mux.HandleFunc("DELETE /api/admin/variant-groups/{id}/items/default", h.basicAuth(h.ClearVariantGroupItemDefault))

	mux.HandleFunc("POST /api/admin/subcategories/{id}/variant-groups/{gid}/link", h.basicAuth(h.LinkVariantGroup))
	mux.HandleFunc("DELETE /api/admin/subcategories/{id}/variant-groups/{gid}/link", h.basicAuth(h.UnlinkVariantGroup))
}

func (h *Handler) registerAddonRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/admin/items/{id}/addons", h.basicAuth(h.CreateAddon))
	mux.HandleFunc("PATCH /api/admin/items/{id}/addons/{aid}", h.basicAuth(h.UpdateAddon))
	mux.HandleFunc("DELETE /api/admin/items/{id}/addons/{aid}", h.basicAuth(h.DeleteAddon))

	mux.HandleFunc("GET /api/admin/addon-groups", h.ListAddonGroups)
	mux.HandleFunc("POST /api/admin/addon-groups", h.CreateAddonGroup)
	mux.HandleFunc("PATCH /api/admin/addon-groups/{id}", h.UpdateAddonGroup)
	mux.HandleFunc("DELETE /api/admin/addon-groups/{id}", h.DeleteAddonGroup)

	mux.HandleFunc("POST /api/admin/addon-groups/{id}/items", h.CreateAddonGroupItem)
	mux.HandleFunc("PATCH /api/admin/addon-groups/{id}/items/{aid}", h.UpdateAddonGroupItem)
	mux.HandleFunc("DELETE /api/admin/addon-groups/{id}/items/{aid}", h.DeleteAddonGroupItem)

	mux.HandleFunc("POST /api/admin/items/{id}/addon-groups/{gid}/link", h.basicAuth(h.LinkAddonGroup))
	mux.HandleFunc("DELETE /api/admin/items/{id}/addon-groups/{gid}/link", h.basicAuth(h.UnlinkAddonGroup))

	mux.HandleFunc("POST /api/admin/subcategories/{id}/addon-groups/{gid}/link", h.basicAuth(h.LinkSubCatAddonGroup))
	mux.HandleFunc("DELETE /api/admin/subcategories/{id}/addon-groups/{gid}/link", h.basicAuth(h.UnlinkSubCatAddonGroup))

}

func (h *Handler) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /stats", h.basicAuth(h.PageStats))
	mux.HandleFunc("POST /api/stats/print", h.basicAuth(h.PrintStats))
	mux.HandleFunc("POST /api/stats/print/detail", h.basicAuth(h.PrintDetailStats))
}

func (h *Handler) registerAdminRoutes(mux *http.ServeMux) {
	// pages
	mux.HandleFunc("GET /admin", h.basicAuth(h.PageAdmin))
	mux.HandleFunc("GET /admin/waiters", h.basicAuth(h.PageAdminWaiters))
	mux.HandleFunc("GET /admin/categories", h.basicAuth(h.PageAdminCategories))
	mux.HandleFunc("GET /admin/items", h.basicAuth(h.PageAdminItems))
	mux.HandleFunc("GET /admin/variants", h.basicAuth(h.PageAdminVariants))
	mux.HandleFunc("GET /admin/addons", h.basicAuth(h.PageAdminAddons))
	mux.HandleFunc("GET /admin/csv", h.basicAuth(h.PageAdminCSV))
	mux.HandleFunc("GET /admin/printer", h.basicAuth(h.PageAdminPrinter))

	// fragments
	mux.HandleFunc("GET /fragments/admin/waiters", h.basicAuth(h.FragmentAdminWaiters))
	mux.HandleFunc("GET /fragments/admin/categories", h.basicAuth(h.FragmentAdminCategories))
	mux.HandleFunc("GET /fragments/admin/items", h.basicAuth(h.FragmentAdminItems))
	mux.HandleFunc("GET /fragments/admin/items/filter", h.basicAuth(h.FragmentAdminItemsFilter))
	mux.HandleFunc("GET /fragments/admin/variant-groups", h.basicAuth(h.FragmentAdminVariantGroups))
	mux.HandleFunc("GET /fragments/admin/addon-groups", h.basicAuth(h.FragmentAdminAddonGroups))
	mux.HandleFunc("GET /fragments/admin/csv", h.basicAuth(h.FragmentAdminCSV))
	mux.HandleFunc("GET /fragments/admin/printer", h.basicAuth(h.FragmentAdminPrinter))

	// waiters
	mux.HandleFunc("POST /api/admin/waiters/{id}/toggle", h.basicAuth(h.ToggleWaiterAdmin))
	mux.HandleFunc("POST /api/admin/waiters/{id}/toggle-sort", h.basicAuth(h.ToggleWaiterSortAlpha))
	mux.HandleFunc("PATCH /api/admin/waiters/{id}", h.basicAuth(h.UpdateWaiter))
	mux.HandleFunc("DELETE /api/admin/waiters/{id}", h.basicAuth(h.DeleteWaiter))

	//tabs
	mux.HandleFunc("DELETE /api/admin/tabs/{id}", h.basicAuth(h.DeleteTab))

	// categories
	mux.HandleFunc("PATCH /api/admin/categories/{id}", h.basicAuth(h.UpdateCategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", h.basicAuth(h.DeleteCategory))
	mux.HandleFunc("PATCH /api/admin/subcategories/{id}", h.basicAuth(h.UpdateSubCategory))
	mux.HandleFunc("DELETE /api/admin/subcategories/{id}", h.basicAuth(h.DeleteSubCategory))

	// items
	mux.HandleFunc("POST /api/admin/items/{id}/toggle", h.basicAuth(h.ToggleItem))
	mux.HandleFunc("PATCH /api/admin/items/{id}", h.basicAuth(h.UpdateItem))
	mux.HandleFunc("DELETE /api/admin/items/{id}", h.basicAuth(h.DeleteItem))

	// csv
	mux.HandleFunc("GET /api/admin/csv/export", h.basicAuth(h.ExportCSV))
	mux.HandleFunc("POST /api/admin/csv/import", h.basicAuth(h.ImportCSV))

	// settings
	mux.HandleFunc("PATCH /api/admin/settings/printer", h.basicAuth(h.UpdatePrinterSettings))
}
