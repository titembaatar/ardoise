package config

import "os"

type Config struct {
	BarName       string
	DBPath        string
	Port          string
	PrinterIP     string
	PrinterPort   string
	AdminPassword string
}

func getEnv(key, defaultValue string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return defaultValue
}

func Load() (Config, error) {
	return Config{
		BarName:       getEnv("ARDOISE_BAR_NAME",     "ARDOISE"),
		DBPath:        getEnv("ARDOISE_DB_PATH",      "./ardoise.db"),
		Port:          getEnv("ARDOISE_PORT",         "5678"),
		PrinterIP:     getEnv("ARDOISE_PRINTER_IP",   ""),
		PrinterPort:   getEnv("ARDOISE_PRINTER_PORT", "9100"),
		AdminPassword: getEnv("ARDOISE_ADMIN_PASSWORD", ""),
	}, nil
}
