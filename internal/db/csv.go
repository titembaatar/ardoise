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
	cw.Write([]string{
		"name", "category", "subcategory", "price",
		"variant", "variant_group", "variant_price", "variant_price_mod", "is_default",
		"addon", "addon_group",
	})

	items, err := GetItems(db, nil, nil, true, true)
	if err != nil {
		return fmt.Errorf("failed to get items: %w", err)
	}

	for _, item := range items {
		base := []string{
			item.Name, item.CategoryName, item.SubCatName, strconv.Itoa(item.Price),
		}
		wrote := false

		for _, v := range item.Variants {
			price := ""
			if v.Price != nil {
				price = strconv.Itoa(*v.Price)
			}

			priceMod := ""
			if v.PriceMod != nil {
				priceMod = *v.PriceMod
			}

			isDefault := "0"
			if v.IsDefault {
				isDefault = "1"
			}

			cw.Write(append(base, v.Name, "", price, priceMod, isDefault, "", ""))
			wrote = true
		}

		vgs, err := GetItemVariantGroups(db, item.Id)
		if err != nil {
			return fmt.Errorf("failed to get variant groups for item %d: %w", item.Id, err)
		}

		for _, vg := range vgs {
			for _, vgi := range vg.Items {
				price := ""
				if vgi.Price != nil {
					price = strconv.Itoa(*vgi.Price)
				}

				priceMod := ""
				if vgi.PriceMod != nil {
					priceMod = *vgi.PriceMod
				}

				isDefault := "0"
				if vgi.IsDefault {
					isDefault = "1"
				}

				cw.Write(append(base, vgi.Name, vg.Name, price, priceMod, isDefault, "", ""))
				wrote = true
			}
		}

		directAddons, err := GetAddons(db, item.Id)
		if err != nil {
			return fmt.Errorf("failed to get addons for item %d: %w", item.Id, err)
		}

		for _, a := range directAddons {
			cw.Write(append(base, "", "", "", "", "", a.Name, ""))
			wrote = true
		}

		ags, err := GetItemAddonGroups(db, item.Id)
		if err != nil {
			return fmt.Errorf("failed to get addon groups for item %d: %w", item.Id, err)
		}

		seenAddonGroups := make(map[int]bool)
		for _, ag := range ags {
			seenAddonGroups[ag.Id] = true
			if len(ag.Items) == 0 {
				cw.Write(append(base, "", "", "", "", "", "", ag.Name))
				wrote = true
			}

			for _, agi := range ag.Items {
				cw.Write(append(base, "", "", "", "", "", agi.Name, ag.Name))
				wrote = true
			}
		}

		if item.SubCatId != nil {
			subAgs, err := GetSubCatAddonGroups(db, *item.SubCatId)
			if err != nil {
				return fmt.Errorf("failed to get subcategory addon groups for item %d: %w", item.Id, err)
			}

			for _, ag := range subAgs {
				if seenAddonGroups[ag.Id] {
					continue
				}

				if len(ag.Items) == 0 {
					cw.Write(append(base, "", "", "", "", "", "", ag.Name))
					wrote = true
				}

				for _, agi := range ag.Items {
					cw.Write(append(base, "", "", "", "", "", agi.Name, ag.Name))
					wrote = true
				}
			}
		}

		if !wrote {
			cw.Write(append(base, "", "", "", "", "", "", ""))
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

	if len(records) == 0 {
		return 0, 0, 0, nil
	}

	type colLayout struct {
		variant, variantGroup, variantPrice, variantPriceMod, isDefault, addon, addonGroup int
	}
	var cols colLayout
	start := 0

	if len(records[0]) > 0 && records[0][0] == "name" {
		start = 1
		if len(records[0]) >= 11 && records[0][5] == "variant_group" {
			cols = colLayout{4, 5, 6, 7, 8, 9, 10} // new format
		} else {
			cols = colLayout{4, -1, 5, -1, 6, -1, -1} // old format
		}
	} else {
		cols = colLayout{4, -1, 5, -1, 6, -1, -1} // no header, assume old
	}

	getField := func(rec []string, idx int) string {
		if idx < 0 || idx >= len(rec) {
			return ""
		}

		return strings.TrimSpace(rec[idx])
	}

	type itemKey struct{ name, cat, subcat string }
	type variantRow struct {
		name      string
		group     string
		price     *int
		priceMod  *string
		isDefault bool
	}
	type addonRow struct {
		group string
		item  string
	}
	type itemGroup struct {
		price    int
		variants []variantRow
		addons   []addonRow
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

		g := groups[key]
		variantName := getField(rec, cols.variant)
		variantGroup := getField(rec, cols.variantGroup)
		addonName := getField(rec, cols.addon)
		addonGroup := getField(rec, cols.addonGroup)

		if addonName != "" || addonGroup != "" {
			g.addons = append(g.addons, addonRow{group: addonGroup, item: addonName})
			continue
		}

		if variantName != "" {
			var vPrice *int
			if p := getField(rec, cols.variantPrice); p != "" {
				n, err := strconv.Atoi(p)
				if err == nil {
					vPrice = &n
				}
			}
			var vPriceMod *string
			if pm := getField(rec, cols.variantPriceMod); pm != "" {
				vPriceMod = &pm
			}

			isDefault := getField(rec, cols.isDefault) == "1"
			g.variants = append(g.variants, variantRow{
				name: variantName, group: variantGroup,
				price: vPrice, priceMod: vPriceMod, isDefault: isDefault,
			})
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

		type groupAccum struct {
			groupId int
			items   []variantRow
		}
		variantGroups := map[string]*groupAccum{}
		var directVariants []variantRow
		for _, v := range g.variants {
			if v.group == "" {
				directVariants = append(directVariants, v)
			} else {
				if _, ok := variantGroups[v.group]; !ok {
					gId, err := findOrCreateVariantGroup(db, v.group)
					if err != nil {
						slog.Warn("failed to find/create variant group", "group", v.group, "error", err)
						warned++
						continue
					}

					variantGroups[v.group] = &groupAccum{groupId: gId}
				}

				variantGroups[v.group].items = append(variantGroups[v.group].items, v)
			}
		}

		for _, v := range directVariants {
			variant, err := CreateVariant(db, item.Id, v.name, v.price, v.priceMod)
			if err != nil {
				slog.Warn("failed to create variant", "item", key.name, "variant", v.name, "error", err)
				warned++
				continue
			}

			if v.isDefault {
				if err := SetVariantDefault(db, item.Id, variant.Id); err != nil {
					slog.Warn("failed to set default variant", "error", err)
				}
			}
		}

		for _, ga := range variantGroups {
			for _, v := range ga.items {
				gItemId, err := findOrCreateVariantGroupItem(db, ga.groupId, v.name, v.price, v.priceMod)
				if err != nil {
					slog.Warn("failed to find/create variant group item", "error", err)
					warned++
					continue
				}

				if v.isDefault {
					db.Exec(`UPDATE variant_group_items SET is_default = 1 WHERE id = ?`, gItemId)
				}
			}

			if err := LinkVariantGroup(db, item.Id, ga.groupId); err != nil {
				slog.Warn("failed to link variant group", "item", key.name, "error", err)
				warned++
			}
		}

		type addonGroupAccum struct {
			groupId int
			items   []string
		}
		addonGroups := map[string]*addonGroupAccum{}
		for _, a := range g.addons {
			if a.group == "" {
				if a.item == "" {
					continue
				}

				if _, err := CreateAddon(db, item.Id, a.item); err != nil {
					slog.Warn("failed to create direct addon", "item", key.name, "addon", a.item, "error", err)
					warned++
				}

				continue
			}

			if _, ok := addonGroups[a.group]; !ok {
				gId, err := findOrCreateAddonGroup(db, a.group)
				if err != nil {
					slog.Warn("failed to find/create addon group", "group", a.group, "error", err)
					warned++
					continue
				}

				addonGroups[a.group] = &addonGroupAccum{groupId: gId}
			}

			if a.item != "" {
				addonGroups[a.group].items = append(addonGroups[a.group].items, a.item)
			}
		}

		for _, ag := range addonGroups {
			for _, itemName := range ag.items {
				if err := findOrCreateAddonGroupItem(db, ag.groupId, itemName); err != nil {
					slog.Warn("failed to find/create addon group item", "error", err)
					warned++
				}
			}

			if err := LinkAddonGroup(db, item.Id, ag.groupId); err != nil {
				slog.Warn("failed to link addon group", "item", key.name, "error", err)
				warned++
			}
		}
	}

	return imported, skipped, warned, nil
}

func findOrCreateVariantGroup(db *sql.DB, name string) (int, error) {
	var id int
	err := db.QueryRow("SELECT id FROM variant_groups WHERE name = ?", name).Scan(&id)
	if err == nil {
		return id, nil
	}

	result, err := db.Exec("INSERT INTO variant_groups (name) VALUES (?)", name)
	if err != nil {
		return 0, fmt.Errorf("failed to create variant group %q: %w", name, err)
	}

	rawId, err := result.LastInsertId()
	return int(rawId), err
}

func findOrCreateVariantGroupItem(db *sql.DB, groupId int, name string, price *int, priceMod *string) (int, error) {
	var id int
	err := db.QueryRow(
		`SELECT id FROM variant_group_items
		WHERE group_id = ? AND name = ?`,
		groupId, name,
	).Scan(&id)
	if err == nil {
		return id, nil
	}

	result, err := db.Exec(
		`INSERT INTO variant_group_items (group_id, name, price, price_mod)
		VALUES (?, ?, ?, ?)`,
		groupId, name, price, priceMod,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create variant group item %q: %w", name, err)
	}

	rawId, err := result.LastInsertId()
	return int(rawId), err
}

func findOrCreateAddonGroup(db *sql.DB, name string) (int, error) {
	var id int
	err := db.QueryRow("SELECT id FROM addon_groups WHERE name = ?", name).Scan(&id)
	if err == nil {
		return id, nil
	}

	result, err := db.Exec("INSERT INTO addon_groups (name) VALUES (?)", name)
	if err != nil {
		return 0, fmt.Errorf("failed to create addon group %q: %w", name, err)
	}

	rawId, err := result.LastInsertId()
	return int(rawId), err
}

func findOrCreateAddonGroupItem(db *sql.DB, groupId int, name string) error {
	var id int
	err := db.QueryRow(
		`SELECT id FROM addon_group_items
		WHERE group_id = ? AND name = ?`,
		groupId, name,
	).Scan(&id)
	if err == nil {
		return nil
	}

	_, err = db.Exec(
		`INSERT INTO addon_group_items (group_id, name)
		VALUES (?, ?)`,
		groupId, name,
	)
	return err
}
