package handlers

import (
	"database/sql"
	"net/http"
)

type Handler struct {
	db *sql.DB
}

func New(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.Hello)
	mux.HandleFunc("GET /tabs", h.ListTabs)
	mux.HandleFunc("GET /tabs/{id}", h.GetTab)
	mux.HandleFunc("POST /tabs", h.CreateTab)
	mux.HandleFunc("PATCH /tabs/{id}/close", h.CloseTab)
	mux.HandleFunc("GET /waiters", h.ListWaiters)
	mux.HandleFunc("POST /waiters", h.CreateWaiter)
	mux.HandleFunc("GET /categories", h.ListCategories)
	mux.HandleFunc("POST /categories", h.CreateCategory)
	mux.HandleFunc("GET /categories/{id}/subcategories", h.ListSubCategories)
	mux.HandleFunc("POST /categories/{id}/subcategories", h.CreateSubCategory)
	mux.HandleFunc("GET /items", h.ListItems)
	mux.HandleFunc("POST /items", h.CreateItem)
	mux.HandleFunc("POST /tabs/{id}/rounds", h.CreateRound)
}

func (h *Handler) Hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ardoise running"))
}
