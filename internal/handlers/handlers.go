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
	mux.HandleFunc("GET /", h.PageTabs)
	mux.HandleFunc("GET /setup", h.PageSetup)
	mux.HandleFunc("GET /history", h.PageHistory)
	mux.HandleFunc("GET /history/tabs/{id}", h.PageHistoryTab)
	mux.HandleFunc("GET /stats", h.basicAuth(h.PageStats))
	mux.HandleFunc("GET /tabs/{id}", h.PageTab)
	mux.HandleFunc("GET /tabs/{id}/rounds/new", h.PageNewRound)
	mux.HandleFunc("GET /fragments/items", h.FragmentItems)
	mux.HandleFunc("GET /fragments/items/filter", h.FragmentItemsFiltered)

	mux.HandleFunc("POST /setup", h.PostSetup)
	mux.HandleFunc("POST /logout", h.PostLogout)

	mux.HandleFunc("GET /api/tabs", h.ListTabs)
	mux.HandleFunc("GET /api/tabs/{id}", h.GetTab)
	mux.HandleFunc("GET /api/waiters", h.ListWaiters)
	mux.HandleFunc("GET /api/categories", h.ListCategories)
	mux.HandleFunc("GET /api/categories/{id}/subcategories", h.ListSubCategories)
	mux.HandleFunc("GET /api/items", h.ListItems)

	mux.HandleFunc("POST /api/tabs", h.CreateTab)
	mux.HandleFunc("POST /api/waiters", h.CreateWaiter)
	mux.HandleFunc("POST /api/tabs/{id}/rounds", h.CreateRound)
	mux.HandleFunc("POST /api/tabs/{id}/print", h.PrintTab)
	mux.HandleFunc("POST /api/categories", h.CreateCategory)
	mux.HandleFunc("POST /api/categories/{id}/subcategories", h.CreateSubCategory)
	mux.HandleFunc("POST /api/items", h.CreateItem)
	mux.HandleFunc("POST /api/stats/print", h.basicAuth(h.PrintStats))

	mux.HandleFunc("PATCH /api/tabs/{id}/close", h.CloseTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/close", h.CloseRound)

	mux.HandleFunc("GET /admin", h.basicAuth(h.PageAdmin))
	mux.HandleFunc("GET /fragments/admin/waiters", h.basicAuth(h.FragmentAdminWaiters))
	mux.HandleFunc("GET /fragments/admin/categories", h.basicAuth(h.FragmentAdminCategories))
	mux.HandleFunc("GET /fragments/admin/items", h.basicAuth(h.FragmentAdminItems))
	mux.HandleFunc("GET /fragments/admin/items/filter", h.basicAuth(h.FragmentAdminItemsFilter))
	mux.HandleFunc("GET /fragments/admin/csv", h.basicAuth(h.FragmentAdminCSV))

	mux.HandleFunc("POST /api/admin/items/{id}/toggle", h.basicAuth(h.ToggleItem))
	mux.HandleFunc("POST /api/admin/waiters/{id}/toggle", h.basicAuth(h.ToggleWaiter))
	mux.HandleFunc("POST /api/admin/csv/import", h.basicAuth(h.ImportCSV))
	mux.HandleFunc("POST /api/admin/items/{id}/variants", h.basicAuth(h.CreateVariant))
	mux.HandleFunc("GET /api/admin/csv/export", h.basicAuth(h.ExportCSV))

	mux.HandleFunc("PATCH /api/admin/items/{id}", h.basicAuth(h.UpdateItem))
	mux.HandleFunc("PATCH /api/admin/items/{id}/variants/{vid}", h.basicAuth(h.UpdateVariant))
	mux.HandleFunc("PATCH /api/admin/items/{id}/variants/{vid}/default", h.basicAuth(h.SetVariantDefault))

	mux.HandleFunc("DELETE /api/admin/items/{id}", h.basicAuth(h.AdminDeleteItem))
	mux.HandleFunc("DELETE /api/admin/waiters/{id}", h.basicAuth(h.AdminDeleteWaiter))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", h.basicAuth(h.AdminDeleteCategory))
	mux.HandleFunc("DELETE /api/admin/subcategories/{id}", h.basicAuth(h.AdminDeleteSubCategory))
	mux.HandleFunc("DELETE /api/admin/items/{id}/variants/{vid}", h.basicAuth(h.DeleteVariant))
	mux.HandleFunc("DELETE /api/admin/items/{id}/variants/default", h.basicAuth(h.ClearVariantDefault))
}
