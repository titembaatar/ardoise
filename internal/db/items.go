package db

import (
	"database/sql"
	"fmt"
	"strings"

	"ardoise/internal/models"
)

func GetCategories(db *sql.DB) ([]models.Category, error) {
	rows, err := db.Query("SELECT id, name FROM categories")
	if err != nil {
		return nil, fmt.Errorf("failed to select categories: %w", err)
	}
	defer rows.Close()

	categories := []models.Category{}
	for rows.Next() {
		var t models.Category
		err := rows.Scan(&t.Id, &t.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}
		categories = append(categories, t)
	}
	return categories, rows.Err()
}

func GetSubCategories(db *sql.DB, categoryId int) ([]models.SubCategory, error) {
	rows, err := db.Query(
		"SELECT id, category_id, name FROM sub_categories WHERE category_id = ?",
		categoryId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to select categories: %w", err)
	}
	defer rows.Close()

	subCategories := []models.SubCategory{}
	for rows.Next() {
		var t models.SubCategory
		err := rows.Scan(&t.Id, &t.CategoryId, &t.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}
		subCategories = append(subCategories, t)
	}
	return subCategories, rows.Err()
}

func GetAllSubCategories(db *sql.DB) ([]models.SubCategory, error) {
	rows, err := db.Query("SELECT id, category_id, name FROM sub_categories ORDER BY category_id")
	if err != nil {
		return nil, fmt.Errorf("failed to select sub categories: %w", err)
	}

	defer rows.Close()

	subCategories := []models.SubCategory{}
	for rows.Next() {
		var t models.SubCategory
		if err := rows.Scan(&t.Id, &t.CategoryId, &t.Name); err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}

		subCategories = append(subCategories, t)
	}
	return subCategories, rows.Err()
}

func GetItems(db *sql.DB, categoryId *int, subCatId *int, includeUnavailable bool) ([]models.Item, error) {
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
	return items, rows.Err()
}

func CreateCategory(db *sql.DB, name string) (models.Category, error) {
	result, err := db.Exec("INSERT INTO categories (name) VALUES (?)", name)
	if err != nil {
		return models.Category{}, fmt.Errorf("failed to insert category: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Category{}, fmt.Errorf("failed to get inserted id: %w", err)
	}

	return models.Category{
		Id:   int(id),
		Name: name,
	}, nil
}

func CreateSubCategory(db *sql.DB, categoryId int, name string) (models.SubCategory, error) {
	result, err := db.Exec(
		"INSERT INTO sub_categories (category_id, name) VALUES (?, ?)",
		categoryId, name,
	)
	if err != nil {
		return models.SubCategory{}, fmt.Errorf("failed to insert sub category: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.SubCategory{}, fmt.Errorf("failed to get inserted id: %w", err)
	}

	return models.SubCategory{
		Id:         int(id),
		CategoryId: categoryId,
		Name:       name,
	}, nil
}

func CreateItem(db *sql.DB, name string, categoryId int, subCatId *int, price int) (models.Item, error) {
	result, err := db.Exec(
		"INSERT INTO items (name, category_id, sub_cat_id, price, available) VALUES (?, ?, ?, ?, 1)",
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
