package healthcheck

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		status int
		closed bool
		want   int
	}{
		{"saudável", http.StatusOK, false, 0},
		{"indisponível", http.StatusServiceUnavailable, false, 1},
		{"sem servidor", http.StatusOK, true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/health" {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()
			u, err := url.Parse(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			if tt.closed {
				srv.Close()
			}

			t.Setenv("HC_TEST_PORT", u.Port())
			if got := Run("HC_TEST_PORT", "1"); got != tt.want {
				t.Errorf("Run() = %d, want %d", got, tt.want)
			}
		})
	}
}
