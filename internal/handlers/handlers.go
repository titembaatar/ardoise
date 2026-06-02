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
	mux.HandleFunc("GET /tabs/{id}", h.PageTab)
	mux.HandleFunc("GET /tabs/{id}/rounds/new", h.PageNewRound)
	mux.HandleFunc("GET /fragments/items", h.FragmentItems)

	mux.HandleFunc("POST /setup", h.PostSetup)

	mux.HandleFunc("GET /api/tabs", h.ListTabs)
	mux.HandleFunc("GET /api/tabs/{id}", h.GetTab)
	mux.HandleFunc("GET /api/waiters", h.ListWaiters)
	mux.HandleFunc("GET /api/categories", h.ListCategories)
	mux.HandleFunc("GET /api/categories/{id}/subcategories", h.ListSubCategories)
	mux.HandleFunc("GET /api/items", h.ListItems)

	mux.HandleFunc("POST /api/tabs", h.CreateTab)
	mux.HandleFunc("POST /api/waiters", h.CreateWaiter)
	mux.HandleFunc("POST /api/tabs/{id}/rounds", h.CreateRound)
	mux.HandleFunc("POST /api/categories", h.CreateCategory)
	mux.HandleFunc("POST /api/categories/{id}/subcategories", h.CreateSubCategory)
	mux.HandleFunc("POST /api/items", h.CreateItem)

	mux.HandleFunc("PATCH /api/tabs/{id}/close", h.CloseTab)
	mux.HandleFunc("PATCH /api/tabs/{id}/rounds/{round_id}/close", h.CloseRound)
}
