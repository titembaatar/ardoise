package db

import (
	"database/sql"
	"fmt"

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

func UpdateCategory(db *sql.DB, id int, name string) error {
	_, err := db.Exec("UPDATE categories SET name = ? WHERE id = ?", name, id)
	if err != nil {
		return fmt.Errorf("failed to update category %d: %w", id, err)
	}

	return nil
}

func DeleteCategory(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM categories WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete category %d: %w", id, err)
	}

	return checkRowsAffected(result, "category", id)
}

func GetSubCategories(db *sql.DB, categoryId int) ([]models.SubCategory, error) {
	rows, err := db.Query(
		`SELECT id, category_id, name
		FROM sub_categories
		WHERE category_id = ?`,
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
	rows, err := db.Query(
		`SELECT id, category_id, name
		FROM sub_categories
		ORDER BY category_id`,
	)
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

func CreateSubCategory(db *sql.DB, categoryId int, name string) (models.SubCategory, error) {
	result, err := db.Exec(
		`INSERT INTO sub_categories (category_id, name)
		VALUES (?, ?)`,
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

func UpdateSubCategory(db *sql.DB, catId int, subCatId int, name string) error {
	result, err := db.Exec(`UPDATE sub_categories
		SET name = ?
		WHERE category_id = ? AND id = ?`,
		name, catId, subCatId,
	)
	if err != nil {
		return fmt.Errorf("failed to update subcategory %d: %w", subCatId, err)
	}

	return checkRowsAffected(result, "subcategory", subCatId)
}

func DeleteSubCategory(db *sql.DB, catId int, subCatId int) error {
	result, err := db.Exec(`DELETE FROM sub_categories
		WHERE category_id = ? AND id = ?`,
		catId, subCatId,
	)
	if err != nil {
		return fmt.Errorf("failed to delete subcategory %d: %w", subCatId, err)
	}

	return checkRowsAffected(result, "subcategory", subCatId)
}
