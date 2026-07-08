package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"ardoise/internal/db"
	"ardoise/internal/models"
)

type Base struct {
	Title      string
	BarName    string
	BackURL    string
	ShowNav    bool
	ActiveNav  string
	IsAdmin    bool
	WithBasket bool
	Theme      string
	Accent     string
	LightMode  bool
}

func (h *Handler) base(r *http.Request, title string) Base {
	b := Base{
		Title:   title,
		BarName: h.barName,
		Theme:   "ardoise",
		Accent:  "yellow",
	}

	id, ok := h.getWaiterIdFromCookie(r)
	if !ok {
		return b
	}

	waiter, err := db.GetWaiter(h.db, id)
	if err != nil {
		return b
	}

	b.Theme = waiter.Theme
	b.Accent = waiter.Accent
	b.LightMode = waiter.LightMode
	return b
}

type TabsData struct {
	Base
	Tabs           []models.Tab
	Waiters        []models.Waiter
	ActiveWaiterId int
}

type TabData struct {
	Base
	Tab        models.Tab
	HasPrinter bool
}

type NewRoundData struct {
	Base
	Tab            *models.Tab // nil when creating a brand-new tab, not yet persisted
	TabName        string
	Categories     []models.Category
	SubCategories  []models.SubCategory
	Waiters        []models.Waiter
	Items          []models.Item
	ActiveCatId    int
	ActiveSubCatId int
	ActiveWaiterId int
}

type HistoryData struct {
	Base
	Tabs []models.Tab
	Date time.Time
}

type StatsData struct {
	Base
	Stats        *models.PeriodStats
	ActivePeriod string
	ActiveFrom   string
	ActiveTo     string
	StatsQuery   string
	HasPrinter   bool
}

type AdminPageData struct {
	Base
	FragmentURL string
}

type AccountData struct {
	Base
	CurrentWaiter *models.Waiter
	FirstPin      bool
	Themes        []string
	Accents       []string
}

type SetupData struct {
	BarName string
	Waiters []models.Waiter
}

type LoginData struct {
	LoginWaiterId   int
	LoginWaiterName string
	LoginError      string
}

var baseTmpl *template.Template

func InitTemplates() error {
	funcMap := template.FuncMap{
		"formatPrice": func(cents int) string {
			return fmt.Sprintf("%d.%02d €", cents/100, cents%100)
		},
		"formatTime": func(t time.Time) string {
			return t.Format("15:04")
		},
		"formatTimePtr": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Format("15:04")
		},
		"inc": func(i int) int {
			return i + 1
		},
		"dec": func(i int) int {
			return i - 1
		},
		"dict": func(pairs ...any) (map[string]any, error) {
			if len(pairs)%2 != 0 {
				return nil, fmt.Errorf("dict: requires pairs of key/value")
			}
			d := make(map[string]any, len(pairs)/2)
			for i := 0; i < len(pairs); i += 2 {
				k, ok := pairs[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict: keys must be strings")
				}
				d[k] = pairs[i+1]
			}
			return d, nil
		},
		"defaultVariant": func(variants []models.ItemVariant) *models.ItemVariant {
			for i := range variants {
				if variants[i].IsDefault {
					return &variants[i]
				}
			}
			return nil
		},
		"variantPrice": func(v *models.ItemVariant, itemPrice int) int {
			if v.Price != nil {
				return *v.Price
			}
			if v.PriceMod != nil && len(*v.PriceMod) > 1 {
				mod := *v.PriceMod
				val, err := strconv.Atoi(mod[1:])
				if err == nil {
					switch mod[0] {
					case '+':
						return itemPrice + val
					case '-':
						return itemPrice - val
					case '*':
						return itemPrice * val
					}
				}
			}
			return itemPrice
		},
		"variantLabel": func(itemName, variantName string) string {
			return itemName + " " + variantName
		},
		"hasNonDefaultVariants": func(variants []models.ItemVariant) bool {
			for _, v := range variants {
				if !v.IsDefault {
					return true
				}
			}
			return false
		},
	}

	var err error
	baseTmpl, err = template.New("").Funcs(funcMap).ParseGlob("web/templates/layouts/*.html")
	if err != nil {
		return fmt.Errorf("failed to parse layout templates: %w", err)
	}

	_, err = baseTmpl.ParseGlob("web/templates/fragments/*.html")
	if err != nil {
		return fmt.Errorf("failed to parse fragment templates: %w", err)
	}

	return nil
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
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

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, filepath.Base(name), data); err != nil {
		slog.Error("template execution failed", "template", name, "error", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

func (h *Handler) renderFragment(w http.ResponseWriter, name string, data any) {
	t, err := baseTmpl.Clone()
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		slog.Error("template execution failed", "template", name, "error", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

func (h *Handler) renderStandalone(w http.ResponseWriter, name string, data any) {
	t, err := template.ParseFiles("web/templates/" + name)
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, filepath.Base(name), data); err != nil {
		slog.Error("template execution failed", "template", name, "error", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}
