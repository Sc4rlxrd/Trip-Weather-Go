package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/dto"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/service"
)

type fakeWeather struct{}

func (fakeWeather) Geocode(_ context.Context, dest string) (model.Location, error) {
	if strings.Contains(dest, "Atlantis") {
		return model.Location{}, model.ErrLocationNotFound
	}
	return model.Location{City: "Angra dos Reis", State: "Rio de Janeiro", Country: "Brasil", Latitude: -23, Longitude: -44.3}, nil
}

func (fakeWeather) Forecast(_ context.Context, _, _ float64, start, end time.Time) ([]model.DailyForecast, error) {
	var out []model.DailyForecast
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		out = append(out, model.DailyForecast{Date: d, WeatherCode: 1, TempMax: 30})
	}
	return out, nil
}

const adminEmail, adminPassword = "admin@x.com", "admin-password-12"

func newRouter(t *testing.T, maxTrips int) http.Handler {
	t.Helper()
	return newRouterWith(t, maxTrips, PageOptions{})
}

func newRouterWith(t *testing.T, maxTrips int, opts PageOptions) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := repository.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := repository.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}

	tokens := auth.NewTokenService(strings.Repeat("s", 32), time.Hour)
	authSvc := service.NewAuthService(repository.NewUserRepo(db), tokens)
	tripSvc := service.NewTripService(repository.NewTripRepo(db), fakeWeather{}, maxTrips)
	if _, err := authSvc.EnsureAdmin(context.Background(), adminEmail, adminPassword); err != nil {
		t.Fatal(err)
	}

	pages, err := NewPageHandler(authSvc, tripSvc, opts)
	if err != nil {
		t.Fatal(err)
	}
	return NewRouter(Deps{
		Auth: NewAuthHandler(authSvc), Trips: NewTripHandler(tripSvc),
		Admin: NewAdminHandler(tripSvc), Pages: pages, Tokens: tokens,
	})
}

func do(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func login(t *testing.T, h http.Handler, email, password string) string {
	t.Helper()
	rec := do(t, h, "POST", "/api/auth/login", "", map[string]string{"email": email, "password": password})
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", email, rec.Code, rec.Body)
	}
	var resp dto.TokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp.Token
}

func signup(t *testing.T, h http.Handler, email string) (int64, string) {
	t.Helper()
	rec := do(t, h, "POST", "/api/auth/register", "", map[string]string{"email": email, "password": "senha-forte-1"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register %s: %d %s", email, rec.Code, rec.Body)
	}
	var u dto.UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &u); err != nil {
		t.Fatal(err)
	}
	return u.ID, login(t, h, email, "senha-forte-1")
}

func tripBody(startOffset, endOffset int) map[string]string {
	day := func(o int) string { return time.Now().UTC().AddDate(0, 0, o).Format(time.DateOnly) }
	return map[string]string{
		"destination": "Angra dos Reis, RJ", "startDate": day(startOffset),
		"endDate": day(endOffset), "departureTime": "22:00",
	}
}

func listTrips(t *testing.T, h http.Handler, token string) []dto.TripResponse {
	t.Helper()
	rec := do(t, h, "GET", "/api/trips", token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	var trips []dto.TripResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &trips); err != nil {
		t.Fatal(err)
	}
	return trips
}

func TestAuthRequired(t *testing.T) {
	h := newRouter(t, 5)
	for _, token := range []string{"", "lixo", "Bearer"} {
		if rec := do(t, h, "GET", "/api/trips", token, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("token %q: status = %d, want 401", token, rec.Code)
		}
	}
}

func TestTripFlowAndIsolation(t *testing.T) {
	h := newRouter(t, 5)
	_, alice := signup(t, h, "alice@x.com")
	_, bob := signup(t, h, "bob@x.com")

	rec := do(t, h, "POST", "/api/trips", alice, tripBody(1, 3))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var created dto.TripResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ForecastStatus != "AVAILABLE" || len(created.Forecasts) != 3 {
		t.Errorf("created = %+v", created)
	}

	if got := listTrips(t, h, alice); len(got) != 1 {
		t.Errorf("alice vê %d viagens, want 1", len(got))
	}
	if got := listTrips(t, h, bob); len(got) != 0 {
		t.Errorf("bob vê %d viagens de outro usuário", len(got))
	}

	path := "/api/trips/" + itoa(created.ID)
	if rec := do(t, h, "DELETE", path, bob, nil); rec.Code != http.StatusNotFound {
		t.Errorf("bob deletando viagem da alice: %d, want 404", rec.Code)
	}
	if rec := do(t, h, "DELETE", path, alice, nil); rec.Code != http.StatusNoContent {
		t.Errorf("alice deletando a própria: %d, want 204", rec.Code)
	}
	if got := listTrips(t, h, alice); len(got) != 0 {
		t.Errorf("sobraram %d viagens", len(got))
	}
}

func TestTripCreateErrors(t *testing.T) {
	h := newRouter(t, 1)
	_, token := signup(t, h, "alice@x.com")

	atlantis := tripBody(1, 2)
	atlantis["destination"] = "Atlantis"
	badFormat := tripBody(1, 2)
	badFormat["startDate"] = "28/12/2026"

	tests := []struct {
		name string
		body any
		want int
	}{
		{"formato de data inválido", badFormat, http.StatusBadRequest},
		{"fim antes do início", tripBody(3, 1), http.StatusBadRequest},
		{"destino inexistente", atlantis, http.StatusUnprocessableEntity},
		{"corpo vazio", map[string]string{}, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := do(t, h, "POST", "/api/trips", token, tt.body); rec.Code != tt.want {
				t.Errorf("status = %d, want %d (%s)", rec.Code, tt.want, rec.Body)
			}
		})
	}

	if rec := do(t, h, "POST", "/api/trips", token, tripBody(1, 2)); rec.Code != http.StatusCreated {
		t.Fatalf("1ª viagem: %d", rec.Code)
	}
	if rec := do(t, h, "POST", "/api/trips", token, tripBody(1, 2)); rec.Code != http.StatusConflict {
		t.Errorf("acima do limite: %d, want 409", rec.Code)
	}
}

func TestAdminDeletesAllTripsOfUser(t *testing.T) {
	h := newRouter(t, 5)
	aliceID, alice := signup(t, h, "alice@x.com")
	_, bob := signup(t, h, "bob@x.com")
	for range 2 {
		do(t, h, "POST", "/api/trips", alice, tripBody(1, 2))
	}
	do(t, h, "POST", "/api/trips", bob, tripBody(1, 2))

	path := "/api/admin/users/" + itoa(aliceID) + "/trips"

	if rec := do(t, h, "DELETE", path, alice, nil); rec.Code != http.StatusForbidden {
		t.Errorf("usuário comum no endpoint de admin: %d, want 403", rec.Code)
	}
	if rec := do(t, h, "DELETE", path, "", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem token: %d, want 401", rec.Code)
	}

	admin := login(t, h, adminEmail, adminPassword)
	rec := do(t, h, "DELETE", path, admin, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin: %d %s", rec.Code, rec.Body)
	}
	var resp dto.DeletedResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Deleted != 2 {
		t.Errorf("resp = %+v, err = %v, want deleted=2", resp, err)
	}

	if got := listTrips(t, h, alice); len(got) != 0 {
		t.Errorf("alice ainda tem %d viagens", len(got))
	}
	if got := listTrips(t, h, bob); len(got) != 1 {
		t.Errorf("bob deveria manter 1 viagem, tem %d", len(got))
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
