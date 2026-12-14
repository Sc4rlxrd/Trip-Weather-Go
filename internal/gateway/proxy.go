package gateway

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"time"
)

const (
	HeaderUserID   = "X-User-Id"
	HeaderUserRole = "X-User-Role"
)

func newProxy(target *url.URL, rt http.RoundTripper) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded() // o Go já removeu os X-Forwarded-* que vieram do cliente

			// Nunca confiar em identidade enviada pelo cliente.
			r.Out.Header.Del(HeaderUserID)
			r.Out.Header.Del(HeaderUserRole)
			if id, ok := identityFrom(r.In.Context()); ok {
				r.Out.Header.Set(HeaderUserID, strconv.FormatInt(id.UserID, 10))
				r.Out.Header.Set(HeaderUserRole, string(id.Role))
			}
		},
		Transport: rt,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Error("upstream error", "err", err, "method", r.Method)
			writeError(w, http.StatusBadGateway, "upstream unavailable")
		},
	}
}

// DefaultTransport não usa HTTP_PROXY do ambiente e limita conexão e espera pela API.
func DefaultTransport() http.RoundTripper {
	return &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
		MaxIdleConns:          10,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       60 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}
}
