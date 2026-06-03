package backup

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func Start(db *sql.DB, dir string, interval time.Duration, keep int) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		slog.Error("backup: failed to create backup directory", "dir", dir, "error", err)
		return
	}

	slog.Info("backup enabled", "dir", dir, "interval", interval, "keep", keep)

	go run(db, dir, interval, keep)
}

func run(db *sql.DB, dir string, interval time.Duration, keep int) {
	if err := doBackup(db, dir, keep); err != nil {
		slog.Error("backup failed", "error", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		if err := doBackup(db, dir, keep); err != nil {
			slog.Error("backup failed", "error", err)
		}
	}
}

func doBackup(db *sql.DB, dir string, keep int) error {
	filename := fmt.Sprintf("ardoise-%s.db", time.Now().Format("20060102-150405"))
	dest := filepath.Join(dir, filename)

	_, err := db.Exec("VACUUM INTO ?", dest)
	if err != nil {
		return fmt.Errorf("VACUUM INTO failed: %w", err)
	}

	slog.Info("backup created", "file", dest)

	return prune(dir, keep)
}

func prune(dir string, keep int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read backup dir: %w", err)
	}

	var backups []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "ardoise-") && strings.HasSuffix(e.Name(), ".db") {
			backups = append(backups, filepath.Join(dir, e.Name()))
		}
	}

	sort.Strings(backups)
	for len(backups) > keep {
		if err := os.Remove(backups[0]); err != nil {
			slog.Error("backup: failed to remove old backup", "file", backups[0], "error", err)
		} else {
			slog.Info("backup pruned", "file", backups[0])
		}
		backups = backups[1:]
	}

	return nil
}
