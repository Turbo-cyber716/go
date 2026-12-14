package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr string
	MySQLDSN string
	DeviceBootstrapToken string
	JWTSecret string
	AllowedOrigins string
}

func Load() Config {
	_ = godotenv.Load(".env")
	return Config{
		HTTPAddr: value("HTTP_ADDR", ":8080"),
		MySQLDSN: os.Getenv("MYSQL_DSN"),
		DeviceBootstrapToken: os.Getenv("DEVICE_BOOTSTRAP_TOKEN"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		AllowedOrigins: value("ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"),
	}
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}
