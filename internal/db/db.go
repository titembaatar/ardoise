package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func Open(filepath string) (*sql.DB, error) {
	pragmaPairs := []string{
		"_pragma=foreign_keys(1)",
		"_pragma=journal_mode(WAL)",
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

	return db, nil
}
