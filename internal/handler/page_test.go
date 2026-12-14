package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
)

func postForm(t *testing.T, h http.Handler, path, session string, values map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	v := url.Values{}
	for k, val := range values {
		v.Set(k, val)
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if session != "" {
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func getPage(t *testing.T, h http.Handler, path, session string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if session != "" {
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	t.Fatalf("resposta sem cookie de sessão (status %d)", rec.Code)
	return nil
}

func TestPagesRequireLogin(t *testing.T) {
	h := newRouter(t, 5)

	rec := getPage(t, h, "/", "")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
		t.Errorf("home sem sessão: %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := postForm(t, h, "/trips", "", tripBody(1, 2)); rec.Code != http.StatusSeeOther {
		t.Errorf("POST /trips sem sessão: %d, want 303", rec.Code)
	}
	if rec := getPage(t, h, "/login", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Entrar") {
		t.Errorf("página de login: %d", rec.Code)
	}
	if body := getPage(t, h, "/login", "").Body.String(); !strings.Contains(body, "/static/favicon.svg") {
		t.Error("o layout deveria referenciar o favicon")
	}
}

func TestPageSessionAndTripFlow(t *testing.T) {
	h := newRouter(t, 5)

	rec := postForm(t, h, "/register", "", map[string]string{"email": "ana@x.com", "password": "senha-forte-1"})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("register: %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	cookie := sessionCookie(t, rec)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Secure {
		t.Errorf("cookie = %+v (HttpOnly, SameSite=Lax, Path=/ e sem Secure por padrão)", cookie)
	}
	token := cookie.Value

	rec = getPage(t, h, "/", token)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Nenhuma viagem") {
		t.Fatalf("home: %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("faltam Cache-Control: no-store ou Content-Security-Policy")
	}

	// destino malicioso deve sair escapado
	values := tripBody(1, 3)
	values["destination"] = "<script>alert(1)</script> Angra"
	if rec := postForm(t, h, "/trips", token, values); rec.Code != http.StatusSeeOther {
		t.Fatalf("criar viagem: %d %s", rec.Code, rec.Body)
	}
	body = getPage(t, h, "/", token).Body.String()
	if strings.Contains(body, "<script>alert(1)") || !strings.Contains(body, "&lt;script&gt;") {
		t.Error("o destino não foi escapado (XSS)")
	}
	if !strings.Contains(body, "Previsão completa") {
		t.Error("a viagem deveria aparecer com previsão completa")
	}

	// o id vem da API JSON, usando o mesmo JWT como Bearer
	trips := listTrips(t, h, token)
	if len(trips) != 1 {
		t.Fatalf("viagens = %d, want 1", len(trips))
	}
	if rec := postForm(t, h, "/trips/"+itoa(trips[0].ID)+"/delete", token, nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("excluir: %d", rec.Code)
	}
	if body := getPage(t, h, "/", token).Body.String(); !strings.Contains(body, "Nenhuma viagem") {
		t.Error("a viagem deveria ter sido excluída")
	}

	cleared := sessionCookie(t, postForm(t, h, "/logout", token, nil))
	if cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Errorf("logout não limpou o cookie: %+v", cleared)
	}
}

func TestPageLoginFailures(t *testing.T) {
	h := newRouter(t, 5)
	signup(t, h, "ana@x.com")

	tests := []struct{ name, email, password string }{
		{"senha errada", "ana@x.com", "outra-senha-1"},
		{"e-mail inexistente", "zzz@x.com", "senha-forte-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postForm(t, h, "/login", "", map[string]string{"email": tt.email, "password": tt.password})
			body := rec.Body.String()
			if rec.Code != http.StatusUnauthorized || !strings.Contains(body, "inválidos") {
				t.Errorf("status = %d", rec.Code)
			}
			if !strings.Contains(body, tt.email) {
				t.Error("o e-mail digitado deveria ser mantido no formulário")
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Error("login falho não pode criar cookie")
			}
		})
	}
}

func TestPageRegisterErrors(t *testing.T) {
	h := newRouter(t, 5)
	signup(t, h, "ana@x.com")

	tests := []struct {
		name, email, password string
		want                  int
		msg                   string
	}{
		{"e-mail inválido", "lixo", "senha-forte-1", 400, "E-mail inválido"},
		{"senha curta", "b@x.com", "curta", 400, "A senha deve ter"},
		{"e-mail repetido", "ana@x.com", "senha-forte-1", 409, "já está cadastrado"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postForm(t, h, "/register", "", map[string]string{"email": tt.email, "password": tt.password})
			if rec.Code != tt.want || !strings.Contains(rec.Body.String(), tt.msg) {
				t.Errorf("status = %d, body sem %q", rec.Code, tt.msg)
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Error("cadastro falho não pode criar cookie")
			}
		})
	}
}

func TestPageTripFormErrors(t *testing.T) {
	h := newRouter(t, 1)
	_, token := signup(t, h, "ana@x.com")

	atlantis := tripBody(1, 2)
	atlantis["destination"] = "Atlantis"
	missing := tripBody(1, 2)
	delete(missing, "endDate")

	tests := []struct {
		name   string
		values map[string]string
		want   int
		msg    string
	}{
		{"destino inexistente", atlantis, 422, "Não encontramos"},
		{"fim antes do início", tripBody(3, 1), 400, "Datas inválidas"},
		{"data ausente", missing, 400, "Informe as datas"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postForm(t, h, "/trips", token, tt.values)
			body := rec.Body.String()
			if rec.Code != tt.want || !strings.Contains(body, tt.msg) {
				t.Errorf("status = %d, body sem %q", rec.Code, tt.msg)
			}
			if !strings.Contains(body, tt.values["destination"]) {
				t.Error("o destino digitado deveria ser mantido no formulário")
			}
		})
	}

	if rec := postForm(t, h, "/trips", token, tripBody(1, 2)); rec.Code != http.StatusSeeOther {
		t.Fatalf("1ª viagem: %d", rec.Code)
	}
	rec := postForm(t, h, "/trips", token, tripBody(1, 2))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "limite") {
		t.Errorf("acima do limite: %d", rec.Code)
	}
}

func TestSessionCookieSecureOption(t *testing.T) {
	h := newRouterWith(t, 5, PageOptions{CookieSecure: true, CookieTTL: time.Hour})
	rec := postForm(t, h, "/register", "", map[string]string{"email": "ana@x.com", "password": "senha-forte-1"})
	cookie := sessionCookie(t, rec)
	if !cookie.Secure || cookie.MaxAge != 3600 {
		t.Errorf("cookie = %+v, want Secure e MaxAge=3600", cookie)
	}
}

func TestStaticFiles(t *testing.T) {
	h := newRouter(t, 5)
	tests := []struct {
		path string
		want int
	}{
		{"/static/trips.css", 200},
		{"/static/", 404}, // sem listagem de diretório
		{"/static/nao-existe.css", 404},
		{"/static/templates/layout.html", 404}, // templates não são servidos
		{"/static/favicon.svg", 200},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if rec := getPage(t, h, tt.path, ""); rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
