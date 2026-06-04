package handlers

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ardoise/internal/db"
)

type templateData struct {
	Title          string
	BarName        string
	BackURL        string
	Tabs           any
	Tab            any
	Waiters        any
	Categories     any
	SubCategories  any
	SubCatBar      any
	Items          any
	ActiveCatId    int
	ActiveSubCatId int
	ActiveWaiterId int
	WithBasket     bool
	IsAdmin        bool
	HasPrinter     bool
}

var baseTmpl *template.Template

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

func InitTemplates() error {
	funcMap := template.FuncMap{
		"formatPrice": func(cents int) string {
			return fmt.Sprintf("%d.%02d €", cents/100, cents%100)
		},
		"formatTime": func(t time.Time) string {
			return t.Format("15:04")
		},
	}

	var err error
	baseTmpl, err = template.New("").Funcs(funcMap).ParseFiles("web/templates/base.html")
	if err != nil {
		return fmt.Errorf("failed to parse base template: %w", err)
	}

	_, err = baseTmpl.ParseGlob("web/templates/fragments/*.html")
	if err != nil {
		return fmt.Errorf("failed to parse fragment templates: %w", err)
	}

	return nil
}

func (h *Handler) render(w http.ResponseWriter, name string, data templateData) {
	data.BarName = h.barName
	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	t, err = t.ParseFiles("web/templates/" + name)
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, name, data); err != nil {
		slog.Error("template error rendering %s", name, err)
	}
}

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
		items, err = db.GetItems(h.db, &activeCatId, nil, false)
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

	h.render(w, "round.html", templateData{
		Title:          "Nouvelle tournée",
		BackURL:        "/tabs/" + idStr,
		WithBasket:     true,
		Tab:            tab,
		Categories:     categories,
		SubCategories:  subCategories,
		Waiters:        waiters,
		Items:          items,
		ActiveCatId:    activeCatId,
		ActiveWaiterId: activeWaiterId,
		IsAdmin:        h.getIsAdmin(r),
	})
}

func (h *Handler) PageAdminCSV(w http.ResponseWriter, r *http.Request) {
	h.render(w, "admin_csv.html", templateData{
		Title:   "Import / Export",
		BackURL: "/admin",
		IsAdmin: true,
	})
}

func (h *Handler) FragmentItems(w http.ResponseWriter, r *http.Request) {
	catIdStr := r.URL.Query().Get("category_id")
	catId, err := strconv.Atoi(catIdStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	items, err := db.GetItems(h.db, &catId, nil, false)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	subCategories, err := db.GetSubCategories(h.db, catId)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "items-fragment", templateData{
		Items:         items,
		SubCategories: subCategories,
		ActiveCatId:   catId,
	}); err != nil {
		slog.Error("template error: ", "error", err)
	}
}

func (h *Handler) FragmentItemsFiltered(w http.ResponseWriter, r *http.Request) {
	catIdStr := r.URL.Query().Get("category_id")
	subCatIdStr := r.URL.Query().Get("sub_cat_id")

	catId, err := strconv.Atoi(catIdStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}
	subCatId, err := strconv.Atoi(subCatIdStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	items, err := db.GetItems(h.db, &catId, &subCatId, false)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "items-only", templateData{
		Items: items,
	}); err != nil {
		slog.Error("template error", "error", err)
	}
}
