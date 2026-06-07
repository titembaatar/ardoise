package db

import (
	"database/sql"
	"fmt"

	"ardoise/internal/models"
)

func GetWaiters(db *sql.DB) ([]models.Waiter, error) {
	rows, err := db.Query("SELECT id, name, is_admin, sort_alpha FROM waiters")
	if err != nil {
		return nil, fmt.Errorf("failed to select waiters: %w", err)
	}
	defer rows.Close()

	waiters := []models.Waiter{}
	for rows.Next() {
		var t models.Waiter
		err := rows.Scan(&t.Id, &t.Name, &t.IsAdmin, &t.SortAlpha)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}

		waiters = append(waiters, t)
	}

	return waiters, rows.Err()
}

func GetWaiter(db *sql.DB, id int) (models.Waiter, error) {
	var w models.Waiter
	err := db.QueryRow(
		`SELECT id, name, is_admin, sort_alpha
		FROM waiters
		WHERE id = ?`,
		id,
	).Scan(&w.Id, &w.Name, &w.IsAdmin, &w.SortAlpha)
	if err == sql.ErrNoRows {
		return models.Waiter{}, fmt.Errorf("waiter %d not found", id)
	}

	if err != nil {
		return models.Waiter{}, fmt.Errorf("failed to fetch waiter: %w", err)
	}

	return w, nil
}

func CreateWaiter(db *sql.DB, name string, isAdmin bool) (models.Waiter, error) {
	result, err := db.Exec(
		`INSERT INTO waiters (name, is_admin)
		VALUES (?,?)`,
		name, isAdmin,
	)
	if err != nil {
		return models.Waiter{}, fmt.Errorf("failed to insert waiter: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Waiter{}, fmt.Errorf("failed to get inserted id: %w", err)
	}

	return models.Waiter{
		Id:      int(id),
		Name:    name,
		IsAdmin: isAdmin,
	}, nil
}

func UpdateWaiter(db *sql.DB, id int, name string) error {
	_, err := db.Exec(
		`UPDATE waiters
		SET name = ?
		WHERE id = ?`,
		name,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update waiter %d: %w", id, err)
	}

	return nil
}

func DeleteWaiter(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM waiters WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete waiter %d: %w", id, err)
	}

	return checkRowsAffected(result, "waiter", id)
}

func ToggleWaiterAdmin(db *sql.DB, id int) error {
	result, err := db.Exec(
		`UPDATE waiters
		SET is_admin = NOT is_admin
		WHERE id = ?`,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle waiter %d: %w", id, err)
	}

	return checkRowsAffected(result, "waiter", id)

}

func ToggleWaiterSortAlpha(db *sql.DB, id int) error {
	_, err := db.Exec(
		`UPDATE waiters
		SET sort_alpha = NOT sort_alpha
		WHERE id = ?`,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle sort_alpha for waiter %d: %w", id, err)
	}

	return nil
}
