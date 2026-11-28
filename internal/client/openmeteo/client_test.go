package openmeteo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New(srv.Client(), srv.URL, srv.URL)
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestGeocode(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		body         string
		wantCity     string
		wantNotFound bool
		wantErr      bool
	}{
		{"encontrado", 200, `{"results":[{"name":"Angra dos Reis","latitude":-23.0,"longitude":-44.3,"country":"Brasil","admin1":"Rio de Janeiro"}]}`, "Angra dos Reis", false, false},
		{"sem resultados", 200, `{}`, "", true, false},
		{"erro do servidor", 500, `{"reason":"boom"}`, "", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, respond(tt.status, tt.body))
			loc, err := c.Geocode(context.Background(), "Angra dos Reis, RJ")

			switch {
			case tt.wantNotFound:
				if !errors.Is(err, ErrLocationNotFound) {
					t.Fatalf("err = %v, want ErrLocationNotFound", err)
				}
			case tt.wantErr:
				if err == nil {
					t.Fatal("esperava erro")
				}
			default:
				if err != nil {
					t.Fatalf("erro inesperado: %v", err)
				}
				if loc.City != tt.wantCity || loc.State != "Rio de Janeiro" {
					t.Errorf("loc = %+v", loc)
				}
			}
		})
	}
}

func TestForecastSkipsDaysWithoutData(t *testing.T) {
	const body = `{"daily":{"time":["2026-09-25","2026-09-26"],
		"weather_code":[61,null],"temperature_2m_max":[28.5,null],"temperature_2m_min":[21.0,null],
		"precipitation_probability_max":[80,null],"precipitation_sum":[12.4,null],
		"wind_speed_10m_max":[18.2,null],"wind_gusts_10m_max":[35.0,null]}}`

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("start_date"); got != "2026-09-25" {
			t.Errorf("start_date = %q", got)
		}
		respond(200, body)(w, r)
	})

	start := time.Date(2026, 9, 25, 0, 0, 0, 0, time.UTC)
	got, err := c.Forecast(context.Background(), -23.0, -44.3, start, start.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1 (dia com null deve ser ignorado)", len(got))
	}
	if f := got[0]; f.WeatherCode != 61 || f.TempMax != 28.5 || f.PrecipProbMax != 80 || !f.Date.Equal(start) {
		t.Errorf("forecast = %+v", f)
	}
}

func TestForecastAPIError(t *testing.T) {
	c := newTestClient(t, respond(400, `{"error":true,"reason":"fora do horizonte"}`))
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := c.Forecast(context.Background(), 0, 0, start, start); err == nil {
		t.Fatal("esperava erro")
	}
}
