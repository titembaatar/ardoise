package db

import (
	"database/sql"
	"fmt"

	"ardoise/internal/models"
)

func GetVariants(db *sql.DB, itemId int) ([]models.ItemVariant, error) {
	rows, err := db.Query(
		`SELECT id, item_id, name, price, price_mod, is_default
		FROM item_variants WHERE item_id = ?
		ORDER BY is_default DESC, name ASC`,
		itemId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get variants: %w", err)
	}
	defer rows.Close()

	var variants []models.ItemVariant
	for rows.Next() {
		var v models.ItemVariant
		var price sql.NullInt64
		var priceMod sql.NullString
		if err := rows.Scan(&v.Id, &v.ItemId, &v.Name, &price, &priceMod, &v.IsDefault); err != nil {
			return nil, fmt.Errorf("failed to scan variant: %w", err)
		}

		v.Price = scanNullInt(price)
		v.PriceMod = scanNullString(priceMod)
		variants = append(variants, v)
	}

	return variants, rows.Err()
}

func CreateVariant(db *sql.DB, itemId int, name string, price *int, priceMod *string) (models.ItemVariant, error) {
	result, err := db.Exec(
		`INSERT INTO item_variants (item_id, name, price, price_mod, is_default)
		VALUES (?, ?, ?, ?, 0)`,
		itemId, name, price, priceMod,
	)
	if err != nil {
		return models.ItemVariant{}, fmt.Errorf("failed to create variant: %w", err)
	}

	id, _ := result.LastInsertId()
	return models.ItemVariant{
		Id:        int(id),
		ItemId:    itemId,
		Name:      name,
		Price:     price,
		PriceMod:  priceMod,
		IsDefault: false,
	}, nil
}

func UpdateVariant(db *sql.DB, variantId int, name string, price *int, priceMod *string) error {
	_, err := db.Exec(
		`UPDATE item_variants
		SET name = ?, price = ?, price_mod = ?
		WHERE id = ?`,
		name, price, priceMod,
		variantId,
	)
	if err != nil {
		return fmt.Errorf("failed to update variant: %w", err)
	}

	return nil
}

func DeleteVariant(db *sql.DB, variantId int) error {
	_, err := db.Exec("DELETE FROM item_variants WHERE id = ?", variantId)
	if err != nil {
		return fmt.Errorf("failed to delete variant: %w", err)
	}

	return nil
}

func SetVariantDefault(db *sql.DB, itemId, variantId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`UPDATE item_variants
		SET is_default = 0
		WHERE item_id = ?`,
		itemId,
	)
	if err != nil {
		return fmt.Errorf("failed to clear defaults: %w", err)
	}

	if variantId > 0 {
		_, err = tx.Exec(
			`UPDATE item_variants
			SET is_default = 1
			WHERE id = ? AND item_id = ?`,
			variantId, itemId,
		)
		if err != nil {
			return fmt.Errorf("failed to set default: %w", err)
		}
	} else {
		var groupDefaultName string
		tx.QueryRow(`
			SELECT vgi.name
			FROM variant_group_items vgi
			JOIN item_variant_groups ivg ON ivg.group_id = vgi.group_id
			WHERE ivg.item_id = ? AND vgi.is_default = 1
			LIMIT 1`,
			itemId,
		).Scan(&groupDefaultName)

		if groupDefaultName != "" {
			tx.Exec(
				`UPDATE item_variants
				SET is_default = 1
				WHERE item_id = ? AND name = ?`,
				itemId, groupDefaultName,
			)
		}
	}

	return tx.Commit()
}

func GetVariantGroups(db *sql.DB) ([]models.VariantGroup, error) {
	rows, err := db.Query(
		`SELECT id, name
		FROM variant_groups
		ORDER BY name ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get variant groups: %w", err)
	}
	defer rows.Close()

	var groups []models.VariantGroup
	for rows.Next() {
		var g models.VariantGroup
		if err := rows.Scan(&g.Id, &g.Name); err != nil {
			return nil, fmt.Errorf("failed to scan variant group: %w", err)
		}

		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows.Close()

	for i, g := range groups {
		items, err := GetVariantGroupItems(db, g.Id)
		if err != nil {
			return nil, err
		}

		groups[i].Items = items
	}

	return groups, nil
}

func CreateVariantGroup(db *sql.DB, name string) (models.VariantGroup, error) {
	result, err := db.Exec(
		`INSERT INTO variant_groups (name)
		VALUES (?)`,
		name,
	)
	if err != nil {
		return models.VariantGroup{}, fmt.Errorf("failed to create variant group: %w", err)
	}

	id, _ := result.LastInsertId()
	return models.VariantGroup{Id: int(id), Name: name}, nil
}

func UpdateVariantGroup(db *sql.DB, id int, name string) error {
	_, err := db.Exec(
		`UPDATE variant_groups
		SET name = ?
		WHERE id = ?`,
		name, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update variant group: %w", err)
	}

	return nil
}

func DeleteVariantGroup(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM variant_groups WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete variant group: %w", err)
	}

	return nil
}

func GetVariantGroupItems(db *sql.DB, groupId int) ([]models.VariantGroupItem, error) {
	rows, err := db.Query(
		`SELECT id, group_id, name, price, price_mod, is_default
		FROM variant_group_items
		WHERE group_id = ?
		ORDER BY is_default DESC, name ASC`,
		groupId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get variant group items: %w", err)
	}
	defer rows.Close()

	var items []models.VariantGroupItem
	for rows.Next() {
		var item models.VariantGroupItem
		var price sql.NullInt64
		var priceMod sql.NullString
		err := rows.Scan(&item.Id, &item.GroupId, &item.Name, &price, &priceMod, &item.IsDefault)
		if err != nil {
			return nil, fmt.Errorf("failed to scan variant group item: %w", err)
		}

		item.Price = scanNullInt(price)
		item.PriceMod = scanNullString(priceMod)
		items = append(items, item)
	}

	return items, rows.Err()
}

func CreateVariantGroupItem(db *sql.DB, groupId int, name string, price *int, priceMod *string) (models.VariantGroupItem, error) {
	result, err := db.Exec(
		`INSERT INTO variant_group_items (group_id, name, price, price_mod)
		VALUES (?, ?, ?, ?)`,
		groupId, name, price, priceMod,
	)
	if err != nil {
		return models.VariantGroupItem{}, fmt.Errorf("failed to create variant group item: %w", err)
	}

	id, _ := result.LastInsertId()
	return models.VariantGroupItem{Id: int(id), GroupId: groupId, Name: name, Price: price, PriceMod: priceMod}, nil
}

func UpdateVariantGroupItem(db *sql.DB, id int, name string, price *int, priceMod *string) error {
	_, err := db.Exec(
		`UPDATE variant_group_items
		SET name = ?, price = ?, price_mod = ?
		WHERE id = ?`,
		name, price, priceMod,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update variant group item: %w", err)
	}

	return nil
}

func DeleteVariantGroupItem(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM variant_group_items WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete variant group item: %w", err)
	}

	return nil
}

func SetVariantGroupItemDefault(db *sql.DB, groupId, vgItemId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err = tx.Exec(
		`UPDATE variant_group_items
		SET is_default = 0
		WHERE group_id = ?`,
		groupId,
	); err != nil {
		return fmt.Errorf("failed to clear group defaults: %w", err)
	}

	var defaultName string
	if vgItemId > 0 {
		if _, err = tx.Exec(
			`UPDATE variant_group_items
			SET is_default = 1
			WHERE id = ? AND group_id = ?`,
			vgItemId, groupId,
		); err != nil {
			return fmt.Errorf("failed to set group default: %w", err)
		}
		tx.QueryRow(
			`SELECT name FROM variant_group_items
			WHERE id = ?`,
			vgItemId,
		).Scan(&defaultName)
	}

	if defaultName != "" {
		rows, err := tx.Query(
			`SELECT item_id FROM item_variant_groups
			WHERE group_id = ?`,
			groupId,
		)
		if err != nil {
			return fmt.Errorf("failed to get linked items: %w", err)
		}

		var itemIds []int
		for rows.Next() {
			var id int
			rows.Scan(&id)
			itemIds = append(itemIds, id)
		}
		rows.Close()

		for _, itemId := range itemIds {
			var hasDefault int
			tx.QueryRow(
				`SELECT COUNT(*) FROM item_variants
				WHERE item_id = ? AND is_default = 1`,
				itemId,
			).Scan(&hasDefault)
			if hasDefault > 0 {
				continue
			}
			tx.Exec(
				`UPDATE item_variants
				SET is_default = 1
				WHERE item_id = ? AND name = ?`,
				itemId, defaultName,
			)
		}
	}

	return tx.Commit()
}

func GetItemVariantGroups(db *sql.DB, itemId int) ([]models.VariantGroup, error) {
	rows, err := db.Query(
		`SELECT vg.id, vg.name
		FROM variant_groups vg
		JOIN item_variant_groups ivg ON ivg.group_id = vg.id
		WHERE ivg.item_id = ?
		ORDER BY vg.name ASC`,
		itemId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get item variant groups: %w", err)
	}
	defer rows.Close()

	var groups []models.VariantGroup
	for rows.Next() {
		var g models.VariantGroup
		if err := rows.Scan(&g.Id, &g.Name); err != nil {
			return nil, fmt.Errorf("failed to scan variant group: %w", err)
		}

		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows.Close()

	for i, g := range groups {
		items, err := GetVariantGroupItems(db, g.Id)
		if err != nil {
			return nil, err
		}

		groups[i].Items = items
	}

	return groups, nil
}

func LinkVariantGroup(db *sql.DB, itemId, groupId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT OR IGNORE INTO item_variant_groups (item_id, group_id)
		VALUES (?, ?)`,
		itemId, groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to link variant group: %w", err)
	}

	var itemPrice int
	err = tx.QueryRow("SELECT price FROM items WHERE id = ?", itemId).Scan(&itemPrice)
	if err != nil {
		return fmt.Errorf("failed to get item price: %w", err)
	}

	rows, err := tx.Query(
		`SELECT name, price, price_mod
		FROM variant_group_items
		WHERE group_id = ?`,
		groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to get group items: %w", err)
	}
	defer rows.Close()

	type groupVariant struct {
		name     string
		price    sql.NullInt64
		priceMod sql.NullString
	}

	var variants []groupVariant
	for rows.Next() {
		var v groupVariant
		if err := rows.Scan(&v.name, &v.price, &v.priceMod); err != nil {
			return fmt.Errorf("failed to scan group item: %w", err)
		}

		variants = append(variants, v)
	}
	rows.Close()

	for _, v := range variants {
		var exists int
		tx.QueryRow(
			`SELECT COUNT(*)
			FROM item_variants
			WHERE item_id = ? AND name = ?`,
			itemId, v.name,
		).Scan(&exists)
		if exists > 0 {
			continue
		}

		price := scanNullInt(v.price)
		priceMod := scanNullString(v.priceMod)
		_, err = tx.Exec(
			`INSERT INTO item_variants (item_id, name, price, price_mod, is_default)
			VALUES (?, ?, ?, ?, 0)`,
			itemId, v.name, price, priceMod,
		)
		if err != nil {
			return fmt.Errorf("failed to insert variant from group: %w", err)
		}
	}

	var defaultName string
	tx.QueryRow(
		`SELECT name FROM variant_group_items
		WHERE group_id = ? AND is_default = 1`,
		groupId,
	).Scan(&defaultName)
	if defaultName != "" {
		var hasDefault int
		tx.QueryRow(
			`SELECT COUNT(*) FROM item_variants
			WHERE item_id = ? AND is_default = 1`,
			itemId,
		).Scan(&hasDefault)
		if hasDefault == 0 {
			tx.Exec(
				`UPDATE item_variants
				SET is_default = 1
				WHERE item_id = ? AND name = ?`,
				itemId, defaultName,
			)
		}
	}

	return tx.Commit()
}

func UnlinkVariantGroup(db *sql.DB, itemId, groupId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(
		`SELECT name
		FROM variant_group_items
		WHERE group_id = ?`,
		groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to get group items: %w", err)
	}

	var names []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		names = append(names, name)
	}

	rows.Close()

	for _, name := range names {
		_, err = tx.Exec(
			`UPDATE round_items
			SET variant_id = NULL
			WHERE variant_id IN (
				SELECT id FROM item_variants
				WHERE item_id = ? AND name = ?
			)`,
			itemId, name,
		)
		if err != nil {
			return fmt.Errorf("failed to clear round_items variant ref: %w", err)
		}
		_, err = tx.Exec(
			`DELETE FROM item_variants
			WHERE item_id = ? AND name = ?`,
			itemId, name,
		)
		if err != nil {
			return fmt.Errorf("failed to delete variant: %w", err)
		}
	}

	_, err = tx.Exec(
		`DELETE FROM item_variant_groups
		WHERE item_id = ? AND group_id = ?`,
		itemId, groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to unlink variant group: %w", err)
	}

	return tx.Commit()
}

func PropagateVariantGroupItem(db *sql.DB, groupId int, oldName, newName string, price *int, priceMod *string) error {
	rows, err := db.Query(
		`SELECT item_id
		FROM item_variant_groups
		WHERE group_id = ?`,
		groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to get linked items: %w", err)
	}

	var itemIds []int
	for rows.Next() {
		var id int
		rows.Scan(&id)
		itemIds = append(itemIds, id)
	}

	rows.Close()

	for _, itemId := range itemIds {
		_, err = db.Exec(
			`UPDATE item_variants
			SET name = ?, price = ?, price_mod = ?
			WHERE item_id = ? AND name = ?`,
			newName, price, priceMod,
			itemId, oldName,
		)
		if err != nil {
			return fmt.Errorf("failed to propagate variant to item %d: %w", itemId, err)
		}
	}
	return nil
}

func PropagateNewVariantGroupItem(db *sql.DB, groupId int, name string, price *int, priceMod *string) error {
	rows, err := db.Query(
		`SELECT item_id
		FROM item_variant_groups
		WHERE group_id = ?`,
		groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to get linked items: %w", err)
	}

	var itemIds []int
	for rows.Next() {
		var id int
		rows.Scan(&id)
		itemIds = append(itemIds, id)
	}

	rows.Close()

	for _, itemId := range itemIds {
		var exists int
		db.QueryRow(
			`SELECT COUNT(*) FROM item_variants
			WHERE item_id = ? AND name = ?`,
			itemId, name,
		).Scan(&exists)
		if exists > 0 {
			continue
		}

		_, err = db.Exec(
			`INSERT INTO item_variants (item_id, name, price, price_mod, is_default)
			VALUES (?, ?, ?, ?, 0)`,
			itemId, name, price, priceMod,
		)
		if err != nil {
			return fmt.Errorf("failed to propagate new variant to item %d: %w", itemId, err)
		}
	}
	return nil
}

func PropagateDeleteVariantGroupItem(db *sql.DB, groupId int, name string) error {
	rows, err := db.Query(
		`SELECT item_id
		FROM item_variant_groups
		WHERE group_id = ?`,
		groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to get linked items: %w", err)
	}

	var itemIds []int
	for rows.Next() {
		var id int
		rows.Scan(&id)
		itemIds = append(itemIds, id)
	}

	rows.Close()

	for _, itemId := range itemIds {
		db.Exec(
			`UPDATE item_variants
			SET is_default = 0
			WHERE item_id = ? AND name = ? AND is_default = 1`,
			itemId, name,
		)
		_, err = db.Exec(
			`DELETE FROM item_variants
			WHERE item_id = ? AND name = ?`,
			itemId, name,
		)
		if err != nil {
			return fmt.Errorf("failed to propagate delete to item %d: %w", itemId, err)
		}
	}

	return nil
}

func GetVariantsAdmin(db *sql.DB, itemId int) ([]models.ItemVariant, error) {
	variants, err := GetVariants(db, itemId)
	if err != nil {
		return nil, err
	}

	groups, err := GetItemVariantGroups(db, itemId)
	if err != nil {
		return nil, err
	}

	nameToGroup := make(map[string]string)
	for _, g := range groups {
		for _, item := range g.Items {
			nameToGroup[item.Name] = g.Name
		}
	}

	for i, v := range variants {
		if gname, ok := nameToGroup[v.Name]; ok {
			variants[i].GroupName = gname
		}
	}

	return variants, nil
}
