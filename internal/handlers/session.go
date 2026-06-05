package handlers

import (
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

const waiterCookie = "waiter_id"

func (h *Handler) getIsAdmin(r *http.Request) bool {
	id, ok := getWaiterIdFromCookie(r)
	if !ok {
		return false
	}
	waiter, err := db.GetWaiter(h.db, id)
	return err == nil && waiter.IsAdmin
}

func getWaiterIdFromCookie(r *http.Request) (int, bool) {
	c, err := r.Cookie(waiterCookie)
	if err != nil {
		return 0, false
	}
	id, err := strconv.Atoi(c.Value)
	if err != nil {
		return 0, false
	}
	return id, true
}

func (h *Handler) PostLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     waiterCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/setup", http.StatusSeeOther)
}
