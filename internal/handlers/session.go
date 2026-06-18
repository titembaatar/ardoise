package handlers

import (
	"net/http"
	"strings"
	"time"

	"ardoise/internal/db"
)

const sessionCookie = "session_token"
const sessionMaxAge = 30 * 24 * time.Hour

func (h *Handler) getIsAdmin(r *http.Request) bool {
	id, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		return false
	}
	waiter, err := db.GetWaiter(h.db, id)
	return err == nil && waiter.IsAdmin
}

func (h *Handler) getSessionToken(r *http.Request) string {
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	if c, err := r.Cookie(sessionCookie); err == nil {
		return c.Value
	}
	return ""
}

func (h *Handler) getWaiterIdFromCookie(r *http.Request) (int, bool) {
	token := h.getSessionToken(r)
	if token == "" {
		return 0, false
	}

	waiterId, ok, err := db.GetSessionWaiterId(h.db, token)
	if err != nil || !ok {
		return 0, false
	}

	return waiterId, true
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionMaxAge.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) PostLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = db.DeleteSession(h.db, c.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/setup", http.StatusSeeOther)
}
