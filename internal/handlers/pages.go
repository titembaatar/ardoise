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

	http.Redirect(w, r, "/login?waiter_id="+waiterIdStr, http.StatusSeeOther)
}

func (h *Handler) PageAdmin(w http.ResponseWriter, r *http.Request) {
	base := h.base("Admin")
	base.ShowNav = true
	base.ActiveNav = "admin"
	base.IsAdmin = true

	h.render(w, "admin.html", base)
}

func (h *Handler) adminSectionPage(w http.ResponseWriter, title, fragmentURL string) {
	base := h.base(title)
	base.BackURL = "/admin"
	base.IsAdmin = true
	base.ShowNav = true
	base.ActiveNav = "admin"

	h.render(w, "admin_section.html", AdminSectionData{
		Base:        base,
		FragmentURL: fragmentURL,
	})
}

func (h *Handler) PageAdminWaiters(w http.ResponseWriter, r *http.Request) {
	h.adminSectionPage(w, "Serveurs", "/fragments/admin/waiters")
}

func (h *Handler) PageAdminCategories(w http.ResponseWriter, r *http.Request) {
	h.adminSectionPage(w, "Catégories", "/fragments/admin/categories")
}

func (h *Handler) PageAdminItems(w http.ResponseWriter, r *http.Request) {
	h.adminSectionPage(w, "Articles", "/fragments/admin/items")
}

func (h *Handler) PageAdminVariants(w http.ResponseWriter, r *http.Request) {
	h.adminSectionPage(w, "Variants", "/fragments/admin/variant-groups")
}

func (h *Handler) PageAdminAddons(w http.ResponseWriter, r *http.Request) {
	h.adminSectionPage(w, "Extras", "/fragments/admin/addon-groups")
}

func (h *Handler) PageAdminCSV(w http.ResponseWriter, r *http.Request) {
	h.adminSectionPage(w, "CSV", "/fragments/admin/csv")
}

func (h *Handler) PageAdminPrinter(w http.ResponseWriter, r *http.Request) {
	h.adminSectionPage(w, "Imprimantes", "/fragments/admin/printer")
}

func (h *Handler) PageTabs(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.getWaiterIdFromCookie(r); !ok {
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

	activeWaiterId, _ := h.getWaiterIdFromCookie(r)

	base := h.base("Ardoises")
	base.ShowNav = true
	base.ActiveNav = "tabs"
	base.IsAdmin = h.getIsAdmin(r)

	h.render(w, "tabs.html", TabsData{
		Base:           base,
		Tabs:           tabs,
		Waiters:        waiters,
		ActiveWaiterId: activeWaiterId,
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

	base := h.base(tab.Name)
	base.BackURL = "/"
	base.IsAdmin = h.getIsAdmin(r)

	h.render(w, "tab.html", TabData{
		Base:       base,
		Tab:        tab,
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
	var subCategories []models.SubCategory
	var items []models.Item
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

	activeWaiterId, _ := h.getWaiterIdFromCookie(r)
	if activeWaiterId == 0 {
		activeWaiterId, _ = strconv.Atoi(r.URL.Query().Get("waiter_id"))
	}

	base := h.base("Nouvelle tournée")
	base.BackURL = backURL
	base.IsAdmin = h.getIsAdmin(r)
	base.WithBasket = true

	h.render(w, "round.html", NewRoundData{
		Base:           base,
		Tab:            tab,
		TabName:        tabName,
		Categories:     categories,
		SubCategories:  subCategories,
		Waiters:        waiters,
		Items:          items,
		ActiveCatId:    activeCatId,
		ActiveWaiterId: activeWaiterId,
	})
}

func (h *Handler) PageHistory(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.getWaiterIdFromCookie(r); !ok {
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

	base := h.base("Historique")
	base.ShowNav = true
	base.ActiveNav = "history"
	base.IsAdmin = isAdmin

	h.render(w, "history.html", HistoryData{
		Base: base,
		Tabs: tabs,
		Date: date,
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

	base := h.base("Stats")
	base.ShowNav = true
	base.ActiveNav = "stats"
	base.IsAdmin = true

	h.render(w, "stats.html", StatsData{
		Base:         base,
		Stats:        &stats,
		ActivePeriod: periodKey,
		ActiveFrom:   activeFrom,
		ActiveTo:     activeTo,
		StatsQuery:   statsQuery,
		HasPrinter:   h.printer != nil,
	})
}
