package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"ardoise/internal/db"
)

func (h *Handler) PageLogin(w http.ResponseWriter, r *http.Request) {
	waiterId, err := strconv.Atoi(r.URL.Query().Get("waiter_id"))
	if err != nil {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	h.renderLogin(w, templateData{
		LoginWaiterId:   waiterId,
		LoginWaiterName: waiter.Name,
	})
}

func (h *Handler) PostLogin(w http.ResponseWriter, r *http.Request) {
	waiterId, err := strconv.Atoi(r.FormValue("waiter_id"))
	if err != nil {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	outcome, err := db.AttemptLogin(h.db, waiterId, r.FormValue("pin"))
	if err != nil {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	switch outcome.Result {
	case db.LoginLocked:
		h.renderLogin(w, templateData{
			LoginWaiterId:   waiterId,
			LoginWaiterName: waiter.Name,
			LoginError:      "Trop de tentatives. Réessayez dans " + formatLockRemaining(outcome.LockedUntil) + ".",
		})
		return
	case db.LoginWrongPin:
		h.renderLogin(w, templateData{
			LoginWaiterId:   waiterId,
			LoginWaiterName: waiter.Name,
			LoginError:      "Code incorrect.",
		})
		return
	}

	token, err := db.CreateSession(h.db, waiterId)
	if err != nil {
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}
	h.setSessionCookie(w, token)

	if outcome.MustChangePin {
		http.Redirect(w, r, "/account?first=1", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) renderLogin(w http.ResponseWriter, data templateData) {
	t, err := template.ParseFiles("web/templates/login.html")
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.ExecuteTemplate(w, "login.html", data)
}

func formatLockRemaining(until time.Time) string {
	d := time.Until(until)
	if d < time.Minute {
		return "moins d'une minute"
	}

	mins := int(d.Minutes()) + 1
	if mins <= 1 {
		return "1 minute"
	}

	return strconv.Itoa(mins) + " minutes"
}
