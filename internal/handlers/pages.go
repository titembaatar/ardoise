package handlers

import (
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ardoise/internal/db"
	"ardoise/internal/models"
)

func (h *Handler) PageSetup(w http.ResponseWriter, r *http.Request) {
	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	t, err := template.ParseFiles("web/templates/setup.html")
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.ExecuteTemplate(w, "setup.html", templateData{
		BarName: h.barName,
		Waiters: waiters,
	})
}

func (h *Handler) PostSetup(w http.ResponseWriter, r *http.Request) {
	waiterIdStr := r.FormValue("waiter_id")
	if _, err := strconv.Atoi(waiterIdStr); err != nil {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     waiterCookie,
		Value:    waiterIdStr,
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) PageAdmin(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin.html", templateData{
		Title:     "Admin",
		ShowNav:   true,
		ActiveNav: "admin",
		IsAdmin:   true,
	})
}

func (h *Handler) PageAdminWaiters(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_section.html", templateData{
		Title:       "Serveurs",
		BackURL:     "/admin",
		IsAdmin:     true,
		FragmentURL: "/fragments/admin/waiters",
		ShowNav:     true,
		ActiveNav:   "admin",
	})
}

func (h *Handler) PageAdminCategories(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_section.html", templateData{
		Title:       "Catégories",
		BackURL:     "/admin",
		IsAdmin:     true,
		FragmentURL: "/fragments/admin/categories",
		ShowNav:     true,
		ActiveNav:   "admin",
	})
}

func (h *Handler) PageAdminItems(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_section.html", templateData{
		Title:       "Articles",
		BackURL:     "/admin",
		IsAdmin:     true,
		FragmentURL: "/fragments/admin/items",
		ShowNav:     true,
		ActiveNav:   "admin",
	})
}

func (h *Handler) PageAdminVariants(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_section.html", templateData{
		Title:       "Variants",
		BackURL:     "/admin",
		IsAdmin:     true,
		FragmentURL: "/fragments/admin/variant-groups",
		ShowNav:     true,
		ActiveNav:   "admin",
	})
}

func (h *Handler) PageAdminAddons(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_section.html", templateData{
		Title:       "Extras",
		BackURL:     "/admin",
		IsAdmin:     true,
		FragmentURL: "/fragments/admin/addon-groups",
		ShowNav:     true,
		ActiveNav:   "admin",
	})
}

func (h *Handler) PageAdminCSV(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_section.html", templateData{
		Title:       "CSV",
		BackURL:     "/admin",
		IsAdmin:     true,
		FragmentURL: "/fragments/admin/csv",
		ShowNav:     true,
		ActiveNav:   "admin",
	})
}

func (h *Handler) PageAdminPrinter(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_section.html", templateData{
		Title:       "Imprimantes",
		BackURL:     "/admin",
		IsAdmin:     true,
		FragmentURL: "/fragments/admin/printer",
		ShowNav:     true,
		ActiveNav:   "admin",
	})
}

func (h *Handler) PageTabs(w http.ResponseWriter, r *http.Request) {
	if _, ok := getWaiterIdFromCookie(r); !ok {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	tabs, err := db.GetActiveTabs(h.db)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	activeWaiterId, _ := getWaiterIdFromCookie(r)
	h.render(w, "tabs.html", templateData{
		Title:          "Ardoises",
		Tabs:           tabs,
		Waiters:        waiters,
		ActiveWaiterId: activeWaiterId,
		IsAdmin:        h.getIsAdmin(r),
		ShowNav:        true,
		ActiveNav:      "tabs",
	})
}

func (h *Handler) PageTab(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tabId, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	tab, err := db.GetTab(h.db, tabId)
	if err != nil {
		http.Error(w, "ardoise introuvable", http.StatusNotFound)
		return
	}

	h.render(w, "tab.html", templateData{
		Title:      tab.Name,
		BackURL:    "/",
		Tab:        tab,
		IsAdmin:    h.getIsAdmin(r),
		HasPrinter: h.printer != nil,
	})
}

func (h *Handler) PageNewRound(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tabName := r.URL.Query().Get("name")
	var tab *models.Tab
	var backURL string
	if idStr != "" {
		tabId, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "identifiant invalide", http.StatusBadRequest)
			return
		}

		t, err := db.GetTab(h.db, tabId)
		if err != nil {
			http.Error(w, "ardoise introuvable", http.StatusNotFound)
			return
		}

		tab = &t
		backURL = "/tabs/" + idStr
	} else {
		backURL = "/"
	}

	categories, err := db.GetCategories(h.db)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	var activeCatId int
	var subCategories any
	var items any
	if len(categories) > 0 {
		activeCatId = categories[0].Id
		items, err = db.GetItems(h.db, &activeCatId, nil, false, h.getSortAlpha(r))
		if err != nil {
			http.Error(w, "erreur serveur", http.StatusInternalServerError)
			return
		}

		subCategories, err = db.GetSubCategories(h.db, activeCatId)
		if err != nil {
			http.Error(w, "erreur serveur", http.StatusInternalServerError)
			return
		}
	}

	activeWaiterId, _ := getWaiterIdFromCookie(r)
	if activeWaiterId == 0 {
		activeWaiterId, _ = strconv.Atoi(r.URL.Query().Get("waiter_id"))
	}

	h.render(w, "round.html", templateData{
		Title:          "Nouvelle tournée",
		BackURL:        backURL,
		WithBasket:     true,
		Tab:            tab,
		TabName:        tabName,
		Categories:     categories,
		SubCategories:  subCategories,
		Waiters:        waiters,
		Items:          items,
		ActiveCatId:    activeCatId,
		ActiveWaiterId: activeWaiterId,
		IsAdmin:        h.getIsAdmin(r),
	})
}

func (h *Handler) PageHistory(w http.ResponseWriter, r *http.Request) {
	if _, ok := getWaiterIdFromCookie(r); !ok {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}

	isAdmin := h.getIsAdmin(r)
	date := time.Now()
	if isAdmin {
		if d := r.URL.Query().Get("date"); d != "" {
			parsed, err := time.Parse("2006-01-02", d)
			if err == nil {
				date = parsed
			}
		}
	}

	tabs, err := db.GetClosedTabs(h.db, date)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	h.render(w, "history.html", templateData{
		Title:     "Historique",
		ShowNav:   true,
		ActiveNav: "history",
		IsAdmin:   isAdmin,
		Tabs:      tabs,
		Date:      date,
	})
}

func (h *Handler) PageStats(w http.ResponseWriter, r *http.Request) {
	periodKey := r.URL.Query().Get("period")
	if periodKey == "" {
		periodKey = "day"
	}

	period := getPeriod(r)
	stats, err := db.GetStats(h.db, period.from, period.to)
	if err != nil {
		slog.Error("failed to get stats", "error", err)
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	activeFrom := r.URL.Query().Get("from")
	activeTo := r.URL.Query().Get("to")
	if activeFrom == "" {
		activeFrom = period.from.Format("2006-01-02")
	}
	if activeTo == "" {
		activeTo = period.to.Format("2006-01-02")
	}

	statsQuery := "period=" + periodKey
	if periodKey == "custom" && activeFrom != "" && activeTo != "" {
		statsQuery += "&from=" + activeFrom + "&to=" + activeTo
	}

	h.render(w, "stats.html", templateData{
		Title:        "Stats",
		ShowNav:      true,
		ActiveNav:    "stats",
		IsAdmin:      true,
		Stats:        &stats,
		ActivePeriod: periodKey,
		ActiveFrom:   activeFrom,
		ActiveTo:     activeTo,
		StatsQuery:   statsQuery,
		HasPrinter:   h.printer != nil,
	})
}
