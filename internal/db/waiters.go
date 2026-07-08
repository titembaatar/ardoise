package db

import (
	"database/sql"
	"fmt"
	"time"

	"ardoise/internal/auth"
	"ardoise/internal/models"
)

func GetWaiters(db *sql.DB) ([]models.Waiter, error) {
	rows, err := db.Query("SELECT id, name, is_admin, sort_alpha, must_change_pin, theme, accent, light_mode FROM waiters")
	if err != nil {
		return nil, fmt.Errorf("failed to select waiters: %w", err)
	}
	defer rows.Close()

	waiters := []models.Waiter{}
	for rows.Next() {
		var t models.Waiter
		err := rows.Scan(&t.Id, &t.Name, &t.IsAdmin, &t.SortAlpha, &t.MustChangePin, &t.Theme, &t.Accent, &t.LightMode)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}

		waiters = append(waiters, t)
	}

	return waiters, rows.Err()
}

func GetWaiter(db *sql.DB, id int) (models.Waiter, error) {
	var w models.Waiter
	err := db.QueryRow(
		`SELECT id, name, is_admin, sort_alpha, must_change_pin, theme, accent, light_mode
		FROM waiters
		WHERE id = ?`,
		id,
	).Scan(&w.Id, &w.Name, &w.IsAdmin, &w.SortAlpha, &w.MustChangePin, &w.Theme, &w.Accent, &w.LightMode)
	if err == sql.ErrNoRows {
		return models.Waiter{}, fmt.Errorf("waiter %d not found", id)
	}

	if err != nil {
		return models.Waiter{}, fmt.Errorf("failed to fetch waiter: %w", err)
	}

	return w, nil
}

func CreateWaiter(db *sql.DB, name string, isAdmin bool) (models.Waiter, string, error) {
	pin, err := auth.GeneratePin()
	if err != nil {
		return models.Waiter{}, "", err
	}

	hash, err := auth.HashPin(pin)
	if err != nil {
		return models.Waiter{}, "", err
	}

	result, err := db.Exec(
		`INSERT INTO waiters (name, is_admin, pin_hash, must_change_pin)
		VALUES (?, ?, ?, 1)`,
		name, isAdmin, hash,
	)
	if err != nil {
		return models.Waiter{}, "", fmt.Errorf("failed to insert waiter: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Waiter{}, "", fmt.Errorf("failed to get inserted id: %w", err)
	}

	return models.Waiter{
		Id:            int(id),
		Name:          name,
		IsAdmin:       isAdmin,
		MustChangePin: true,
	}, pin, nil
}

func UpdateWaiter(db *sql.DB, id int, name string) error {
	_, err := db.Exec(
		`UPDATE waiters
		SET name = ?
		WHERE id = ?`,
		name,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update waiter %d: %w", id, err)
	}

	return nil
}

func DeleteWaiter(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM waiters WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete waiter %d: %w", id, err)
	}

	return checkRowsAffected(result, "waiter", id)
}

func ToggleWaiterAdmin(db *sql.DB, id int) error {
	result, err := db.Exec(
		`UPDATE waiters
		SET is_admin = NOT is_admin
		WHERE id = ?`,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle waiter %d: %w", id, err)
	}

	return checkRowsAffected(result, "waiter", id)

}

func SetWaiterTheme(db *sql.DB, id int, theme string) error {
	_, err := db.Exec(
		`UPDATE waiters SET theme = ? WHERE id = ?`,
		theme, id,
	)
	if err != nil {
		return fmt.Errorf("failed to set theme for waiter %d: %w", id, err)
	}

	return nil
}

func SetWaiterAccent(db *sql.DB, id int, accent string) error {
	_, err := db.Exec(
		`UPDATE waiters SET accent = ? WHERE id = ?`,
		accent, id,
	)
	if err != nil {
		return fmt.Errorf("failed to set accent for waiter %d: %w", id, err)
	}

	return nil
}

func ToggleWaiterLightMode(db *sql.DB, id int) error {
	_, err := db.Exec(
		`UPDATE waiters SET light_mode = NOT light_mode WHERE id = ?`,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle light_mode for waiter %d: %w", id, err)
	}
	return nil
}

func ToggleWaiterSortAlpha(db *sql.DB, id int) error {
	_, err := db.Exec(
		`UPDATE waiters
		SET sort_alpha = NOT sort_alpha
		WHERE id = ?`,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to toggle sort_alpha for waiter %d: %w", id, err)
	}

	return nil
}

type LoginResult int

const (
	LoginSuccess LoginResult = iota
	LoginWrongPin
	LoginLocked
)

const (
	maxFailedAttempts = 5
	lockoutDuration   = 5 * time.Minute
)

type LoginOutcome struct {
	Result        LoginResult
	MustChangePin bool
	LockedUntil   time.Time
}

func AttemptLogin(db *sql.DB, waiterId int, pin string) (LoginOutcome, error) {
	var pinHash string
	var mustChangePin bool
	var failedAttempts int
	var lockedUntil sql.NullTime

	err := db.QueryRow(
		`SELECT pin_hash, must_change_pin, failed_attempts, locked_until
		FROM waiters WHERE id = ?`,
		waiterId,
	).Scan(&pinHash, &mustChangePin, &failedAttempts, &lockedUntil)
	if err == sql.ErrNoRows {
		return LoginOutcome{}, fmt.Errorf("waiter %d not found", waiterId)
	}

	if err != nil {
		return LoginOutcome{}, fmt.Errorf("failed to fetch waiter for login: %w", err)
	}

	if lockedUntil.Valid && time.Now().Before(lockedUntil.Time) {
		return LoginOutcome{Result: LoginLocked, LockedUntil: lockedUntil.Time}, nil
	}

	if pinHash == "" || !auth.VerifyPin(pin, pinHash) {
		failedAttempts++
		var lockUntil any
		if failedAttempts >= maxFailedAttempts {
			lockUntil = time.Now().Add(lockoutDuration)
		}

		if _, err := db.Exec(
			`UPDATE waiters
			SET failed_attempts = ?, locked_until = ?
			WHERE id = ?`,
			failedAttempts, lockUntil, waiterId,
		); err != nil {
			return LoginOutcome{}, fmt.Errorf("failed to record failed attempt: %w", err)
		}

		return LoginOutcome{Result: LoginWrongPin}, nil
	}

	if _, err := db.Exec(
		`UPDATE waiters
		SET failed_attempts = 0, locked_until = NULL
		WHERE id = ?`,
		waiterId,
	); err != nil {
		return LoginOutcome{}, fmt.Errorf("failed to reset failed attempts: %w", err)
	}

	return LoginOutcome{Result: LoginSuccess, MustChangePin: mustChangePin}, nil
}

func SetWaiterPin(db *sql.DB, waiterId int, newPin string) error {
	hash, err := auth.HashPin(newPin)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		`UPDATE waiters
		SET pin_hash = ?, must_change_pin = 0, failed_attempts = 0, locked_until = NULL
		WHERE id = ?`,
		hash, waiterId,
	)
	if err != nil {
		return fmt.Errorf("failed to set pin for waiter %d: %w", waiterId, err)
	}

	return nil
}

func ResetWaiterPin(db *sql.DB, waiterId int) (string, error) {
	pin, err := auth.GeneratePin()
	if err != nil {
		return "", err
	}

	hash, err := auth.HashPin(pin)
	if err != nil {
		return "", err
	}

	_, err = db.Exec(
		`UPDATE waiters
		SET pin_hash = ?, must_change_pin = 1, failed_attempts = 0, locked_until = NULL
		WHERE id = ?`,
		hash, waiterId,
	)
	if err != nil {
		return "", fmt.Errorf("failed to reset pin for waiter %d: %w", waiterId, err)
	}

	if err := DeleteWaiterSessions(db, waiterId); err != nil {
		return "", err
	}

	return pin, nil
}
