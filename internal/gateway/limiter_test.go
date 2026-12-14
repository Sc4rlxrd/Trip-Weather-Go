package gateway

import (
	"net/http"
	"testing"
	"time"
)

func newTestLimiter(rate float64, burst int, now *time.Time) *Limiter {
	l := NewLimiter(rate, burst)
	l.now = func() time.Time { return *now }
	return l
}

func TestLimiterRefillsOverTime(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	l := newTestLimiter(1, 2, &now) // 1 token/s, burst 2

	for i := range 2 {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("requisição %d deveria passar (burst)", i+1)
		}
	}
	ok, wait := l.Allow("a")
	if ok || wait <= 0 || wait > time.Second {
		t.Fatalf("3ª: ok=%v wait=%v, want negada com espera de até 1s", ok, wait)
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Error("outra chave não deve ser afetada")
	}

	now = now.Add(time.Second)
	if ok, _ := l.Allow("a"); !ok {
		t.Error("depois de 1s deveria haver 1 token")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Error("só 1 token foi reposto")
	}
}

func TestLimiterSweepsIdleBuckets(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	l := newTestLimiter(1, 2, &now)

	l.Allow("a")
	now = now.Add(11 * time.Minute)
	l.Allow("b")

	if len(l.buckets) != 1 {
		t.Errorf("buckets = %d, want 1 (o ocioso deveria ter sido varrido)", len(l.buckets))
	}
}

func TestClientKey(t *testing.T) {
	tests := []struct{ name, remote, want string }{
		{"ipv4", "203.0.113.7:5555", "203.0.113.7"},
		{"ipv4 mapeado em ipv6", "[::ffff:203.0.113.7]:5555", "203.0.113.7"},
		{"ipv6 agrupa por /64", "[2001:db8:1:2:aaaa:bbbb:cccc:dddd]:80", "2001:db8:1:2::/64"},
		{"sem porta", "203.0.113.7", "203.0.113.7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clientKey(&http.Request{RemoteAddr: tt.remote}); got != tt.want {
				t.Errorf("clientKey(%q) = %q, want %q", tt.remote, got, tt.want)
			}
		})
	}
}
