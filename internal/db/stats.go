package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

type ItemStat struct {
	Name     string
	Quantity int
	Revenue  int
}

type CategoryStat struct {
	Name    string
	Revenue int
}

type PeriodStats struct {
	From         time.Time
	To           time.Time
	TotalRevenue int
	TopByQty     []ItemStat
	TopByRevenue []ItemStat
	ByCategory   []CategoryStat
}

func GetStats(db *sql.DB, from, to time.Time) (PeriodStats, error) {
	fromStr := from.Format("2006-01-02")
	toStr := to.Format("2006-01-02")

	slog.Debug("GetStats", "from", fromStr, "to", toStr)

	stats := PeriodStats{From: from, To: to}
	var err error

	stats.TotalRevenue, err = getTotalRevenue(db, fromStr, toStr)
	if err != nil {
		return PeriodStats{}, err
	}

	stats.TopByQty, err = getTopItems(db, fromStr, toStr, "qty")
	if err != nil {
		return PeriodStats{}, err
	}

	stats.TopByRevenue, err = getTopItems(db, fromStr, toStr, "rev")
	if err != nil {
		return PeriodStats{}, err
	}

	stats.ByCategory, err = getRevenueByCategory(db, fromStr, toStr)
	if err != nil {
		return PeriodStats{}, err
	}

	return stats, nil
}

func getTotalRevenue(db *sql.DB, from, to string) (int, error) {
	var total int
	err := db.QueryRow(
		`SELECT COALESCE(SUM(total), 0)
		FROM tabs
		WHERE status = 'paid'
		AND substr(closed_at, 1, 10) >= ?
		AND substr(closed_at, 1, 10) <= ?`,
		from, to,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get total revenue: %w", err)
	}
	return total, nil
}

func getTopItems(db *sql.DB, from, to string, orderBy string) ([]ItemStat, error) {
	order := "SUM(ri.quantity)"
	if orderBy == "rev" {
		order = "SUM(ri.line_total)"
	}

	rows, err := db.Query(fmt.Sprintf(
		`SELECT ri.item_name, SUM(ri.quantity) as qty, SUM(ri.line_total) as rev
		FROM round_items ri
		JOIN rounds r ON r.id = ri.round_id
		JOIN tabs t ON t.id = r.tab_id
		WHERE t.status = 'paid'
		AND substr(t.closed_at, 1, 10) >= ?
		AND substr(t.closed_at, 1, 10) <= ?
		GROUP BY ri.item_name
		ORDER BY %s DESC
		LIMIT 3`, order),
		from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get top items by %s: %w", orderBy, err)
	}
	defer rows.Close()

	var items []ItemStat
	for rows.Next() {
		var s ItemStat
		if err := rows.Scan(&s.Name, &s.Quantity, &s.Revenue); err != nil {
			return nil, fmt.Errorf("failed to scan item stat: %w", err)
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func getRevenueByCategory(db *sql.DB, from, to string) ([]CategoryStat, error) {
	rows, err := db.Query(
		`SELECT c.name, SUM(ri.line_total) as rev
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

	var cats []CategoryStat
	for rows.Next() {
		var s CategoryStat
		if err := rows.Scan(&s.Name, &s.Revenue); err != nil {
			return nil, fmt.Errorf("failed to scan category stat: %w", err)
		}
		cats = append(cats, s)
	}
	return cats, rows.Err()
}
