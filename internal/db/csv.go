package db

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
)

func ExportItems(db *sql.DB, w io.Writer) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"name", "category", "subcategory", "price", "variant", "variant_price", "is_default"})

	items, err := GetItems(db, nil, nil, true, true)
	if err != nil {
		return fmt.Errorf("failed to get items: %w", err)
	}

	for _, item := range items {
		subCat := item.SubCatName
		if len(item.Variants) == 0 {
			cw.Write([]string{
				item.Name,
				item.CategoryName,
				subCat,
				strconv.Itoa(item.Price),
				"", "", "",
			})
			continue
		}

		for _, v := range item.Variants {
			variantPrice := ""
			if v.Price != nil {
				variantPrice = strconv.Itoa(*v.Price)
			}

			isDefault := "0"
			if v.IsDefault {
				isDefault = "1"
			}

			cw.Write([]string{
				item.Name,
				item.CategoryName,
				subCat,
				strconv.Itoa(item.Price),
				v.Name,
				variantPrice,
				isDefault,
			})
		}
	}

	cw.Flush()
	return cw.Error()
}

func ImportItems(db *sql.DB, r io.Reader) (imported, skipped, warned int, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	records, err := cr.ReadAll()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to read csv: %w", err)
	}

	start := 0
	if len(records) > 0 && len(records[0]) > 0 && records[0][0] == "name" {
		start = 1
	}

	type itemKey struct{ name, cat, subcat string }
	type variantRow struct {
		name      string
		price     *int
		isDefault bool
	}
	type itemGroup struct {
		price    int
		variants []variantRow
	}

	groups := map[itemKey]*itemGroup{}
	order := []itemKey{}
	for _, rec := range records[start:] {
		if len(rec) < 4 {
			continue
		}

		name := strings.TrimSpace(rec[0])
		cat := strings.TrimSpace(rec[1])
		subcat := strings.TrimSpace(rec[2])
		if name == "" {
			continue
		}

		price, err := strconv.Atoi(strings.TrimSpace(rec[3]))
		if err != nil {
			warned++
			continue
		}

		key := itemKey{name, cat, subcat}
		if _, ok := groups[key]; !ok {
			groups[key] = &itemGroup{price: price}
			order = append(order, key)
		}

		if len(rec) >= 5 && strings.TrimSpace(rec[4]) != "" {
			variantName := strings.TrimSpace(rec[4])
			var variantPrice *int
			if len(rec) >= 6 && strings.TrimSpace(rec[5]) != "" {
				p, err := strconv.Atoi(strings.TrimSpace(rec[5]))
				if err == nil {
					variantPrice = &p
				}
			}

			isDefault := false
			if len(rec) >= 7 && strings.TrimSpace(rec[6]) == "1" {
				isDefault = true
			}

			groups[key].variants = append(groups[key].variants, variantRow{variantName, variantPrice, isDefault})
		}
	}

	for _, key := range order {
		g := groups[key]

		catId, err := findOrCreateCategory(db, key.cat)
		if err != nil {
			warned++
			continue
		}

		var subCatId *int
		if key.subcat != "" {
			id, err := findOrCreateSubCategory(db, catId, key.subcat)
			if err != nil {
				warned++
				continue
			}

			subCatId = &id
		}

		var existingId int
		err = db.QueryRow(
			`SELECT id FROM items WHERE name = ? AND category_id = ? AND (sub_cat_id IS ? OR sub_cat_id = ?)`,
			key.name, catId, subCatId, subCatId,
		).Scan(&existingId)
		if err == nil {
			skipped++
			continue
		}

		item, err := CreateItem(db, key.name, catId, subCatId, g.price)
		if err != nil {
			warned++
			continue
		}
		imported++

		for _, v := range g.variants {
			variant, err := CreateVariant(db, item.Id, v.name, v.price, nil)
			if err != nil {
				slog.Warn("failed to create variant during import", "item", key.name, "variant", v.name, "error", err)
				warned++
				continue
			}

			if v.isDefault {
				if err := SetVariantDefault(db, item.Id, variant.Id); err != nil {
					slog.Warn("failed to set default variant during import", "error", err)
				}
			}
		}
	}

	return imported, skipped, warned, nil
}
