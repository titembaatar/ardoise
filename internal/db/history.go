package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"ardoise/internal/models"
)

func GetClosedTabs(db *sql.DB, date time.Time) ([]models.Tab, error) {
	dateStr := date.Format("2006-01-02")

	slog.Debug("GetClosedTabs", "date", dateStr)

	rows, err := db.Query(
		`SELECT id, display_id, name, waiter_id, status, opened_at, closed_at, total
		FROM tabs
		WHERE status = 'paid'
		AND substr(closed_at, 1, 10) = ?
		ORDER BY closed_at DESC`,
		dateStr,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to select closed tabs: %w", err)
	}
	defer rows.Close()

	tabs := []models.Tab{}
	for rows.Next() {
		var t models.Tab
		err := rows.Scan(&t.Id, &t.DisplayId, &t.Name, &t.WaiterId, &t.Status, &t.OpenedAt, &t.ClosedAt, &t.Total)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tab: %w", err)
		}

		tabs = append(tabs, t)
	}

	return tabs, rows.Err()
}
