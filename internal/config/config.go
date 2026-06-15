package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	BarName           string
	DBPath            string
	Port              string
	PrinterIP         string
	PrinterPort       string
	AdminPassword     string
	LogLevel          string
	LogFile           string
	Backup            bool
	BackupDir         string
	BackupInterval    time.Duration
	BackupKeep        int
	PrinterChars      int
	PrinterRoundScale int
	PrinterBlankLines int
}

func getEnv(key, defaultValue string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}

	return defaultValue
}

func Load() (Config, error) {
	backupKeep, err := strconv.Atoi(getEnv("ARDOISE_BACKUP_KEEP", "7"))
	if err != nil {
		backupKeep = 7
	}

	backupInterval, err := time.ParseDuration(getEnv("ARDOISE_BACKUP_INTERVAL", "24h"))
	if err != nil {
		backupInterval = 24 * time.Hour
	}

	paperWidth, err := strconv.Atoi(getEnv("ARDOISE_PRINTER_PAPER", "80"))
	if err != nil || paperWidth < 32 {
		paperWidth = 80
	}

	var printerChars int
	switch paperWidth {
	case 58:
		printerChars = 32
	case 80:
		printerChars = 48
	default:
		printerChars = 48
	}

	printerRoundScale, err := strconv.Atoi(getEnv("ARDOISE_PRINTER_ROUND_SCALE", "1"))
	if err != nil || (printerRoundScale != 1 && printerRoundScale != 2) {
		printerRoundScale = 1
	}

	printerBlankLines, err := strconv.Atoi(getEnv("ARDOISE_PRINTER_BLANK_LINES", "0"))
	if err != nil || printerBlankLines > 10 {
		// Don't waste paper
		printerBlankLines = 10
	} else if printerBlankLines < 0 {
		printerBlankLines = 0
	}

	cfg := Config{
		BarName:           getEnv("ARDOISE_BAR_NAME", "ARDOISE"),
		DBPath:            getEnv("ARDOISE_DB_PATH", "./ardoise.db"),
		Port:              getEnv("ARDOISE_PORT", "5678"),
		PrinterIP:         getEnv("ARDOISE_PRINTER_IP", ""),
		PrinterPort:       getEnv("ARDOISE_PRINTER_PORT", "9100"),
		AdminPassword:     getEnv("ARDOISE_ADMIN_PASSWORD", ""),
		LogLevel:          getEnv("ARDOISE_LOG_LEVEL", "info"),
		LogFile:           getEnv("ARDOISE_LOG_FILE", ""),
		Backup:            getEnv("ARDOISE_BACKUP", "true") != "false",
		BackupDir:         getEnv("ARDOISE_BACKUP_DIR", "/data/backup"),
		BackupInterval:    backupInterval,
		BackupKeep:        backupKeep,
		PrinterChars:      printerChars,
		PrinterRoundScale: printerRoundScale,
		PrinterBlankLines: printerBlankLines,
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) validate() error {
	if c.Port == "" {
		return fmt.Errorf("ARDOISE_PORT cannot be empty")
	}

	if c.DBPath == "" {
		return fmt.Errorf("ARDOISE_DB_PATH cannot be empty")
	}

	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("ARDOISE_LOG_LEVEL must be debug|info|warn|error")
	}
	return nil
}
