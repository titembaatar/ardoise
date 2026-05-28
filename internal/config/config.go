package config

import "os"

type Config struct {
	DBPath string
	Port   string
}

func getEnv(key, defaultValue string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return defaultValue
}

func Load() (Config, error) {
	return Config{
		DBPath: getEnv("ARDOISE_DB_PATH", "./ardoise.db"),
		Port:   getEnv("ARDOISE_PORT", "6666"),
	}, nil
}
