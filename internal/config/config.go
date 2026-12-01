package config

import (
	"os"
	"strings"
)

type Config struct {
	Port          string
	DBPath        string
	AdminPassword string
	SessionSecret string
	CookieSecure  bool

	ContactEmail string
	ContactPhone string
	TelegramURL  string
	InstagramURL string
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func Load() Config {
	return Config{
		Port:          env("PORT", "8080"),
		DBPath:        env("DB_PATH", "./mathmadness.db"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
		// Render sets RENDER=true and serves everything over HTTPS.
		CookieSecure: env("COOKIE_SECURE", "") == "true" || os.Getenv("RENDER") == "true",
		ContactEmail: env("CONTACT_EMAIL", "lvivska.malecha@gmail.com"),
		ContactPhone: env("CONTACT_PHONE", "+380 50 431 1777"),
		TelegramURL:  env("TELEGRAM_URL", ""),
		InstagramURL: env("INSTAGRAM_URL", ""),
	}
}
