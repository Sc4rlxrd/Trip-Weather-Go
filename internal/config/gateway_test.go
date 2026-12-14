package config

import (
	"strings"
	"testing"
)

func TestLoadGateway(t *testing.T) {
	secret := strings.Repeat("s", 32)

	tests := []struct {
		name         string
		env          map[string]string
		wantErr      bool
		wantPort     string
		wantUpstream string
	}{
		{"defaults", map[string]string{"JWT_SECRET": secret}, false, "8080", "http://127.0.0.1:8081"},
		{"customizado", map[string]string{"JWT_SECRET": secret, "GATEWAY_PORT": "9000", "UPSTREAM_URL": "http://api:8081"}, false, "9000", "http://api:8081"},
		{"sem segredo", nil, true, "", ""},
		{"segredo curto", map[string]string{"JWT_SECRET": "curto"}, true, "", ""},
		{"esquema inválido", map[string]string{"JWT_SECRET": secret, "UPSTREAM_URL": "ftp://api:8081"}, true, "", ""},
		{"sem host", map[string]string{"JWT_SECRET": secret, "UPSTREAM_URL": "http://"}, true, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range []string{"GATEWAY_PORT", "UPSTREAM_URL", "JWT_SECRET"} {
				t.Setenv(k, "")
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfg, err := LoadGateway()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if cfg.Port != tt.wantPort || cfg.UpstreamURL.String() != tt.wantUpstream {
				t.Errorf("cfg = %+v", cfg)
			}
		})
	}
}
