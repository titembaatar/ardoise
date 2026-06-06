package handlers

import (
	"database/sql"
	"net/http"

	"ardoise/internal/printer"
)

type Handler struct {
	db            *sql.DB
	printer       *printer.Printer
	barName       string
	adminPassword string
}

func New(db *sql.DB, p *printer.Printer, barName string, adminPassword string) *Handler {
	return &Handler{
		db:            db,
		printer:       p,
		barName:       barName,
		adminPassword: adminPassword,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	h.registerPageRoutes(mux)
	h.registerTabRoutes(mux)
	h.registerWaiterRoutes(mux)
	h.registerCategoryRoutes(mux)
	h.registerItemRoutes(mux)
	h.registerAdminRoutes(mux)
	h.registerStatsRoutes(mux)
}

func (h *Handler) registerPageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.PageTabs)
	mux.HandleFunc("GET /setup", h.PageSetup)
	mux.HandleFunc("GET /history", h.PageHistory)
	mux.HandleFunc("GET /history/tabs/{id}", h.PageHistoryTab)
	mux.HandleFunc("GET /tabs/{id}", h.PageTab)
	mux.HandleFunc("GET /tabs/{id}/rounds/new", h.PageNewRound)
	mux.HandleFunc("GET /fragments/items", h.FragmentItems)
	mux.HandleFunc("GET /fragments/items/filter", h.FragmentItemsFiltered)
	mux.HandleFunc("POST /setup", h.PostSetup)
	mux.HandleFunc("POST /logout", h.PostLogout)
}

func (h *Handler) registerTabRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tabs", h.ListTabs)
	mux.HandleFunc("GET /api/tabs/{id}", h.GetTab)
	mux.HandleFunc("POST /api/tabs", h.CreateTab)
	mux.HandleFunc("POST /api/tabs/{id}/rounds", h.CreateRound)
	mux.HandleFunc("POST /api/tabs/{id}/print", h.PrintTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/close", h.CloseTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/close", h.CloseRound)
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

func (h *Handler) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /stats", h.basicAuth(h.PageStats))
	mux.HandleFunc("POST /api/stats/print", h.basicAuth(h.PrintStats))
}

func (h *Handler) registerAdminRoutes(mux *http.ServeMux) {
	// pages & fragments
	mux.HandleFunc("GET /admin", h.basicAuth(h.PageAdmin))
	mux.HandleFunc("GET /fragments/admin/waiters", h.basicAuth(h.FragmentAdminWaiters))
	mux.HandleFunc("GET /fragments/admin/categories", h.basicAuth(h.FragmentAdminCategories))
	mux.HandleFunc("GET /fragments/admin/items", h.basicAuth(h.FragmentAdminItems))
	mux.HandleFunc("GET /fragments/admin/items/filter", h.basicAuth(h.FragmentAdminItemsFilter))
	mux.HandleFunc("GET /fragments/admin/csv", h.basicAuth(h.FragmentAdminCSV))

	// waiters
	mux.HandleFunc("POST /api/admin/waiters/{id}/toggle", h.basicAuth(h.ToggleWaiter))
	mux.HandleFunc("POST /api/admin/waiters/{id}/toggle-sort", h.basicAuth(h.ToggleWaiterSortAlpha))
	mux.HandleFunc("PATCH /api/admin/waiters/{id}", h.basicAuth(h.UpdateWaiter))
	mux.HandleFunc("DELETE /api/admin/waiters/{id}", h.basicAuth(h.AdminDeleteWaiter))

	//tabs
	mux.HandleFunc("DELETE /api/admin/tabs/{id}", h.basicAuth(h.DeleteTab))

	// categories
	mux.HandleFunc("PATCH /api/admin/categories/{id}", h.basicAuth(h.UpdateCategory))
	mux.HandleFunc("PATCH /api/admin/subcategories/{id}", h.basicAuth(h.UpdateSubCategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", h.basicAuth(h.AdminDeleteCategory))
	mux.HandleFunc("DELETE /api/admin/subcategories/{id}", h.basicAuth(h.AdminDeleteSubCategory))

	// items
	mux.HandleFunc("POST /api/admin/items/{id}/toggle", h.basicAuth(h.ToggleItem))
	mux.HandleFunc("PATCH /api/admin/items/{id}", h.basicAuth(h.UpdateItem))
	mux.HandleFunc("DELETE /api/admin/items/{id}", h.basicAuth(h.AdminDeleteItem))

	// variants
	mux.HandleFunc("POST /api/admin/items/{id}/variants", h.basicAuth(h.CreateVariant))
	mux.HandleFunc("PATCH /api/admin/items/{id}/variants/{vid}", h.basicAuth(h.UpdateVariant))
	mux.HandleFunc("PATCH /api/admin/items/{id}/variants/{vid}/default", h.basicAuth(h.SetVariantDefault))
	mux.HandleFunc("DELETE /api/admin/items/{id}/variants/{vid}", h.basicAuth(h.DeleteVariant))
	mux.HandleFunc("DELETE /api/admin/items/{id}/variants/default", h.basicAuth(h.ClearVariantDefault))

	// csv
	mux.HandleFunc("GET /api/admin/csv/export", h.basicAuth(h.ExportCSV))
	mux.HandleFunc("POST /api/admin/csv/import", h.basicAuth(h.ImportCSV))
}
