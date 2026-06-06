package handlers

import (
	"net/http"
)

func (h *Handler) basicAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.getIsAdmin(r) {
			next(w, r)
			return
		}

		if h.adminPassword == "" {
			next(w, r)
			return
		}

		_, pass, ok := r.BasicAuth()
		if !ok || pass != h.adminPassword {
			w.Header().Set("WWW-Authenticate", `Basic realm="Ardoise Admin"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
