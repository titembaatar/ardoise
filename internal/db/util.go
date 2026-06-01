package db

import (
	"database/sql"
	"fmt"
)

func checkRowsAffected(result sql.Result, entity string, id int) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%s %d not found", entity, id)
	}
	return nil
}
