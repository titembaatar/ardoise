package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ardoise/internal/components"
	"ardoise/internal/db"
	"ardoise/internal/models"
)

func (h *Handler) PageLogin(w http.ResponseWriter, r *http.Request) {
	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	components.LoginPage(components.LoginPageData{
		BarName: h.barName,
		Waiters: waiters,
	}).Render(r.Context(), w)
}

func (h *Handler) PostLogin(w http.ResponseWriter, r *http.Request) {
	waiterIdStr := r.FormValue("waiter_id")
	if _, err := strconv.Atoi(waiterIdStr); err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/pin?waiter_id="+waiterIdStr, http.StatusSeeOther)
}

func (h *Handler) adminPage(w http.ResponseWriter, r *http.Request, title, fragmentURL string) {
	base := h.base(r, title)
	base.IsAdmin = true
	base.ShowNav = true
	base.ActiveNav = "admin"
	if fragmentURL != "" {
		base.BackURL = "/admin"
	}
	h.render(w, "pages/admin.html", AdminPageData{
		Base:        base,
		FragmentURL: fragmentURL,
	})
}

func (h *Handler) PageAdmin(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "Admin", "")
}

func (h *Handler) PageAdminWaiters(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "Serveurs", "/fragments/admin/waiters")
}

func (h *Handler) PageAdminCategories(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "Catégories", "/fragments/admin/categories")
}

func (h *Handler) PageAdminItems(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "Articles", "/fragments/admin/items")
}

func (h *Handler) PageAdminVariants(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "Variants", "/fragments/admin/variant-groups")
}

func (h *Handler) PageAdminAddons(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "Extras", "/fragments/admin/addon-groups")
}

func (h *Handler) PageAdminCSV(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "CSV", "/fragments/admin/csv")
}

func (h *Handler) PageAdminPrinter(w http.ResponseWriter, r *http.Request) {
	h.adminPage(w, r, "Imprimantes", "/fragments/admin/printer")
}

func (h *Handler) PageTabs(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.getWaiterIdFromCookie(r); !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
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

	base := h.base(r, "Ardoises")
	base.ShowNav = true
	base.ActiveNav = "tabs"
	base.IsAdmin = h.getIsAdmin(r)

	h.render(w, "pages/tabs.html", TabsData{
		Base:           base,
		Tabs:           tabs,
		Waiters:        waiters,
		ActiveWaiterId: activeWaiterId,
	})
}

func (h *Handler) PageTab(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if strings.HasPrefix(idStr, "temp-") {
		base := h.base(r, "Ardoise en attente")
		base.BackURL = "/"
		base.ShowNav = true
		h.render(w, "pages/tab.html", TabData{Base: base})
		return
	}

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

	base := h.base(r, tab.Name)
	base.BackURL = "/"
	base.IsAdmin = h.getIsAdmin(r)

	h.render(w, "pages/tab.html", TabData{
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

	base := h.base(r, "Nouvelle tournée")
	base.BackURL = backURL
	base.IsAdmin = h.getIsAdmin(r)
	base.WithBasket = true

	h.render(w, "pages/round.html", NewRoundData{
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
		http.Redirect(w, r, "/login", http.StatusSeeOther)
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

	base := h.base(r, "Historique")
	base.ShowNav = true
	base.ActiveNav = "history"
	base.IsAdmin = isAdmin

	h.render(w, "pages/history.html", HistoryData{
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

	base := h.base(r, "Stats")
	base.ShowNav = true
	base.ActiveNav = "stats"
	base.IsAdmin = true

	h.render(w, "pages/stats.html", StatsData{
		Base:         base,
		Stats:        &stats,
		ActivePeriod: periodKey,
		ActiveFrom:   activeFrom,
		ActiveTo:     activeTo,
		StatsQuery:   statsQuery,
		HasPrinter:   h.printer != nil,
	})
}
