package config

import (
	"strings"
	"testing"
	"time"
)

var envKeys = []string{"PORT", "HOST", "DB_PATH", "JWT_SECRET", "JWT_TTL", "TELEGRAM_ENABLED",
	"TELEGRAM_BOT_TOKEN", "TELEGRAM_CHAT_ID", "FORECAST_INTERVAL",
	"ADMIN_EMAIL", "ADMIN_PASSWORD"}

func TestLoad(t *testing.T) {
	secret := strings.Repeat("s", 32)

	tests := []struct {
		name         string
		env          map[string]string
		wantErr      bool
		wantPort     string
		wantInterval time.Duration
	}{
		{"defaults", map[string]string{"JWT_SECRET": secret}, false, "8080", 30 * time.Minute},
		{"valores customizados", map[string]string{"JWT_SECRET": secret, "PORT": "9090", "FORECAST_INTERVAL": "5m"}, false, "9090", 5 * time.Minute},
		{"segredo curto", map[string]string{"JWT_SECRET": "curto"}, true, "", 0},
		{"sem segredo", nil, true, "", 0},
		{"intervalo inválido", map[string]string{"JWT_SECRET": secret, "FORECAST_INTERVAL": "abc"}, true, "", 0},
		{"telegram sem token", map[string]string{"JWT_SECRET": secret, "TELEGRAM_ENABLED": "true"}, true, "", 0},
		{"telegram completo", map[string]string{"JWT_SECRET": secret, "TELEGRAM_ENABLED": "true",
			"TELEGRAM_BOT_TOKEN": "tok", "TELEGRAM_CHAT_ID": "123"}, false, "8080", 30 * time.Minute},
		{"admin sem senha", map[string]string{"JWT_SECRET": secret, "ADMIN_EMAIL": "a@b.com"}, true, "", 0},
		{"admin com senha curta", map[string]string{"JWT_SECRET": secret, "ADMIN_EMAIL": "a@b.com", "ADMIN_PASSWORD": "curta"}, true, "", 0},
		{"admin completo", map[string]string{"JWT_SECRET": secret, "ADMIN_EMAIL": "a@b.com", "ADMIN_PASSWORD": strings.Repeat("p", 12)}, false, "8080", 30 * time.Minute},
		{"ttl customizado", map[string]string{"JWT_SECRET": secret, "JWT_TTL": "15m"}, false, "8080", 30 * time.Minute},
		{"ttl inválido", map[string]string{"JWT_SECRET": secret, "JWT_TTL": "0s"}, true, "", 0},
		{"cookie seguro inválido", map[string]string{"JWT_SECRET": secret, "COOKIE_SECURE": "talvez"}, true, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range envKeys {
				t.Setenv(k, "") // isola do ambiente real
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfg, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if cfg.Port != tt.wantPort || cfg.ForecastInterval != tt.wantInterval {
				t.Errorf("cfg = %+v", cfg)
			}
		})
	}
}
