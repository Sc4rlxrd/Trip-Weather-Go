package service

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
)

type stubWeather struct {
	geocodeErr    error
	forecastErr   error
	forecastCalls int
}

func (s *stubWeather) Geocode(context.Context, string) (model.Location, error) {
	if s.geocodeErr != nil {
		return model.Location{}, s.geocodeErr
	}
	return model.Location{City: "Angra dos Reis", State: "Rio de Janeiro", Country: "Brasil", Latitude: -23, Longitude: -44.3}, nil
}

func (s *stubWeather) Forecast(_ context.Context, _, _ float64, start, end time.Time) ([]model.DailyForecast, error) {
	s.forecastCalls++
	if s.forecastErr != nil {
		return nil, s.forecastErr
	}
	var out []model.DailyForecast
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		out = append(out, model.DailyForecast{Date: d, WeatherCode: 1})
	}
	return out, nil
}

var fixedNow = time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)

func day(offset int) time.Time {
	return time.Date(2026, 11, 28+offset, 0, 0, 0, 0, time.UTC)
}

func newTripService(t *testing.T, w WeatherProvider, max int) (*TripService, int64) {
	t.Helper()
	db, err := repository.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := repository.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	u := model.User{Email: "a@b.com", PasswordHash: "x", Role: model.RoleUser}
	if err := repository.NewUserRepo(db).Create(context.Background(), &u); err != nil {
		t.Fatal(err)
	}
	svc := NewTripService(repository.NewTripRepo(db), w, max)
	svc.now = func() time.Time { return fixedNow }
	return svc, u.ID
}

func TestTripServiceForecastStatus(t *testing.T) {
	tests := []struct {
		name        string
		start, end  time.Time
		forecastErr error
		want        model.ForecastStatus
		wantCalls   int
	}{
		{"dentro do horizonte", day(1), day(3), nil, model.ForecastAvailable, 1},
		{"termina depois do horizonte", day(10), day(25), nil, model.ForecastPartial, 1},
		{"começa depois do horizonte", day(20), day(22), nil, model.ForecastUnavailable, 0},
		{"falha ao buscar previsão", day(1), day(3), errors.New("boom"), model.ForecastUnavailable, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &stubWeather{forecastErr: tt.forecastErr}
			svc, uid := newTripService(t, w, 5)

			trip, err := svc.Create(context.Background(), uid, CreateTripInput{
				Destination: "Angra dos Reis, RJ", StartDate: tt.start, EndDate: tt.end, DepartureTime: "22:00"})
			if err != nil {
				t.Fatal(err)
			}
			if trip.Status != tt.want || w.forecastCalls != tt.wantCalls {
				t.Errorf("status = %s (want %s), calls = %d (want %d)", trip.Status, tt.want, w.forecastCalls, tt.wantCalls)
			}
		})
	}
}

func TestTripServiceValidation(t *testing.T) {
	tests := []struct {
		name       string
		dest       string
		start, end time.Time
		departure  string
		geocodeErr error
		wantErr    error
	}{
		{"destino vazio", "  ", day(1), day(2), "22:00", nil, ErrInvalidDestination},
		{"destino enorme", strings.Repeat("a", 101), day(1), day(2), "22:00", nil, ErrInvalidDestination},
		{"fim antes do início", "Rio", day(3), day(1), "22:00", nil, ErrInvalidDates},
		{"início no passado", "Rio", day(-1), day(2), "22:00", nil, ErrInvalidDates},
		{"viagem longa demais", "Rio", day(1), day(40), "22:00", nil, ErrInvalidDates},
		{"horário inválido", "Rio", day(1), day(2), "9h", nil, ErrInvalidDeparture},
		{"destino inexistente", "Atlantis", day(1), day(2), "22:00", model.ErrLocationNotFound, model.ErrLocationNotFound},
		{"provedor fora do ar", "Rio", day(1), day(2), "22:00", errors.New("timeout"), ErrUpstream},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, uid := newTripService(t, &stubWeather{geocodeErr: tt.geocodeErr}, 5)
			_, err := svc.Create(context.Background(), uid, CreateTripInput{
				Destination: tt.dest, StartDate: tt.start, EndDate: tt.end, DepartureTime: tt.departure})
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestTripServiceLimit(t *testing.T) {
	svc, uid := newTripService(t, &stubWeather{}, 2)
	in := CreateTripInput{Destination: "Rio", StartDate: day(1), EndDate: day(2), DepartureTime: "08:00"}

	for range 2 {
		if _, err := svc.Create(context.Background(), uid, in); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Create(context.Background(), uid, in); !errors.Is(err, ErrTripLimitReached) {
		t.Errorf("3ª viagem: err = %v, want ErrTripLimitReached", err)
	}
}
