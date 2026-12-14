package config

import "os"

type Config struct {
	HTTPAddr string
	MySQLDSN string
	DeviceBootstrapToken string
	AllowedOrigins string
}

func Load() Config {
	return Config{
		HTTPAddr: value("HTTP_ADDR", ":8080"),
		MySQLDSN: os.Getenv("MYSQL_DSN"),
		DeviceBootstrapToken: os.Getenv("DEVICE_BOOTSTRAP_TOKEN"),
		AllowedOrigins: value("ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"),
	}
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}
