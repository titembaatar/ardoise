package config

import (
	"fmt"
	"os"
)

type Config struct {
	BarName       string
	DBPath        string
	Port          string
	PrinterIP     string
	PrinterPort   string
	AdminPassword string
	LogLevel      string
	LogFile       string
}

func getEnv(key, defaultValue string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}

	return defaultValue
}

func Load() (Config, error) {
	cfg := Config{
		BarName:       getEnv("ARDOISE_BAR_NAME", "ARDOISE"),
		DBPath:        getEnv("ARDOISE_DB_PATH", "./ardoise.db"),
		Port:          getEnv("ARDOISE_PORT", "5678"),
		PrinterIP:     getEnv("ARDOISE_PRINTER_IP", ""),
		PrinterPort:   getEnv("ARDOISE_PRINTER_PORT", "9100"),
		AdminPassword: getEnv("ARDOISE_ADMIN_PASSWORD", ""),
		LogLevel:      getEnv("ARDOISE_LOG_LEVEL", "info"),
		LogFile:       getEnv("ARDOISE_LOG_FILE", ""),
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

	if c.AdminPassword == "" {
		fmt.Println("WARNING: ARDOISE_ADMIN_PASSWORD is not set. Admin is unprotected")
	}

	if c.PrinterIP == "" {
		fmt.Println("WARNING: ARDOISE_PRINTER_IP is not set.")
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("ARDOISE_LOG_LEVEL must be debug|info|warn|error")
	}

	return nil
}
