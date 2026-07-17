package handlers

import (
	"net/http"
	"strconv"
	"time"

	"ardoise/internal/components"
	"ardoise/internal/db"
)

func (h *Handler) PagePin(w http.ResponseWriter, r *http.Request) {
	waiterId, err := strconv.Atoi(r.URL.Query().Get("waiter_id"))
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	components.PinPage(components.PinPageData{
		PinWaiterId:   waiterId,
		PinWaiterName: waiter.Name,
	}).Render(r.Context(), w)
}

func (h *Handler) PostPin(w http.ResponseWriter, r *http.Request) {
	waiterId, err := strconv.Atoi(r.FormValue("waiter_id"))
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	waiter, err := db.GetWaiter(h.db, waiterId)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	outcome, err := db.AttemptLogin(h.db, waiterId, r.FormValue("pin"))
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	switch outcome.Result {
	case db.LoginLocked:
		components.PinPage(components.PinPageData{
			PinWaiterId:   waiterId,
			PinWaiterName: waiter.Name,
			PinError:      "Trop de tentatives. Réessayez dans " + formatLockRemaining(outcome.LockedUntil) + ".",
		}).Render(r.Context(), w)
		return
	case db.LoginWrongPin:
		components.PinPage(components.PinPageData{
			PinWaiterId:   waiterId,
			PinWaiterName: waiter.Name,
			PinError:      "Code incorrect.",
		}).Render(r.Context(), w)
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
