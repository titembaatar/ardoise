package db

import (
	"database/sql"
	"fmt"
)

func checkRowsAffected(result sql.Result, entity string, id int) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%s %d not found", entity, id)
	}
	return nil
}

func findOrCreateCategory(db *sql.DB, name string) (int, error) {
	var id int
	err := db.QueryRow("SELECT id FROM categories WHERE name = ?", name).Scan(&id)
	if err == nil {
		return id, nil
	}

	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("failed to query category: %w", err)
	}

	result, err := db.Exec("INSERT INTO categories (name) VALUES (?)", name)
	if err != nil {
		return 0, fmt.Errorf("failed to insert category: %w", err)
	}

	insertId, _ := result.LastInsertId()
	return int(insertId), nil
}

func findOrCreateSubCategory(db *sql.DB, categoryId int, name string) (int, error) {
	var id int
	err := db.QueryRow(
		"SELECT id FROM sub_categories WHERE category_id = ? AND name = ?",
		categoryId, name,
	).Scan(&id)
	if err == nil {
		return id, nil
	}

	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("failed to query sub category: %w", err)
	}

	result, err := db.Exec(
		"INSERT INTO sub_categories (category_id, name) VALUES (?, ?)",
		categoryId, name,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert sub category: %w", err)
	}

	insertId, _ := result.LastInsertId()
	return int(insertId), nil
}

func scanNullInt(n sql.NullInt64) *int {
    if !n.Valid { return nil }
    v := int(n.Int64)
    return &v
}

func scanNullString(n sql.NullString) *string {
    if !n.Valid { return nil }
    return &n.String
}
