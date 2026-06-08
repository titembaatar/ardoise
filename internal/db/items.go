package db

import (
	"database/sql"
	"fmt"
	"strings"

	"ardoise/internal/models"
)

func GetItems(db *sql.DB, categoryId *int, subCatId *int, includeUnavailable bool, sortAlpha bool) ([]models.Item, error) {
	query := `SELECT i.id, i.name, i.category_id, c.name, i.sub_cat_id, sc.name, i.price, i.available
		FROM items i
		JOIN categories c ON c.id = i.category_id
		LEFT JOIN sub_categories sc ON sc.id = i.sub_cat_id`

	conditions := []string{}
	args := []any{}

	if !includeUnavailable {
		conditions = append(conditions, "i.available = 1")
	}

	if categoryId != nil {
		conditions = append(conditions, "i.category_id = ?")
		args = append(args, *categoryId)
	}

	if subCatId != nil {
		conditions = append(conditions, "i.sub_cat_id = ?")
		args = append(args, *subCatId)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	if sortAlpha {
		query += " ORDER BY i.name ASC"
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to select items: %w", err)
	}

	defer rows.Close()

	items := []models.Item{}
	for rows.Next() {
		var t models.Item
		var subCat sql.NullInt64
		var subCatName sql.NullString
		err := rows.Scan(
			&t.Id,
			&t.Name,
			&t.CategoryId,
			&t.CategoryName,
			&subCat,
			&subCatName,
			&t.Price,
			&t.Available,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}

		if subCat.Valid {
			id := int(subCat.Int64)
			t.SubCatId = &id
		}

		if subCatName.Valid {
			t.SubCatName = subCatName.String
		}

		items = append(items, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows.Close()

	for i, item := range items {
		variants, err := GetVariants(db, item.Id)
		if err != nil {
			return nil, fmt.Errorf("failed to get variants for item %d: %w", item.Id, err)
		}

		items[i].Variants = variants

		addons, err := GetResolvedAddons(db, item.Id, item.SubCatId)
		if err != nil {
			return nil, fmt.Errorf("failed to get resolved addons for item %d: %w", item.Id, err)
		}

		items[i].Addons = addons
	}

	return items, nil
}

func CreateItem(db *sql.DB, name string, categoryId int, subCatId *int, price int) (models.Item, error) {
	result, err := db.Exec(
		`INSERT INTO items (name, category_id, sub_cat_id, price, available)
		VALUES (?, ?, ?, ?, 1)`,
		name, categoryId, subCatId, price,
	)
	if err != nil {
		return models.Item{}, fmt.Errorf("failed to insert item: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Item{}, fmt.Errorf("failed to get inserted id: %w", err)
	}

	return models.Item{
		Id:         int(id),
		Name:       name,
		CategoryId: categoryId,
		SubCatId:   subCatId,
		Price:      price,
		Available:  true,
	}, nil
}

func UpdateItem(db *sql.DB, id int, name string, price int) error {
	result, err := db.Exec(
		`UPDATE items
		SET name = ?, price = ?
		WHERE id = ?`,
		name, price,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update item %d: %w", id, err)
	}

	return checkRowsAffected(result, "item", id)
}

func DeleteItem(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete item %d: %w", id, err)
	}

	return checkRowsAffected(result, "item", id)
}

func ToggleItemAvailable(db *sql.DB, id int) error {
	result, err := db.Exec(
		`UPDATE items
		SET available = NOT available
		WHERE id = ?`,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle item %d: %w", id, err)
	}

	return checkRowsAffected(result, "item", id)
}
