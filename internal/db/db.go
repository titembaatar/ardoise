package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func Open(filepath string) (*sql.DB, error) {
	pragmaPairs := []string{
		"_pragma=foreign_keys(1)",
		"_pragma=journal_mode(WAL)",
		"_pragma=busy_timeout(5000)",
	}

	queryString := "?" + strings.Join(pragmaPairs, "&")
	sqlURI := fmt.Sprintf("%s%s", filepath, queryString)

	db, err := sql.Open("sqlite", sqlURI)
	if err != nil {
		return nil, fmt.Errorf("failed to open sql database: %w", err)
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run sql schema: %w", err)
	}

	if err := runMigrations(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	if err := backfillWaiterPins(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to backfill waiter pins: %w", err)
	}

	return db, nil
}

func columnExists(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return false, err
		}

		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

func runMigrations(db *sql.DB) error {
	migrations := []struct {
		table  string
		column string
		sql    string
	}{
		{
			table:  "round_items",
			column: "variant_id",
			sql:    "ALTER TABLE round_items ADD COLUMN variant_id INTEGER REFERENCES item_variants(id)",
		},
		{
			table:  "round_items",
			column: "variant_name",
			sql:    "ALTER TABLE round_items ADD COLUMN variant_name TEXT NOT NULL DEFAULT ''",
		},
		{
			table:  "waiters",
			column: "sort_alpha",
			sql:    "ALTER TABLE waiters ADD COLUMN sort_alpha INTEGER NOT NULL DEFAULT 1",
		},
		{
			table:  "round_items",
			column: "note",
			sql:    "ALTER TABLE round_items ADD COLUMN note TEXT",
		},
		{
			table:  "item_variants",
			column: "price_mod",
			sql:    "ALTER TABLE item_variants ADD COLUMN price_mod TEXT NULL",
		},
		{
			table:  "variant_group_items",
			column: "is_default",
			sql:    "ALTER TABLE variant_group_items ADD COLUMN is_default INTEGER NOT NULL DEFAULT 0",
		},
		{
			table:  "tabs",
			column: "payment_method",
			sql:    "ALTER TABLE tabs ADD COLUMN payment_method TEXT NULL",
		},
		{
			table:  "rounds",
			column: "payment_method",
			sql:    "ALTER TABLE rounds ADD COLUMN payment_method TEXT NULL",
		},
		{
			table:  "waiters",
			column: "pin_hash",
			sql:    "ALTER TABLE waiters ADD COLUMN pin_hash TEXT",
		},
		{
			table:  "waiters",
			column: "must_change_pin",
			sql:    "ALTER TABLE waiters ADD COLUMN must_change_pin INTEGER NOT NULL DEFAULT 1",
		},
		{
			table:  "waiters",
			column: "failed_attempts",
			sql:    "ALTER TABLE waiters ADD COLUMN failed_attempts INTEGER NOT NULL DEFAULT 0",
		},
		{
			table:  "waiters",
			column: "locked_until",
			sql:    "ALTER TABLE waiters ADD COLUMN locked_until DATETIME NULL",
		},
		{
			table:  "rounds",
			column: "client_id",
			sql:    "ALTER TABLE rounds ADD COLUMN client_id TEXT NULL",
		},
		{
			table:  "waiters",
			column: "theme",
			sql:    "ALTER TABLE waiters ADD COLUMN theme TEXT NOT NULL DEFAULT 'ardoise'",
		},
		{
			table:  "waiters",
			column: "accent",
			sql:    "ALTER TABLE waiters ADD COLUMN accent TEXT NOT NULL DEFAULT 'yellow'",
		},
		{
			table:  "waiters",
			column: "light_mode",
			sql:    "ALTER TABLE waiters ADD COLUMN light_mode INTEGER NOT NULL DEFAULT 0",
		},
	}

	for _, m := range migrations {
		exists, err := columnExists(db, m.table, m.column)
		if err != nil {
			return fmt.Errorf("failed to check column %s.%s: %w", m.table, m.column, err)
		}

		if !exists {
			if _, err := db.Exec(m.sql); err != nil {
				return fmt.Errorf("failed to add column %s.%s: %w", m.table, m.column, err)
			}

			slog.Info("migration applied", "table", m.table, "column", m.column)
		}
	}

	if _, err := db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_rounds_client_id
		ON rounds(client_id)
		WHERE client_id IS NOT NULL
	`); err != nil {
		return fmt.Errorf("failed to create idx_rounds_client_id: %w", err)
	}

	return nil
}

func backfillWaiterPins(db *sql.DB) error {
	rows, err := db.Query(`SELECT id, name FROM waiters WHERE pin_hash IS NULL OR pin_hash = ''`)
	if err != nil {
		return fmt.Errorf("failed to find waiters without a pin: %w", err)
	}

	type pendingWaiter struct {
		id   int
		name string
	}
	var pending []pendingWaiter
	for rows.Next() {
		var p pendingWaiter
		if err := rows.Scan(&p.id, &p.name); err != nil {
			rows.Close()
			return fmt.Errorf("failed to scan waiter: %w", err)
		}

		pending = append(pending, p)
	}

	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, p := range pending {
		pin, err := ResetWaiterPin(db, p.id)
		if err != nil {
			return fmt.Errorf("failed to generate pin for waiter %d: %w", p.id, err)
		}

		slog.Warn("Generated PIN for waiter. Note this down, it will not be shown again",
			"waiter", p.name, "pin", pin)
	}

	return nil
}
