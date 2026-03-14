package config

import "os"

type Config struct {
	Addr    string
	BaseURL string
	DBPath  string
}

func Load() Config {
	return Config{
		Addr:    getEnv("SHORTLINK_ADDR", ":8080"),
		BaseURL: getEnv("SHORTLINK_BASE_URL", "http://localhost:8080"),
		DBPath:  getEnv("SHORTLINK_DB_PATH", "data/shortlink.db"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
