package config

import (
	"errors"
	"net/url"
	"os"
)

var ErrInvalidJWTSecret = errors.New("config: invalid JWT secret, must be at least 32 characters long")
var ErrInvalidUpstreamURL = errors.New("config: invalid upstream URL, must be a valid http or https URL")

type GatewayConfig struct {
	Port        string
	UpstreamURL *url.URL
	JWTSecret   string // o mesmo JWT_SECRET da API
}

func LoadGateway() (GatewayConfig, error) {
	cfg := GatewayConfig{
		Port:      getenv("GATEWAY_PORT", "8080"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

	if len(cfg.JWTSecret) < 32 {
		return GatewayConfig{}, ErrInvalidJWTSecret
	}

	u, err := url.Parse(getenv("UPSTREAM_URL", "http://127.0.0.1:8081"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return GatewayConfig{}, ErrInvalidUpstreamURL
	}
	cfg.UpstreamURL = u
	return cfg, nil
}
