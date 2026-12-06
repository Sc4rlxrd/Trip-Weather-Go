package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Host             string
	Port             string
	DBPath           string
	JWTSecret        string
	TelegramEnabled  bool
	TelegramBotToken string
	TelegramChatID   string
	ForecastInterval time.Duration
	JWTTTL           time.Duration
	AdminEmail       string
	AdminPassword    string
	CookieSecure     bool // true quando servido por HTTPS
}

func Load() (Config, error) {
	cfg := Config{
		Host:             getenv("HOST", "8080"),
		Port:             getenv("PORT", "8080"),
		DBPath:           getenv("DB_PATH", "data/trip-weather.db"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:   os.Getenv("TELEGRAM_CHAT_ID"),
		AdminEmail:       strings.TrimSpace(os.Getenv("ADMIN_EMAIL")),
		AdminPassword:    os.Getenv("ADMIN_PASSWORD"),
	}

	var err error
	if cfg.TelegramEnabled, err = getBool("TELEGRAM_ENABLED", false); err != nil {
		return Config{}, err
	}
	if cfg.ForecastInterval, err = getDuration("FORECAST_INTERVAL", 30*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.JWTTTL, err = getDuration("JWT_TTL", time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.JWTTTL <= 0 {
		return Config{}, errors.New("config: JWT_TTL deve ser positivo")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("config: JWT_SECRET precisa ter pelo menos 32 caracteres")
	}
	if (cfg.AdminEmail == "") != (cfg.AdminPassword == "") {
		return Config{}, errors.New("config: ADMIN_EMAIL e ADMIN_PASSWORD devem ser definidos juntos")
	}
	if cfg.AdminPassword != "" && len(cfg.AdminPassword) < 12 {
		return Config{}, errors.New("config: ADMIN_PASSWORD precisa ter pelo menos 12 caracteres")
	}
	if cfg.TelegramEnabled && (cfg.TelegramBotToken == "" || cfg.TelegramChatID == "") {
		return Config{}, errors.New("config: TELEGRAM_ENABLED exige TELEGRAM_BOT_TOKEN e TELEGRAM_CHAT_ID")
	}
	if cfg.CookieSecure, err = getBool("COOKIE_SECURE", false); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Valor vazio conta como "não definido" e cai no default.
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getBool(key string, def bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("config: %s inválido: %w", key, err)
	}
	return b, nil
}

func getDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s inválido: %w", key, err)
	}
	return d, nil
}
