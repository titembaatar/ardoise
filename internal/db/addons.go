package db

import (
	"database/sql"
	"fmt"

	"ardoise/internal/models"
)

func GetAddons(db *sql.DB, itemId int) ([]models.ItemAddon, error) {
	rows, err := db.Query(
		`SELECT id, item_id, name
		FROM item_addons WHERE item_id = ?`,
		itemId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get addons: %w", err)
	}
	defer rows.Close()

	var addons []models.ItemAddon
	for rows.Next() {
		var v models.ItemAddon
		if err := rows.Scan(&v.Id, &v.ItemId, &v.Name); err != nil {
			return nil, fmt.Errorf("failed to scan addon: %w", err)
		}

		addons = append(addons, v)
	}

	return addons, rows.Err()
}

func CreateAddon(db *sql.DB, itemId int, name string) (models.ItemAddon, error) {
	result, err := db.Exec(
		`INSERT INTO item_addons (item_id, name)
		VALUES (?, ?)`,
		itemId, name,
	)
	if err != nil {
		return models.ItemAddon{}, fmt.Errorf("failed to create addon: %w", err)
	}

	id, _ := result.LastInsertId()
	return models.ItemAddon{
		Id:     int(id),
		ItemId: itemId,
		Name:   name,
	}, nil
}

func UpdateAddon(db *sql.DB, id int, name string) error {
	_, err := db.Exec(
		`UPDATE item_addons SET name = ? WHERE id = ?`,
		name, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update addon: %w", err)
	}

	return nil
}

func DeleteAddon(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM item_addons WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete addon: %w", err)
	}

	return nil
}

func GetAddonGroups(db *sql.DB) ([]models.AddonGroup, error) {
	rows, err := db.Query(
		`SELECT id, name
		FROM addon_groups
		ORDER BY name ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get addon groups: %w", err)
	}
	defer rows.Close()

	var groups []models.AddonGroup
	for rows.Next() {
		var g models.AddonGroup
		if err := rows.Scan(&g.Id, &g.Name); err != nil {
			return nil, fmt.Errorf("failed to scan addon group: %w", err)
		}

		groups = append(groups, g)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows.Close()

	for i, g := range groups {
		items, err := GetAddonGroupItems(db, g.Id)
		if err != nil {
			return nil, err
		}

		groups[i].Items = items
	}

	return groups, nil
}

func CreateAddonGroup(db *sql.DB, name string) (models.AddonGroup, error) {
	result, err := db.Exec(`INSERT INTO addon_groups (name) VALUES (?)`, name)
	if err != nil {
		return models.AddonGroup{}, fmt.Errorf("failed to create addon group: %w", err)
	}

	id, _ := result.LastInsertId()
	return models.AddonGroup{Id: int(id), Name: name}, nil
}

func UpdateAddonGroup(db *sql.DB, id int, name string) error {
	_, err := db.Exec(`UPDATE addon_groups SET name = ? WHERE id = ?`, name, id)
	if err != nil {
		return fmt.Errorf("failed to update addon group: %w", err)
	}

	return nil
}

func DeleteAddonGroup(db *sql.DB, id int) error {
	_, err := db.Exec(`DELETE FROM addon_groups WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete addon group: %w", err)
	}

	return nil
}

func CreateAddonGroupItem(db *sql.DB, groupId int, name string) (models.AddonGroupItem, error) {
	result, err := db.Exec(
		`INSERT INTO addon_group_items (group_id, name)
		VALUES (?, ?)`,
		groupId, name,
	)
	if err != nil {
		return models.AddonGroupItem{}, fmt.Errorf("failed to create addon group item: %w", err)
	}

	id, _ := result.LastInsertId()
	return models.AddonGroupItem{Id: int(id), GroupId: groupId, Name: name}, nil
}

func UpdateAddonGroupItem(db *sql.DB, id int, name string) error {
	_, err := db.Exec(
		`UPDATE addon_group_items
		SET name = ?
		WHERE id = ?`,
		name,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update addon group item: %w", err)
	}

	return nil
}

func DeleteAddonGroupItem(db *sql.DB, id int) error {
	_, err := db.Exec(`DELETE FROM addon_group_items WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete addon group item: %w", err)
	}

	return nil
}

func GetAddonGroupItems(db *sql.DB, groupId int) ([]models.AddonGroupItem, error) {
	rows, err := db.Query(
		`SELECT id, group_id, name
		FROM addon_group_items
		WHERE group_id = ?
		ORDER BY name ASC`,
		groupId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get addon group items: %w", err)
	}
	defer rows.Close()

	var items []models.AddonGroupItem
	for rows.Next() {
		var item models.AddonGroupItem
		if err := rows.Scan(&item.Id, &item.GroupId, &item.Name); err != nil {
			return nil, fmt.Errorf("failed to scan addon group item: %w", err)
		}

		items = append(items, item)
	}

	return items, rows.Err()
}

func GetItemAddonGroups(db *sql.DB, itemId int) ([]models.AddonGroup, error) {
	rows, err := db.Query(
		`SELECT ag.id, ag.name
		FROM addon_groups ag
		JOIN item_addon_groups iag ON iag.group_id = ag.id
		WHERE iag.item_id = ?
		ORDER BY ag.name ASC`,
		itemId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get item addon groups: %w", err)
	}
	defer rows.Close()

	var groups []models.AddonGroup
	for rows.Next() {
		var g models.AddonGroup
		if err := rows.Scan(&g.Id, &g.Name); err != nil {
			return nil, fmt.Errorf("failed to scan addon group: %w", err)
		}

		groups = append(groups, g)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows.Close()

	for i, g := range groups {
		items, err := GetAddonGroupItems(db, g.Id)
		if err != nil {
			return nil, err
		}

		groups[i].Items = items
	}

	return groups, nil
}

func LinkAddonGroup(db *sql.DB, itemId int, groupId int) error {
	_, err := db.Exec(
		`INSERT OR IGNORE INTO item_addon_groups (item_id, group_id)
		VALUES (?, ?)`,
		itemId, groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to link addon group: %w", err)
	}

	return nil
}

func UnlinkAddonGroup(db *sql.DB, itemId int, groupId int) error {
	_, err := db.Exec(
		`DELETE FROM item_addon_groups
		WHERE item_id = ? AND group_id = ?`,
		itemId, groupId,
	)
	if err != nil {
		return fmt.Errorf("failed to unlink addon group: %w", err)
	}

	return nil
}

func GetSubCatAddonGroups(db *sql.DB, subCatId int) ([]models.AddonGroup, error) {
	rows, err := db.Query(
		`SELECT ag.id, ag.name
		FROM addon_groups ag
		JOIN subcat_addon_groups sag ON sag.group_id = ag.id
		WHERE sag.sub_cat_id = ?
		ORDER BY ag.name ASC`,
		subCatId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get sub cat addon groups: %w", err)
	}
	defer rows.Close()

	var groups []models.AddonGroup
	for rows.Next() {
		var g models.AddonGroup
		if err := rows.Scan(&g.Id, &g.Name); err != nil {
			return nil, fmt.Errorf("failed to scan addon group: %w", err)
		}

		groups = append(groups, g)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows.Close()

	for i, g := range groups {
		items, err := GetAddonGroupItems(db, g.Id)
		if err != nil {
			return nil, err
		}
		groups[i].Items = items
	}

	return groups, nil
}

func LinkSubCatAddonGroup(db *sql.DB, subCatId, groupId int) error {
	_, err := db.Exec(
		`INSERT OR IGNORE INTO subcat_addon_groups (sub_cat_id, group_id)
		VALUES (?, ?)`,
		subCatId, groupId,
	)
	return err
}

func UnlinkSubCatAddonGroup(db *sql.DB, subCatId, groupId int) error {
	_, err := db.Exec(
		`DELETE FROM subcat_addon_groups
		WHERE sub_cat_id = ? AND group_id = ?`,
		subCatId, groupId,
	)
	return err
}

func GetResolvedAddons(db *sql.DB, itemId int, subCatId *int) ([]models.ItemAddon, error) {
	addons, err := GetAddons(db, itemId)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	for _, a := range addons {
		seen[a.Name] = true
	}

	itemGroups, err := GetItemAddonGroups(db, itemId)
	if err != nil {
		return nil, err
	}

	for _, g := range itemGroups {
		for _, item := range g.Items {
			if !seen[item.Name] {
				seen[item.Name] = true
				addons = append(addons, models.ItemAddon{
					Id:        item.Id,
					ItemId:    itemId,
					Name:      item.Name,
					GroupName: g.Name,
				})
			}
		}
	}

	if subCatId != nil {
		subcatGroups, err := GetSubCatAddonGroups(db, *subCatId)
		if err != nil {
			return nil, err
		}

		for _, g := range subcatGroups {
			for _, item := range g.Items {
				if !seen[item.Name] {
					seen[item.Name] = true
					addons = append(addons, models.ItemAddon{
						Id:        item.Id,
						ItemId:    itemId,
						Name:      item.Name,
						GroupName: g.Name,
					})
				}
			}
		}
	}

	return addons, nil
}
