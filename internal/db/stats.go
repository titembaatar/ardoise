package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"ardoise/internal/models"
)

func GetStats(db *sql.DB, from, to time.Time) (models.PeriodStats, error) {
	fromStr := from.Format("2006-01-02")
	toStr := to.Format("2006-01-02")
	slog.Debug("GetStats", "from", fromStr, "to", toStr)
	stats := models.PeriodStats{From: from, To: to}

	var err error
	stats.TotalRevenue, err = getTotalRevenue(db, fromStr, toStr)
	if err != nil {
		return models.PeriodStats{}, err
	}

	stats.CashRevenue, stats.CardRevenue, stats.UnknownRevenue, err = getRevenueByPaymentMethod(db, fromStr, toStr)
	if err != nil {
		return models.PeriodStats{}, err
	}

	stats.TabCount, err = getTabCount(db, fromStr, toStr)
	if err != nil {
		return models.PeriodStats{}, err
	}

	stats.ItemsSold, err = getItemsSold(db, fromStr, toStr)
	if err != nil {
		return models.PeriodStats{}, err
	}

	stats.TopByQty, err = getTopItems(db, fromStr, toStr, "qty")
	if err != nil {
		return models.PeriodStats{}, err
	}

	stats.TopByRevenue, err = getTopItems(db, fromStr, toStr, "rev")
	if err != nil {
		return models.PeriodStats{}, err
	}

	stats.ByCategory, err = getRevenueByCategory(db, fromStr, toStr)
	if err != nil {
		return models.PeriodStats{}, err
	}

	stats.AllItems, err = getAllItems(db, fromStr, toStr)
	if err != nil {
		return models.PeriodStats{}, err
	}

	return stats, nil
}

func getTotalRevenue(db *sql.DB, from, to string) (int, error) {
	var total int
	err := db.QueryRow(
		`SELECT COALESCE(SUM(r.sub_total), 0)
		FROM rounds r
		JOIN tabs t ON t.id = r.tab_id
		WHERE t.status = 'paid'
		AND r.status = 'paid'
		AND substr(t.closed_at, 1, 10) >= ?
		AND substr(t.closed_at, 1, 10) <= ?`,
		from, to,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get total revenue: %w", err)
	}

	return total, nil
}

func getRevenueByPaymentMethod(db *sql.DB, from, to string) (int, int, int, error) {
	rows, err := db.Query(
		`SELECT COALESCE(r.payment_method, ''), COALESCE(SUM(r.sub_total), 0)
		FROM rounds r
		JOIN tabs t ON t.id = r.tab_id
		WHERE t.status = 'paid'
		AND r.status = 'paid'
		AND substr(t.closed_at, 1, 10) >= ?
		AND substr(t.closed_at, 1, 10) <= ?
		GROUP BY r.payment_method`,
		from, to,
	)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to get revenue by payment method: %w", err)
	}
	defer rows.Close()

	var cashTotal, cardTotal, unknownTotal int
	for rows.Next() {
		var method string
		var total int
		if err := rows.Scan(&method, &total); err != nil {
			return 0, 0, 0, fmt.Errorf("failed to scan payment method stat: %w", err)
		}

		switch method {
		case "cash":
			cashTotal = total
		case "card":
			cardTotal = total
		default:
			unknownTotal = total
		}
	}

	return cashTotal, cardTotal, unknownTotal, rows.Err()
}

func getTabCount(db *sql.DB, from, to string) (int, error) {
	var count int
	err := db.QueryRow(
		`SELECT COUNT(DISTINCT t.id)
		FROM tabs t
		WHERE t.status = 'paid'
		AND substr(t.closed_at, 1, 10) >= ?
		AND substr(t.closed_at, 1, 10) <= ?`,
		from, to,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get round count: %w", err)
	}
	return count, nil
}

func getItemsSold(db *sql.DB, from, to string) (int, error) {
	var count int
	err := db.QueryRow(
		`SELECT COALESCE(SUM(ri.quantity), 0)
		FROM round_items ri
		JOIN rounds r ON r.id = ri.round_id
		JOIN tabs t ON t.id = r.tab_id
		WHERE t.status = 'paid'
		AND substr(t.closed_at, 1, 10) >= ?
		AND substr(t.closed_at, 1, 10) <= ?`,
		from, to,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get items sold: %w", err)
	}
	return count, nil
}

func getTopItems(db *sql.DB, from, to string, orderBy string) ([]models.ItemStat, error) {
	order := "SUM(ri.quantity)"
	if orderBy == "rev" {
		order = "SUM(ri.line_total)"
	}

	rows, err := db.Query(
		fmt.Sprintf(
			`SELECT COALESCE(i.name, ri.item_name), SUM(ri.quantity) as qty, SUM(ri.line_total) as rev
			FROM round_items ri
			JOIN rounds r ON r.id = ri.round_id
			JOIN tabs t ON t.id = r.tab_id
			LEFT JOIN items i ON i.id = ri.item_id
			WHERE t.status = 'paid'
			AND substr(t.closed_at, 1, 10) >= ?
			AND substr(t.closed_at, 1, 10) <= ?
			GROUP BY ri.item_id
			ORDER BY %s DESC
			LIMIT 3`,
			order,
		),
		from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get top items by %s: %w", orderBy, err)
	}
	defer rows.Close()

	var items []models.ItemStat
	for rows.Next() {
		var s models.ItemStat
		if err := rows.Scan(&s.Name, &s.Quantity, &s.Revenue); err != nil {
			return nil, fmt.Errorf("failed to scan item stat: %w", err)
		}

		items = append(items, s)
	}

	return items, rows.Err()
}

func getAllItems(db *sql.DB, from, to string) ([]models.ItemStat, error) {
	rows, err := db.Query(
		`SELECT
		ri.item_name || CASE WHEN ri.variant_name != '' THEN ' ' || ri.variant_name ELSE '' END,
		SUM(ri.quantity) as qty,
		SUM(ri.line_total) as rev
		FROM round_items ri
		JOIN rounds r ON r.id = ri.round_id
		JOIN tabs t ON t.id = r.tab_id
		WHERE t.status = 'paid'
		AND substr(t.closed_at, 1, 10) >= ?
		AND substr(t.closed_at, 1, 10) <= ?
		GROUP BY ri.item_name, ri.variant_name
		ORDER BY SUM(ri.line_total) DESC`,
		from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get all items: %w", err)
	}
	defer rows.Close()

	var items []models.ItemStat
	for rows.Next() {
		var s models.ItemStat
		if err := rows.Scan(&s.Name, &s.Quantity, &s.Revenue); err != nil {
			return nil, fmt.Errorf("failed to scan item stat: %w", err)
		}

		items = append(items, s)
	}

	return items, rows.Err()
}

func getRevenueByCategory(db *sql.DB, from, to string) ([]models.CategoryStat, error) {
	rows, err := db.Query(
		`SELECT c.name, SUM(ri.line_total) as rev, SUM(ri.quantity) as qty
		FROM round_items ri
		JOIN rounds r ON r.id = ri.round_id
		JOIN tabs t ON t.id = r.tab_id
		JOIN items i ON i.id = ri.item_id
		JOIN categories c ON c.id = i.category_id
		WHERE t.status = 'paid'
		AND substr(t.closed_at, 1, 10) >= ?
		AND substr(t.closed_at, 1, 10) <= ?
		GROUP BY c.name
		ORDER BY rev DESC`,
		from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue by category: %w", err)
	}
	defer rows.Close()

	var cats []models.CategoryStat
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Name, &s.Revenue, &s.Quantity); err != nil {
			return nil, fmt.Errorf("failed to scan category stat: %w", err)
		}

		cats = append(cats, s)
	}

	return cats, rows.Err()
}
