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

	authed := requireAuth(o.Tokens, proxy) // API: Bearer
	admin := requireAuth(o.Tokens, requireRole(model.RoleAdmin, proxy))
	page := requirePageAuth(o.Tokens, proxy) // páginas: cookie
	strict := rateLimit(o.AuthLimiter, proxy)

	mux := http.NewServeMux()

	// API JSON
	mux.Handle("GET /api/health", proxy)
	mux.Handle("POST /api/auth/register", strict)
	mux.Handle("POST /api/auth/login", strict)
	mux.Handle("/api/admin", admin) // com e sem barra final
	mux.Handle("/api/admin/", admin)
	mux.Handle("/api/", authed)

	// Páginas HTML
	mux.Handle("GET /static/", proxy)
	mux.Handle("GET /login", proxy)
	mux.Handle("POST /login", strict) // mesmo balde do login da API: trocar de rota não burla o limite
	mux.Handle("POST /register", strict)
	mux.Handle("POST /logout", proxy)
	mux.Handle("GET /{$}", page)
	mux.Handle("POST /trips", page)
	mux.Handle("POST /trips/{id}/delete", page)

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	// CSRF: rejeita requisições não seguras vindas de outro site (Sec-Fetch-Site / Origin).
	// Clientes sem esses cabeçalhos (curl, apps) passam, pois CSRF é um ataque de navegador.
	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusForbidden, "cross-origin request rejected")
	}))

	// Do mais interno para o mais externo; o log vê tudo, inclusive as rejeições.
	var h http.Handler = canonicalPath(mux)
	h = csrf.Handler(h)
	h = rateLimit(o.APILimiter, h)
	h = maxBody(maxBodyBytes, h)
	return logRequests(h)
}
