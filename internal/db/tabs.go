package db

import (
	"database/sql"
	"fmt"

	"ardoise/internal/models"
)

func GetActiveTabs(db *sql.DB) ([]models.Tab, error) {
	rows, err := db.Query("SELECT id, display_id, name, waiter_id, opened_at, total FROM tabs WHERE status = 'active'")
	if err != nil {
		return nil, fmt.Errorf("failed to select active tabs: %w", err)
	}
	defer rows.Close()

	tabs := []models.Tab{}
	for rows.Next() {
		var t models.Tab
		err := rows.Scan(&t.Id, &t.DisplayId, &t.Name, &t.WaiterId, &t.OpenedAt, &t.Total)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}
		tabs = append(tabs, t)
	}
	return tabs, rows.Err()
}

