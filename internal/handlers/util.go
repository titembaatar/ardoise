package handlers

import (
	"net/http"
	"time"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) getSortAlpha(r *http.Request) bool {
	id, ok := getWaiterIdFromCookie(r)
	if !ok {
		return true
	}

	waiter, err := db.GetWaiter(h.db, id)
	if err != nil {
		return true
	}

	return waiter.SortAlpha
}

func getPeriod(key string) statsPeriod {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	switch key {
	case "week":
		weekday := int(today.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		from := today.AddDate(0, 0, -(weekday - 1))
		return statsPeriod{"Cette semaine", from, today}
	case "month":
		from := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		return statsPeriod{"Ce mois", from, today}
	default:
		return statsPeriod{"Aujourd'hui", today, today}
	}
}
