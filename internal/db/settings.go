package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

func GetSetting(db *sql.DB, key string) (value string, ok bool, err error) {
	err = db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("failed to get setting %q: %w", key, err)
	}

	return value, true, nil
}

func SetSetting(db *sql.DB, key, value string) error {
	_, err := db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	if err != nil {
		return fmt.Errorf("failed to set setting %q: %w", key, err)
	}

	return nil
}

func getSettingIntOr(db *sql.DB, key string, fallback int) int {
	v, ok, err := GetSetting(db, key)
	if err != nil || !ok {
		return fallback
	}

	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}

	return i
}

func getSettingStringOr(db *sql.DB, key, fallback string) string {
	v, ok, err := GetSetting(db, key)
	if err != nil || !ok || v == "" {
		return fallback
	}
	return v
}

type PrinterSettings struct {
	IP         string
	Port       string
	Chars      int
	RoundScale int
	BlankLines int
}

func GetPrinterSettings(db *sql.DB, fallback PrinterSettings) PrinterSettings {
	return PrinterSettings{
		IP:         getSettingStringOr(db, "printer_ip", fallback.IP),
		Port:       getSettingStringOr(db, "printer_port", fallback.Port),
		Chars:      getSettingIntOr(db, "printer_chars", fallback.Chars),
		RoundScale: getSettingIntOr(db, "printer_round_scale", fallback.RoundScale),
		BlankLines: getSettingIntOr(db, "printer_blank_lines", fallback.BlankLines),
	}
}

func SavePrinterSettings(db *sql.DB, s PrinterSettings) error {
	pairs := map[string]string{
		"printer_ip":          s.IP,
		"printer_port":        s.Port,
		"printer_chars":       strconv.Itoa(s.Chars),
		"printer_round_scale": strconv.Itoa(s.RoundScale),
		"printer_blank_lines": strconv.Itoa(s.BlankLines),
	}
	for key, value := range pairs {
		if err := SetSetting(db, key, value); err != nil {
			return err
		}
	}

	return nil
}
