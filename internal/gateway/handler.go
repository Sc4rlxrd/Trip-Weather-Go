package gateway

import (
	"net/http"
	"net/url"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

const maxBodyBytes = 1 << 20

type Options struct {
	Upstream    *url.URL
	Tokens      TokenParser
	AuthLimiter *Limiter // login e cadastro (rígido)
	APILimiter  *Limiter // todas as rotas
	Transport   http.RoundTripper
}

// NewHandler monta a política de rotas. O que não casar com nada é 404 no próprio
// gateway e nunca chega à API.
func NewHandler(o Options) http.Handler {
	proxy := newProxy(o.Upstream, o.Transport)

	authed := requireAuth(o.Tokens, proxy)
	admin := requireAuth(o.Tokens, requireRole(model.RoleAdmin, proxy))
	strict := rateLimit(o.AuthLimiter, proxy)

	mux := http.NewServeMux()
	mux.Handle("GET /api/health", proxy)
	mux.Handle("POST /api/auth/register", strict)
	mux.Handle("POST /api/auth/login", strict)
	mux.Handle("/api/admin", admin) // com e sem barra final
	mux.Handle("/api/admin/", admin)
	mux.Handle("/api/", authed)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	// Do mais interno para o mais externo; o log vê tudo, inclusive as rejeições.
	var h http.Handler = canonicalPath(mux)
	h = rateLimit(o.APILimiter, h)
	h = maxBody(maxBodyBytes, h)
	return logRequests(h)
}