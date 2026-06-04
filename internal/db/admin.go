package db

import (
	"database/sql"
	"fmt"
)

func ToggleItemAvailable(db *sql.DB, id int) error {
	result, err := db.Exec(
		"UPDATE items SET available = NOT available WHERE id = ?",
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle item %d: %w", id, err)
	}

	return checkRowsAffected(result, "item", id)
}

func ToggleWaiterAdmin(db *sql.DB, id int) error {
	result, err := db.Exec(
		"UPDATE waiters SET is_admin = NOT is_admin WHERE id = ?",
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle waiter %d: %w", id, err)
	}

	return checkRowsAffected(result, "waiter", id)
}

func DeleteItem(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete item %d: %w", id, err)
	}

	return checkRowsAffected(result, "item", id)
}

func DeleteWaiter(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM waiters WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete waiter %d: %w", id, err)
	}

	return checkRowsAffected(result, "waiter", id)
}

func DeleteCategory(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM categories WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete category %d: %w", id, err)
	}

	return checkRowsAffected(result, "category", id)
}

func DeleteSubCategory(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM sub_categories WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete subcategory %d: %w", id, err)
	}
	return checkRowsAffected(result, "subcategory", id)
}

func UpdateItem(db *sql.DB, id int, name string, price int) error {
    result, err := db.Exec(
        "UPDATE items SET name = ?, price = ? WHERE id = ?",
        name, price, id,
    )
    if err != nil {
        return fmt.Errorf("failed to update item %d: %w", id, err)
    }

    return checkRowsAffected(result, "item", id)
}
