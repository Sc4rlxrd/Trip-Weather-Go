package gateway

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

type upstream struct {
	mu     sync.Mutex
	calls  int
	header http.Header
}

func (u *upstream) record(r *http.Request) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.calls++
	u.header = r.Header.Clone()
}

func (u *upstream) snapshot() (int, http.Header) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.calls, u.header
}

func newUpstream(t *testing.T) (*url.URL, *upstream) {
	t.Helper()
	up := &upstream{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up.record(r)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return target, up
}

func newTokens() *auth.TokenService {
	return auth.NewTokenService(strings.Repeat("s", 32), time.Hour)
}

func newGateway(t *testing.T) (http.Handler, *upstream, *auth.TokenService) {
	t.Helper()
	target, up := newUpstream(t)
	tokens := newTokens()
	h := NewHandler(Options{
		Upstream:    target,
		Tokens:      tokens,
		AuthLimiter: NewLimiter(1, 2), // burst 2, repõe 1 por segundo
		APILimiter:  NewLimiter(1000, 1000),
	})
	return h, up, tokens
}

func rawToken(t *testing.T, tokens *auth.TokenService, id int64, role model.Role) string {
	t.Helper()
	tok, err := tokens.Issue(model.User{ID: id, Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func bearer(t *testing.T, tokens *auth.TokenService, id int64, role model.Role) string {
	t.Helper()
	return "Bearer " + rawToken(t, tokens, id, role)
}

func send(h http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRoutePolicy(t *testing.T) {
	tests := []struct {
		name, method, path, who string
		wantStatus, wantCalls   int
	}{
		{"health é público", "GET", "/api/health", "", 200, 1},
		{"login é público", "POST", "/api/auth/login", "", 200, 1},
		{"viagens sem token", "GET", "/api/trips", "", 401, 0},
		{"viagens com token lixo", "GET", "/api/trips", "garbage", 401, 0},
		{"viagens com usuário", "GET", "/api/trips", "user", 200, 1},
		{"admin com usuário comum", "DELETE", "/api/admin/users/2/trips", "user", 403, 0},
		{"admin com admin", "DELETE", "/api/admin/users/2/trips", "admin", 200, 1},
		{"raiz de admin sem barra", "GET", "/api/admin", "user", 403, 0},
		{"codificação não canônica", "DELETE", "/api/admin%2Fusers/2/trips", "user", 400, 0},
		{"fora de /api", "GET", "/qualquer", "admin", 404, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, up, tokens := newGateway(t)
			headers := map[string]string{}
			switch tt.who {
			case "user":
				headers["Authorization"] = bearer(t, tokens, 7, model.RoleUser)
			case "admin":
				headers["Authorization"] = bearer(t, tokens, 1, model.RoleAdmin)
			case "garbage":
				headers["Authorization"] = "Bearer não.é.jwt"
			}

			rec := send(h, tt.method, tt.path, headers)
			calls, _ := up.snapshot()
			if rec.Code != tt.wantStatus || calls != tt.wantCalls {
				t.Errorf("status = %d (want %d), chamadas à API = %d (want %d)",
					rec.Code, tt.wantStatus, calls, tt.wantCalls)
			}
		})
	}
}

func TestIdentityPropagation(t *testing.T) {
	h, up, tokens := newGateway(t)
	tok := bearer(t, tokens, 7, model.RoleUser)
	spoofed := func(authz string) map[string]string {
		return map[string]string{
			"Authorization": authz, "X-User-Id": "1", "X-User-Role": "ADMIN", "X-Forwarded-For": "1.2.3.4",
		}
	}

	t.Run("rota autenticada recebe a identidade do token", func(t *testing.T) {
		if rec := send(h, "GET", "/api/trips", spoofed(tok)); rec.Code != 200 {
			t.Fatalf("status = %d", rec.Code)
		}
		_, got := up.snapshot()
		if got.Get(HeaderUserID) != "7" || got.Get(HeaderUserRole) != "USER" {
			t.Errorf("identidade = %q / %q, want 7 / USER", got.Get(HeaderUserID), got.Get(HeaderUserRole))
		}
		if got.Get("Authorization") != tok {
			t.Error("o JWT deve seguir para a API")
		}
		if xff := got.Get("X-Forwarded-For"); xff != "192.0.2.1" {
			t.Errorf("X-Forwarded-For = %q, want só o IP real do peer", xff)
		}
	})

	t.Run("rota pública descarta identidade forjada", func(t *testing.T) {
		if rec := send(h, "GET", "/api/health", spoofed("")); rec.Code != 200 {
			t.Fatalf("status = %d", rec.Code)
		}
		_, got := up.snapshot()
		if got.Get(HeaderUserID) != "" || got.Get(HeaderUserRole) != "" {
			t.Errorf("identidade forjada chegou à API: %q / %q", got.Get(HeaderUserID), got.Get(HeaderUserRole))
		}
	})
}

func TestLoginRateLimit(t *testing.T) {
	h, up, _ := newGateway(t)

	from := func(ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/auth/login", nil)
		req.RemoteAddr = ip + ":4000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for i, want := range []int{200, 200, 429} {
		rec := from("203.0.113.5")
		if rec.Code != want {
			t.Fatalf("tentativa %d: status = %d, want %d", i+1, rec.Code, want)
		}
		if want == 429 && rec.Header().Get("Retry-After") == "" {
			t.Error("429 sem Retry-After")
		}
	}
	if rec := from("203.0.113.6"); rec.Code != 200 {
		t.Errorf("outro IP: status = %d, want 200", rec.Code)
	}
	if calls, _ := up.snapshot(); calls != 3 {
		t.Errorf("a API recebeu %d chamadas, want 3 (a bloqueada não deve passar)", calls)
	}
}

func TestUpstreamDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	srv.Close() // conexão recusada

	h := NewHandler(Options{
		Upstream: target, Tokens: newTokens(),
		AuthLimiter: NewLimiter(1, 2), APILimiter: NewLimiter(1000, 1000),
	})
	rec := send(h, "GET", "/api/health", nil)
	if rec.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", rec.Code)
	}
	if strings.Contains(rec.Body.String(), target.Host) {
		t.Error("a resposta não deve vazar o endereço da API")
	}
}

func TestPageRoutePolicy(t *testing.T) {
	tests := []struct {
		name, method, path, who string
		extra                   map[string]string
		wantStatus, wantCalls   int
		wantLocation            string
	}{
		{"login é público", "GET", "/login", "", nil, 200, 1, ""},
		{"estáticos são públicos", "GET", "/static/trips.css", "", nil, 200, 1, ""},
		{"login por formulário é público", "POST", "/login", "", nil, 200, 1, ""},
		{"logout é público", "POST", "/logout", "", nil, 200, 1, ""},
		{"home sem cookie vai ao login", "GET", "/", "", nil, 303, 0, "/login"},
		{"home com cookie inválido", "GET", "/", "bad-cookie", nil, 303, 0, "/login"},
		{"home com cookie válido", "GET", "/", "cookie", nil, 200, 1, ""},
		{"home não aceita Bearer", "GET", "/", "bearer", nil, 303, 0, "/login"},
		{"API não aceita cookie", "GET", "/api/trips", "cookie", nil, 401, 0, ""},
		{"criar viagem sem cookie", "POST", "/trips", "", nil, 303, 0, "/login"},
		{"criar viagem com cookie", "POST", "/trips", "cookie", nil, 200, 1, ""},
		{"excluir viagem com cookie", "POST", "/trips/5/delete", "cookie", nil, 200, 1, ""},
		{"POST de outro site é rejeitado", "POST", "/trips", "cookie", map[string]string{"Sec-Fetch-Site": "cross-site"}, 403, 0, ""},
		{"POST do mesmo site passa", "POST", "/trips", "cookie", map[string]string{"Sec-Fetch-Site": "same-origin"}, 200, 1, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, up, tokens := newGateway(t)
			headers := map[string]string{}
			switch tt.who {
			case "cookie":
				headers["Cookie"] = auth.SessionCookieName + "=" + rawToken(t, tokens, 7, model.RoleUser)
			case "bad-cookie":
				headers["Cookie"] = auth.SessionCookieName + "=não.é.jwt"
			case "bearer":
				headers["Authorization"] = bearer(t, tokens, 7, model.RoleUser)
			}
			for k, v := range tt.extra {
				headers[k] = v
			}

			rec := send(h, tt.method, tt.path, headers)
			calls, _ := up.snapshot()
			if rec.Code != tt.wantStatus || calls != tt.wantCalls {
				t.Errorf("status = %d (want %d), chamadas à API = %d (want %d)",
					rec.Code, tt.wantStatus, calls, tt.wantCalls)
			}
			if loc := rec.Header().Get("Location"); loc != tt.wantLocation {
				t.Errorf("Location = %q, want %q", loc, tt.wantLocation)
			}
		})
	}
}

func TestPageIdentityPropagation(t *testing.T) {
	h, up, tokens := newGateway(t)
	headers := map[string]string{
		"Cookie":      auth.SessionCookieName + "=" + rawToken(t, tokens, 7, model.RoleUser),
		"X-User-Role": "ADMIN", // forjado
	}
	if rec := send(h, "GET", "/", headers); rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	_, got := up.snapshot()
	if got.Get(HeaderUserID) != "7" || got.Get(HeaderUserRole) != "USER" {
		t.Errorf("identidade = %q / %q, want 7 / USER", got.Get(HeaderUserID), got.Get(HeaderUserRole))
	}
}
