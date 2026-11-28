package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

func TestTokenService(t *testing.T) {
	secret := strings.Repeat("s", 32)
	base := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	admin := model.User{ID: 42, Role: model.RoleAdmin}

	svc := func(secret string, now time.Time) *TokenService {
		s := NewTokenService(secret, time.Hour)
		s.now = func() time.Time { return now }
		return s
	}
	rc := func(exp *jwt.NumericDate) jwt.RegisteredClaims {
		return jwt.RegisteredClaims{Issuer: issuer, Subject: "42", ExpiresAt: exp}
	}
	sign := func(m jwt.SigningMethod, key any, c Claims) string {
		s, err := jwt.NewWithClaims(m, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	valid, err := svc(secret, base).Issue(admin)
	if err != nil {
		t.Fatal(err)
	}
	exp := jwt.NewNumericDate(base.Add(time.Hour))

	tests := []struct {
		name    string
		token   string
		parser  *TokenService
		wantErr bool
	}{
		{"válido", valid, svc(secret, base), false},
		{"expirado", valid, svc(secret, base.Add(2*time.Hour)), true},
		{"segredo errado", valid, svc(strings.Repeat("x", 32), base), true},
		{"alg none", sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType,
			Claims{Role: model.RoleAdmin, RegisteredClaims: rc(exp)}), svc(secret, base), true},
		{"algoritmo diferente (HS512)", sign(jwt.SigningMethodHS512, []byte(secret),
			Claims{Role: model.RoleAdmin, RegisteredClaims: rc(exp)}), svc(secret, base), true},
		{"sem exp", sign(jwt.SigningMethodHS256, []byte(secret),
			Claims{Role: model.RoleAdmin, RegisteredClaims: rc(nil)}), svc(secret, base), true},
		{"role inválida", sign(jwt.SigningMethodHS256, []byte(secret),
			Claims{Role: "ROOT", RegisteredClaims: rc(exp)}), svc(secret, base), true},
		{"lixo", "não.é.jwt", svc(secret, base), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := tt.parser.Parse(tt.token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr && (id.UserID != 42 || id.Role != model.RoleAdmin) {
				t.Errorf("identity = %+v", id)
			}
		})
	}
}
