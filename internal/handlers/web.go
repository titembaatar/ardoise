package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"ardoise/internal/db"
)

type templateData struct {
	Title       string
	BarName     string
	BackURL     string
	WithBasket  bool
	Tabs        any
	Tab         any
	Waiters     any
	Categories  any
	Items       any
	ActiveCatId int
}

var tmpl *template.Template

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
	tmpl, err = template.New("").Funcs(funcMap).ParseGlob("web/templates/*.html")
	if err != nil {
		return fmt.Errorf("failed to parse templates: %w", err)
	}

	_, err = tmpl.ParseGlob("web/templates/fragments/*.html")
	if err != nil {
		return fmt.Errorf("failed to parse fragment templates: %w", err)
	}

	return nil
}

func (h *Handler) render(w http.ResponseWriter, name string, data templateData) {
	data.BarName = h.barName
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) PageTabs(w http.ResponseWriter, r *http.Request) {
	tabs, err := db.GetActiveTabs(h.db)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	waiters, err := db.GetWaiters(h.db)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	h.render(w, "tabs.html", templateData{
		Title:   "Ardoises",
		Tabs:    tabs,
		Waiters: waiters,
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
		Title:   tab.Name,
		BackURL: "/",
		Tab:     tab,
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
	var items any
	if len(categories) > 0 {
		activeCatId = categories[0].Id
		items, err = db.GetItems(h.db, &activeCatId, nil)
		if err != nil {
			http.Error(w, "erreur serveur", http.StatusInternalServerError)
			return
		}
	}

	h.render(w, "round.html", templateData{
		Title:       "Nouvelle tournée",
		BackURL:     "/tabs/" + idStr,
		WithBasket:  true,
		Tab:         tab,
		Categories:  categories,
		Waiters:     waiters,
		Items:       items,
		ActiveCatId: activeCatId,
	})
}

func (h *Handler) FragmentItems(w http.ResponseWriter, r *http.Request) {
	catIdStr := r.URL.Query().Get("category_id")
	catId, err := strconv.Atoi(catIdStr)
	if err != nil {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	items, err := db.GetItems(h.db, &catId, nil)
	if err != nil {
		http.Error(w, "erreur serveur", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "items-fragment", templateData{Items: items}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
