package db

import (
	"database/sql"
	"fmt"
	"time"

	"ardoise/internal/auth"
)

const sessionDuration = 30 * 24 * time.Hour

func CreateSession(db *sql.DB, waiterId int) (string, error) {
	token, err := auth.GenerateSessionToken()
	if err != nil {
		return "", err
	}

	_, err = db.Exec(
		`INSERT INTO sessions (token, waiter_id, expires_at) VALUES (?, ?, ?)`,
		token, waiterId, time.Now().Add(sessionDuration),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	return token, nil
}

func GetSessionWaiterId(db *sql.DB, token string) (int, bool, error) {
	if token == "" {
		return 0, false, nil
	}

	var waiterId int
	var expiresAt time.Time
	err := db.QueryRow(
		`SELECT waiter_id, expires_at FROM sessions WHERE token = ?`, token,
	).Scan(&waiterId, &expiresAt)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}

	if err != nil {
		return 0, false, fmt.Errorf("failed to fetch session: %w", err)
	}

	if time.Now().After(expiresAt) {
		_ = DeleteSession(db, token)
		return 0, false, nil
	}

	return waiterId, true, nil
}

func DeleteSession(db *sql.DB, token string) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}

func DeleteWaiterSessions(db *sql.DB, waiterId int) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE waiter_id = ?`, waiterId)
	if err != nil {
		return fmt.Errorf("failed to delete sessions for waiter %d: %w", waiterId, err)
	}

	return nil
}
