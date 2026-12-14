package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr string
	MySQLDSN string
	AdminAPIKey string
	JWTSecret string
	AllowedOrigins string
	WebStaticDir string
}

func Load() Config {
	_ = godotenv.Load(".env")
	return Config{
		HTTPAddr: value("HTTP_ADDR", ":8080"),
		MySQLDSN: os.Getenv("MYSQL_DSN"),
		AdminAPIKey: os.Getenv("ADMIN_API_KEY"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		AllowedOrigins: value("ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"),
		WebStaticDir: os.Getenv("WEB_STATIC_DIR"),
	}
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}
