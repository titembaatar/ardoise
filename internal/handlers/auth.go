package handlers

import (
	"net/http"
)

func (h *Handler) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !h.getIsAdmin(r) {
			http.Redirect(w, r, "/setup", http.StatusSeeOther)
			return
		}

		next(w, r)
	}
}

func (h *Handler) requireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := h.getWaiterIdFromCookie(r); !ok {
			http.Redirect(w, r, "/setup", http.StatusSeeOther)
			return
		}

		next(w, r)
	}
}
