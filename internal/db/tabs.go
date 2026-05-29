package db

import (
	"database/sql"
	"fmt"
	"time"

	"ardoise/internal/models"
)

func GetActiveTabs(db *sql.DB) ([]models.Tab, error) {
	rows, err := db.Query("SELECT id, display_id, name, waiter_id, status, opened_at, total FROM tabs WHERE status = 'active'")
	if err != nil {
		return nil, fmt.Errorf("failed to select active tabs: %w", err)
	}
	defer rows.Close()

	tabs := []models.Tab{}
	for rows.Next() {
		var t models.Tab
		err := rows.Scan(&t.Id, &t.DisplayId, &t.Name, &t.WaiterId, &t.Status, &t.OpenedAt, &t.Total)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}
		tabs = append(tabs, t)
	}
	return tabs, rows.Err()
}

func CreateTab(db *sql.DB, name string, waiterId int) (models.Tab, error) {
    now := time.Now()
    datePrefix := now.Format("060102")

    var count int
    err := db.QueryRow(
        "SELECT COUNT(*) FROM tabs WHERE display_id LIKE ?",
        datePrefix+"%",
    ).Scan(&count)
    if err != nil {
        return models.Tab{}, fmt.Errorf("failed to count today's tabs: %w", err)
    }

    displayId := fmt.Sprintf("%s-%03d", datePrefix, count+1)

    result, err := db.Exec(
        "INSERT INTO tabs (display_id, name, waiter_id, status, opened_at, total) VALUES (?, ?, ?, 'active', ?, 0)",
        displayId, name, waiterId, now,
    )
    if err != nil {
        return models.Tab{}, fmt.Errorf("failed to insert tab: %w", err)
    }

    id, err := result.LastInsertId()
    if err != nil {
        return models.Tab{}, fmt.Errorf("failed to get inserted id: %w", err)
    }

    return models.Tab{
        Id:        int(id),
        DisplayId: displayId,
        Name:      name,
        WaiterId:  waiterId,
        Status:    "active",
        OpenedAt:  now,
        Total:     0,
    }, nil
}

func CloseTab(db *sql.DB, tabId int) error {
	now := time.Now()
	result, err := db.Exec(
		"UPDATE tabs SET status = 'paid', closed_at = ? WHERE id = ? AND status = 'active'",
		now, tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to close tab %d: %w", tabId, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("tab %d not found or already closed", tabId)
	}

	return nil
}

