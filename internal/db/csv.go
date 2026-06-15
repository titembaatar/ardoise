package db

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
)

func ExportItems(db *sql.DB, w io.Writer) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{
		"name", "category", "subcategory", "price",
		"variant", "variant_group", "variant_price", "variant_price_mod", "is_default",
		"addon",
	})

	items, err := GetItems(db, nil, nil, true, true)
	if err != nil {
		return fmt.Errorf("failed to get items: %w", err)
	}

	for _, item := range items {
		subCat := item.SubCatName
		base := []string{item.Name, item.CategoryName, subCat, strconv.Itoa(item.Price)}
		variants, _ := GetVariantsAdmin(db, item.Id)
		addons, _ := csvGetDirectAddons(db, item.Id)

		if len(variants) == 0 && len(addons) == 0 {
			cw.Write(append(base, "", "", "", "", "", ""))
			continue
		}

		for _, v := range variants {
			vPrice, vMod := "", ""
			if v.Price != nil {
				vPrice = strconv.Itoa(*v.Price)
			}

			if v.PriceMod != nil {
				vMod = *v.PriceMod
			}

			isDefault := "0"
			if v.IsDefault {
				isDefault = "1"
			}

			cw.Write(append(base, v.Name, v.GroupName, vPrice, vMod, isDefault, ""))
		}

		for _, addonName := range addons {
			cw.Write(append(base, "", "", "", "", "", addonName))
		}
	}

	cw.Flush()
	return cw.Error()
}

func csvGetDirectAddons(db *sql.DB, itemId int) ([]string, error) {
	rows, err := db.Query(
		`SELECT name FROM item_addons
		WHERE item_id = ?
		ORDER BY name`,
		itemId,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addons []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		addons = append(addons, name)
	}

	return addons, rows.Err()
}

type csvColMap map[string]int

func (m csvColMap) get(rec []string, col string) string {
	idx, ok := m[col]
	if !ok || idx >= len(rec) {
		return ""
	}

	return strings.TrimSpace(rec[idx])
}

var defaultColMap = csvColMap{
	"name": 0, "category": 1, "subcategory": 2, "price": 3,
	"variant": 4, "variant_price": 5, "is_default": 6,
}

func ImportItems(db *sql.DB, r io.Reader) (imported, skipped, warned int, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	records, err := cr.ReadAll()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to read csv: %w", err)
	}

	start := 0
	cols := defaultColMap
	if len(records) > 0 && len(records[0]) > 0 && records[0][0] == "name" {
		cols = make(csvColMap)
		for i, col := range records[0] {
			cols[strings.TrimSpace(col)] = i
		}

		start = 1
	}

	type variantRow struct {
		name      string
		group     string
		price     *int
		priceMod  *string
		isDefault bool
	}

	type itemData struct {
		price    int
		variants []variantRow
		addons   []string
	}

	type itemKey struct{ name, cat, subcat string }

	groups := map[itemKey]*itemData{}
	order := []itemKey{}

	for _, rec := range records[start:] {
		name := cols.get(rec, "name")
		if name == "" {
			continue
		}

		price, err := strconv.Atoi(cols.get(rec, "price"))
		if err != nil {
			warned++
			continue
		}

		cat := cols.get(rec, "category")
		subcat := cols.get(rec, "subcategory")
		key := itemKey{name, cat, subcat}
		if _, ok := groups[key]; !ok {
			groups[key] = &itemData{price: price}
			order = append(order, key)
		}

		g := groups[key]

		if variantName := cols.get(rec, "variant"); variantName != "" {
			var vPrice *int
			if ps := cols.get(rec, "variant_price"); ps != "" {
				p, err := strconv.Atoi(ps)
				if err == nil {
					vPrice = &p
				}
			}

			var vPriceMod *string
			if pm := cols.get(rec, "variant_price_mod"); pm != "" {
				vPriceMod = &pm
			}

			g.variants = append(g.variants, variantRow{
				name:      variantName,
				group:     cols.get(rec, "variant_group"),
				price:     vPrice,
				priceMod:  vPriceMod,
				isDefault: cols.get(rec, "is_default") == "1",
			})
		}

		if addonName := cols.get(rec, "addon"); addonName != "" {
			dupe := false
			if !slices.Contains(g.addons, addonName) {
				g.addons = append(g.addons, addonName)
			}

			if !dupe {
				g.addons = append(g.addons, addonName)
			}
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
			`SELECT id FROM items
			WHERE name = ? AND category_id = ? AND (sub_cat_id IS ? OR sub_cat_id = ?)`,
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

		type groupVariantSet struct {
			variants           []variantRow
			defaultGroupItemId int
		}

		variantGroups := map[string]*groupVariantSet{}
		groupOrder := []string{}
		for _, v := range g.variants {
			if v.group == "" {
				variant, err := CreateVariant(db, item.Id, v.name, v.price, v.priceMod)
				if err != nil {
					slog.Warn("csv: failed to create variant", "item", key.name, "variant", v.name, "error", err)
					warned++
					continue
				}

				if v.isDefault {
					if err := SetVariantDefault(db, item.Id, variant.Id); err != nil {
						slog.Warn("csv: failed to set variant default", "error", err)
					}
				}
			} else {
				if _, ok := variantGroups[v.group]; !ok {
					variantGroups[v.group] = &groupVariantSet{}
					groupOrder = append(groupOrder, v.group)
				}

				variantGroups[v.group].variants = append(variantGroups[v.group].variants, v)
			}
		}

		for _, groupName := range groupOrder {
			gs := variantGroups[groupName]
			groupId, err := csvFindOrCreateVariantGroup(db, groupName)
			if err != nil {
				slog.Warn("csv: failed to find/create variant group", "group", groupName, "error", err)
				warned++
				continue
			}

			for _, v := range gs.variants {
				gItemId, err := csvFindOrCreateVariantGroupItem(db, groupId, v.name, v.price, v.priceMod)
				if err != nil {
					slog.Warn("csv: failed to find/create variant group item", "error", err)
					warned++
					continue
				}

				if v.isDefault {
					gs.defaultGroupItemId = gItemId
				}
			}

			if gs.defaultGroupItemId > 0 {
				if err := SetVariantGroupItemDefault(db, groupId, gs.defaultGroupItemId); err != nil {
					slog.Warn("csv: failed to set variant group default", "error", err)
				}
			}

			if err := LinkVariantGroup(db, item.Id, groupId); err != nil {
				slog.Warn("csv: failed to link variant group", "item", key.name, "group", groupName, "error", err)
				warned++
			}
		}

		for _, addonName := range g.addons {
			if _, err := db.Exec(
				`INSERT INTO item_addons (item_id, name)
				VALUES (?, ?)`,
				item.Id, addonName,
			); err != nil {
				slog.Warn("csv: failed to create addon", "item", key.name, "addon", addonName, "error", err)
				warned++
			}
		}
	}

	return imported, skipped, warned, nil
}

func csvFindOrCreateVariantGroup(db *sql.DB, name string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT id FROM variant_groups WHERE name = ?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}

	result, err := db.Exec(`INSERT INTO variant_groups (name) VALUES (?)`, name)
	if err != nil {
		return 0, fmt.Errorf("failed to create variant group %q: %w", name, err)
	}

	newId, _ := result.LastInsertId()
	return int(newId), nil
}

func csvFindOrCreateVariantGroupItem(db *sql.DB, groupId int, name string, price *int, priceMod *string) (int, error) {
	var id int
	err := db.QueryRow(
		`SELECT id FROM variant_group_items WHERE group_id = ? AND name = ?`,
		groupId, name,
	).Scan(&id)
	if err == nil {
		return id, nil
	}

	result, err := db.Exec(
		`INSERT INTO variant_group_items (group_id, name, price, price_mod) VALUES (?, ?, ?, ?)`,
		groupId, name, price, priceMod,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create variant group item %q: %w", name, err)
	}

	newId, _ := result.LastInsertId()
	return int(newId), nil
}
