package db

import (
	"database/sql"
	"fmt"
	"time"

	"ardoise/internal/models"
)

func GetTab(db *sql.DB, tabId int) (models.Tab, error) {
	var t models.Tab
	var tabPaymentMethod sql.NullString
	err := db.QueryRow(
		`SELECT id, display_id, name, waiter_id, status, opened_at, closed_at, total, payment_method
		FROM tabs
		WHERE id = ?`,
		tabId,
	).Scan(
		&t.Id, &t.DisplayId, &t.Name, &t.WaiterId, &t.Status, &t.OpenedAt,
		&t.ClosedAt, &t.Total, &tabPaymentMethod,
	)
	if tabPaymentMethod.Valid {
		t.PaymentMethod = tabPaymentMethod.String
	}
	if err == sql.ErrNoRows {
		return models.Tab{}, fmt.Errorf("tab %d not found", tabId)
	}

	if err != nil {
		return models.Tab{}, fmt.Errorf("failed to fetch tab: %w", err)
	}

	rows, err := db.Query(
		`SELECT id, round_num, waiter_id, status, created_at, sub_total, payment_method
		FROM rounds
		WHERE tab_id = ?
		ORDER BY round_num`,
		tabId,
	)
	if err != nil {
		return models.Tab{}, fmt.Errorf("failed to fetch rounds: %w", err)
	}
	defer rows.Close()

	t.Rounds = []models.Round{}
	for rows.Next() {
		var r models.Round
		var roundPaymentMethod sql.NullString
		r.TabId = tabId
		if err := rows.Scan(
			&r.Id, &r.RoundNum, &r.WaiterId, &r.Status, &r.CreatedAt,
			&r.SubTotal, &roundPaymentMethod,
		); err != nil {
			return models.Tab{}, fmt.Errorf("failed to scan round: %w", err)
		}
		if roundPaymentMethod.Valid {
			r.PaymentMethod = roundPaymentMethod.String
		}

		itemRows, err := db.Query(
			`SELECT id, item_id, item_name, variant_id, variant_name, price, quantity, line_total, note
			FROM round_items
			WHERE round_id = ?`,
			r.Id,
		)
		if err != nil {
			return models.Tab{}, fmt.Errorf("failed to fetch round items: %w", err)
		}

		r.Items = []models.RoundItem{}
		for itemRows.Next() {
			var item models.RoundItem
			var variantId sql.NullInt64
			var note sql.NullString
			item.RoundId = r.Id
			err := itemRows.Scan(
				&item.Id, &item.ItemId, &item.ItemName,
				&variantId, &item.VariantName,
				&item.Price, &item.Quantity, &item.LineTotal,
				&note,
			)
			if err != nil {
				itemRows.Close()
				return models.Tab{}, fmt.Errorf("failed to scan round item: %w", err)
			}

			item.VariantId = scanNullInt(variantId)
			if n := scanNullString(note); n != nil {
				item.Note = *n
			}

			addonRows, err := db.Query(
				`SELECT id, round_item_id, addon_name, quantity
				FROM round_item_addons
				WHERE round_item_id = ?`,
				item.Id,
			)
			if err != nil {
				itemRows.Close()
				return models.Tab{}, fmt.Errorf("failed to fetch addons for round item %d: %w", item.Id, err)
			}

			item.Addons = []models.RoundItemAddon{}
			for addonRows.Next() {
				var a models.RoundItemAddon
				if err := addonRows.Scan(&a.Id, &a.RoundItemId, &a.AddonName, &a.Quantity); err != nil {
					addonRows.Close()
					itemRows.Close()
					return models.Tab{}, fmt.Errorf("failed to scan round item addon: %w", err)
				}

				item.Addons = append(item.Addons, a)
			}

			addonRows.Close()
			r.Items = append(r.Items, item)
		}

		itemRows.Close()
		t.Rounds = append(t.Rounds, r)
	}

	return t, rows.Err()
}

func CreateTab(db *sql.DB, name string, waiterId int) (models.Tab, error) {
	now := time.Now()
	datePrefix := now.Format("060102")

	var count int
	err := db.QueryRow(
		`SELECT COUNT(*) FROM tabs
		WHERE display_id LIKE ?`,
		datePrefix+"%",
	).Scan(&count)
	if err != nil {
		return models.Tab{}, fmt.Errorf("failed to count today's tabs: %w", err)
	}

	displayId := fmt.Sprintf("%s-%03d", datePrefix, count+1)
	if name == "" {
		name = displayId
	}

	result, err := db.Exec(
		`INSERT INTO tabs (display_id, name, waiter_id, status, opened_at, total)
		VALUES (?, ?, ?, 'active', ?, 0)`,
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

func UpdateTab(db *sql.DB, tabId int, name string) error {
	result, err := db.Exec(
		`UPDATE tabs
		SET name = ?
		WHERE id = ? AND status = 'active'`,
		name, tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to rename tab %d: %w", tabId, err)
	}

	return checkRowsAffected(result, "tab", tabId)
}

func CloseTab(db *sql.DB, tabId int, paymentMethod string) error {
	now := time.Now()
	_, err := db.Exec(
		`UPDATE rounds SET status = 'paid', closed_at = ?, payment_method = ?
		WHERE tab_id = ? AND status = 'active'`,
		now, paymentMethod,
		tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to update status of tab %d rounds: %w", tabId, err)
	}

	result, err := db.Exec(
		`UPDATE tabs SET status = 'paid', closed_at = ?, payment_method = ?
		WHERE id = ? AND status = 'active'`,
		now, paymentMethod,
		tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to close tab %d: %w", tabId, err)
	}

	return checkRowsAffected(result, "tab", tabId)
}

func DeleteTab(db *sql.DB, tabId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var status string
	err = tx.QueryRow(`SELECT status FROM tabs WHERE id = ?`, tabId).Scan(&status)
	if err == sql.ErrNoRows {
		return fmt.Errorf("tab %d not found", tabId)
	}

	if err != nil {
		return fmt.Errorf("failed to fetch tab: %w", err)
	}

	if status != "paid" {
		return fmt.Errorf("tab %d is not closed", tabId)
	}

	_, err = tx.Exec(
		`DELETE FROM round_item_addons
		WHERE round_item_id IN (
			SELECT ri.id FROM round_items ri
			JOIN rounds r ON r.id = ri.round_id
			WHERE r.tab_id = ?
		)`,
		tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to delete round item addons: %w", err)
	}

	_, err = tx.Exec(
		`DELETE FROM round_items
		WHERE round_id IN (SELECT id FROM rounds WHERE tab_id = ?)`,
		tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to delete round items: %w", err)
	}

	_, err = tx.Exec("DELETE FROM rounds WHERE tab_id = ?", tabId)
	if err != nil {
		return fmt.Errorf("failed to delete rounds: %w", err)
	}

	_, err = tx.Exec("DELETE FROM tabs WHERE id = ?", tabId)
	if err != nil {
		return fmt.Errorf("failed to delete tab: %w", err)
	}

	return tx.Commit()
}

func GetActiveTabs(db *sql.DB) ([]models.Tab, error) {
	rows, err := db.Query(
		`SELECT id, display_id, name, waiter_id, status, opened_at, total
		FROM tabs
		WHERE status = 'active'`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to select active tabs: %w", err)
	}
	defer rows.Close()

	tabs := []models.Tab{}
	for rows.Next() {
		var t models.Tab
		if err := rows.Scan(&t.Id, &t.DisplayId, &t.Name, &t.WaiterId, &t.Status, &t.OpenedAt, &t.Total); err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}

		tabs = append(tabs, t)
	}

	return tabs, rows.Err()
}
