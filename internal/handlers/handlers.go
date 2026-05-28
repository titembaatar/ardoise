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
	mux.HandleFunc("POST /tabs", h.CreateTab)
    mux.HandleFunc("GET /waiters", h.ListWaiters)
	mux.HandleFunc("POST /waiters", h.CreateWaiter)
}

func (h *Handler) Hello(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("ardoise running"))
}

