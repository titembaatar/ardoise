package handlers

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"ardoise/internal/db"
	"ardoise/internal/printer"
)

type Handler struct {
	db              *sql.DB
	printer         *printer.Printer
	barName         string
	printerDefaults db.PrinterSettings
	hub             *sseHub
	themes          []string
}

func New(database *sql.DB, p *printer.Printer, barName string, printerDefaults db.PrinterSettings) *Handler {
	themes := loadThemes("web/static/css/themes")
	return &Handler{
		db:              database,
		printer:         p,
		barName:         barName,
		printerDefaults: printerDefaults,
		hub:             newSSEHub(),
		themes:          themes,
	}
}

func loadThemes(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		slog.Warn("failed to read themes directory", "dir", dir, "error", err)
		return []string{"ardoise"}
	}

	var themes []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".css") {
			themes = append(themes, strings.TrimSuffix(e.Name(), ".css"))
		}
	}

	return themes
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	h.registerPageRoutes(mux)
	h.registerAdminPageRoutes(mux)
	h.registerTabRoutes(mux)
	h.registerWaiterRoutes(mux)
	h.registerCategoryRoutes(mux)
	h.registerItemRoutes(mux)
	h.registerVariantRoutes(mux)
	h.registerAddonRoutes(mux)
	h.registerStatsRoutes(mux)
	h.registerCSVRoutes(mux)
	h.registerSettingsRoutes(mux)
	h.registerEventRoutes(mux)
}

func (h *Handler) registerPageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /setup", h.PageSetup)
	mux.HandleFunc("POST /setup", h.PostSetup)
	mux.HandleFunc("GET /login", h.PageLogin)
	mux.HandleFunc("POST /login", h.PostLogin)
	mux.HandleFunc("POST /logout", h.PostLogout)

	mux.HandleFunc("GET /", h.PageTabs)
	mux.HandleFunc("GET /service_worker.js", h.ServiceWorker)

	mux.HandleFunc("GET /account", h.requireLogin(h.PageAccount))
	mux.HandleFunc("POST /account/pin", h.requireLogin(h.PostAccountPin))
	mux.HandleFunc("POST /account/sort-alpha", h.requireLogin(h.PostAccountSortAlpha))
	mux.HandleFunc("POST /account/theme", h.requireLogin(h.PostWaiterTheme))
	mux.HandleFunc("POST /account/accent", h.requireLogin(h.PostWaiterAccent))
	mux.HandleFunc("POST /account/light-mode", h.requireLogin(h.PostWaiterLightMode))

	mux.HandleFunc("GET /tabs/{id}", h.PageTab)
	mux.HandleFunc("GET /tabs/{id}/rounds/new", h.PageNewRound)
	mux.HandleFunc("GET /rounds/new", h.PageNewRound)
	mux.HandleFunc("GET /history", h.PageHistory)

	mux.HandleFunc("GET /fragments/picker", h.FragmentPicker)
	mux.HandleFunc("GET /fragments/tabs", h.FragmentTabsList)
	mux.HandleFunc("GET /fragments/tabs/{id}", h.FragmentTabContent)
	mux.HandleFunc("GET /fragments/history/tabs/{id}/rounds", h.FragmentHistoryTabRounds)
}

func (h *Handler) registerAdminPageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin", h.requireAdmin(h.PageAdmin))
	mux.HandleFunc("GET /admin/waiters", h.requireAdmin(h.PageAdminWaiters))
	mux.HandleFunc("GET /admin/categories", h.requireAdmin(h.PageAdminCategories))
	mux.HandleFunc("GET /admin/items", h.requireAdmin(h.PageAdminItems))
	mux.HandleFunc("GET /admin/variants", h.requireAdmin(h.PageAdminVariants))
	mux.HandleFunc("GET /admin/addons", h.requireAdmin(h.PageAdminAddons))
	mux.HandleFunc("GET /admin/csv", h.requireAdmin(h.PageAdminCSV))
	mux.HandleFunc("GET /admin/printer", h.requireAdmin(h.PageAdminPrinter))

	mux.HandleFunc("GET /stats", h.requireAdmin(h.PageStats))

	mux.HandleFunc("GET /fragments/admin/waiters", h.requireAdmin(h.FragmentAdminWaiters))
	mux.HandleFunc("GET /fragments/admin/categories", h.requireAdmin(h.FragmentAdminCategories))
	mux.HandleFunc("GET /fragments/admin/items", h.requireAdmin(h.FragmentAdminItems))
	mux.HandleFunc("GET /fragments/admin/items/filter", h.requireAdmin(h.FragmentAdminItemsFilter))
	mux.HandleFunc("GET /fragments/admin/variant-groups", h.requireAdmin(h.FragmentAdminVariantGroups))
	mux.HandleFunc("GET /fragments/admin/addon-groups", h.requireAdmin(h.FragmentAdminAddonGroups))
	mux.HandleFunc("GET /fragments/admin/csv", h.requireAdmin(h.FragmentAdminCSV))
	mux.HandleFunc("GET /fragments/admin/printer", h.requireAdmin(h.FragmentAdminPrinter))
}

func (h *Handler) registerTabRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tabs", h.ListTabs)
	mux.HandleFunc("GET /api/tabs/{id}", h.GetTab)
	mux.HandleFunc("POST /api/tabs", h.CreateTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/update", h.UpdateTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/close", h.CloseTab)
	mux.HandleFunc("DELETE /api/tabs/{id}", h.requireAdmin(h.DeleteTab))

	mux.HandleFunc("POST /api/tabs/{id}/rounds", h.CreateRound)
	mux.HandleFunc("POST /api/rounds", h.CreateRoundWithTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/close", h.CloseRound)
	mux.HandleFunc("DELETE /api/tabs/{id}/rounds/{round_id}", h.CancelRound)

	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/items/{item_id}", h.requireAdmin(h.UpdateRoundItem))
	mux.HandleFunc("DELETE /api/tabs/{id}/rounds/{round_id}/items/{item_id}", h.requireAdmin(h.DeleteRoundItem))

	mux.HandleFunc("POST /api/tabs/{id}/print", h.PrintTabPaid)
	mux.HandleFunc("POST /api/tabs/{id}/print/detail", h.PrintTabDetails)
	mux.HandleFunc("POST /api/tabs/{id}/print/customer", h.PrintTabCustomer)
}

func (h *Handler) registerWaiterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/waiters", h.ListWaiters)
	mux.HandleFunc("POST /api/waiters", h.requireAdmin(h.CreateWaiter))
	mux.HandleFunc("PATCH /api/waiters/{id}", h.requireAdmin(h.UpdateWaiter))
	mux.HandleFunc("DELETE /api/waiters/{id}", h.requireAdmin(h.DeleteWaiter))

	mux.HandleFunc("POST /api/waiters/{id}/toggle", h.requireAdmin(h.ToggleWaiterAdmin))
	mux.HandleFunc("POST /api/waiters/{id}/toggle-sort", h.requireAdmin(h.ToggleWaiterSortAlpha))
	mux.HandleFunc("POST /api/waiters/{id}/reset-pin", h.requireAdmin(h.ResetWaiterPin))
}

func (h *Handler) registerCategoryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/categories", h.ListCategories)
	mux.HandleFunc("POST /api/categories", h.requireAdmin(h.CreateCategory))
	mux.HandleFunc("PATCH /api/categories/{id}", h.requireAdmin(h.UpdateCategory))
	mux.HandleFunc("DELETE /api/categories/{id}", h.requireAdmin(h.DeleteCategory))

	mux.HandleFunc("GET /api/categories/{id}/subcategories", h.ListSubCategories)
	mux.HandleFunc("POST /api/categories/{id}/subcategories", h.requireAdmin(h.CreateSubCategory))
	mux.HandleFunc("PATCH /api/categories/{id}/subcategories/{sub_cat_id}", h.requireAdmin(h.UpdateSubCategory))
	mux.HandleFunc("DELETE /api/categories/{id}/subcategories/{sub_cat_id}", h.requireAdmin(h.DeleteSubCategory))
}

func (h *Handler) registerItemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/items", h.ListItems)
	mux.HandleFunc("POST /api/items", h.requireAdmin(h.CreateItem))
	mux.HandleFunc("PATCH /api/items/{id}", h.requireAdmin(h.UpdateItem))
	mux.HandleFunc("DELETE /api/items/{id}", h.requireAdmin(h.DeleteItem))

	mux.HandleFunc("POST /api/items/{id}/toggle", h.requireAdmin(h.ToggleItem))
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
	mux.HandleFunc("POST /api/stats/print", h.requireAdmin(h.PrintStats))
	mux.HandleFunc("POST /api/stats/print/detail", h.requireAdmin(h.PrintDetailStats))
}

func (h *Handler) registerCSVRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/csv/export", h.requireAdmin(h.ExportCSV))
	mux.HandleFunc("POST /api/csv/import", h.requireAdmin(h.ImportCSV))
}

func (h *Handler) registerSettingsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("PATCH /api/settings/printer", h.requireAdmin(h.UpdatePrinterSettings))
}

func (h *Handler) registerEventRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /events/tabs", h.requireLogin(h.EventsTabsStream))
}
