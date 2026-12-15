package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr string
	MySQLDSN string
	AdminAPIKey string
	JWTSecret string
	AllowedOrigins string
	WebStaticDir string
	TURNURLs string
	TURNSharedSecret string
	TURNCredentialTTL time.Duration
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
		TURNURLs: os.Getenv("TURN_URLS"),
		TURNSharedSecret: os.Getenv("TURN_SHARED_SECRET"),
		TURNCredentialTTL: durationValue("TURN_CREDENTIAL_TTL", 35*time.Minute),
	}
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}

func durationValue(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" { return fallback }
	d, err := time.ParseDuration(v)
	if err != nil || d < time.Minute || d > time.Hour { return fallback }
	return d
}
