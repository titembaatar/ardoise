package handlers

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ardoise/internal/db"
	"ardoise/internal/models"
)

type templateData struct {
	Title                string
	BarName              string
	BackURL              string
	Tabs                 any
	Tab                  any
	TabName              string
	Waiters              any
	Categories           any
	SubCategories        any
	SubCatBar            any
	Items                any
	ActiveCatId          int
	ActiveSubCatId       int
	ActiveVariantGroupId int
	ActiveAddonGroupId   int
	ActiveWaiterId       int
	WithBasket           bool
	IsAdmin              bool
	HasPrinter           bool
	ActiveNav            string
	ShowNav              bool
	Date                 time.Time
	Stats                *models.PeriodStats
	ActivePeriod         string
	ActiveFrom           string
	ActiveTo             string
	StatsQuery           string
	VariantGroups        any
	AddonGroups          any
	SubCatAddonGroups    map[int][]models.AddonGroup
	FragmentURL          string
	PrinterSettings      *db.PrinterSettings
	LoginWaiterId        int
	LoginWaiterName      string
	LoginError           string
	CurrentWaiter        *models.Waiter
	FirstPin             bool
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
	slog.Info("render called", "name", name)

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
