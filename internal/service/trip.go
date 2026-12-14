package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
)

const (
	DefaultMaxTripsPerUser = 20
	maxTripDays            = 30
	forecastHorizonDays    = 15 // o Open-Meteo prevê até hoje + 15 dias
)

var (
	ErrInvalidDestination = errors.New("trip: destination is required (max 100 characters)")
	ErrInvalidDates       = errors.New("trip: invalid dates (start in the past, end before start or longer than 30 days)")
	ErrInvalidDeparture   = errors.New("trip: departure time must be HH:MM")
	ErrTripLimitReached   = errors.New("trip: trip limit reached")
	ErrUpstream           = errors.New("trip: weather provider unavailable")
	ErrTripNotFound       = repository.ErrNotFound
)

// Interfaces no consumidor: o openmeteo.Client e o TripRepo só as implementam.
type WeatherProvider interface {
	Geocode(ctx context.Context, destination string) (model.Location, error)
	Forecast(ctx context.Context, lat, lon float64, start, end time.Time) ([]model.DailyForecast, error)
}

type TripStore interface {
	Create(ctx context.Context, t *model.Trip) error
	ListByUser(ctx context.Context, userID int64) ([]model.Trip, error)
	Delete(ctx context.Context, userID, id int64) error
	DeleteAllByUser(ctx context.Context, userID int64) (int64, error)
	CountByUser(ctx context.Context, userID int64) (int, error)
}

type CreateTripInput struct {
	Destination   string
	StartDate     time.Time // meia-noite UTC
	EndDate       time.Time
	DepartureTime string // "HH:MM"
}

type TripService struct {
	trips      TripStore
	weather    WeatherProvider
	maxPerUser int
	notifier   Notifier
	now        func() time.Time
}

func NewTripService(trips TripStore, weather WeatherProvider, maxPerUser int) *TripService {
	return &TripService{trips: trips, weather: weather, maxPerUser: maxPerUser,
		notifier: NopNotifier{}, now: time.Now}
}

// WithNotifier liga as notificações sem mudar a assinatura do construtor.
func (s *TripService) WithNotifier(n Notifier) *TripService {
	s.notifier = n
	return s
}

func (s *TripService) Create(ctx context.Context, userID int64, in CreateTripInput) (model.Trip, error) {
	dest := strings.TrimSpace(in.Destination)
	if dest == "" || utf8.RuneCountInString(dest) > 100 {
		return model.Trip{}, ErrInvalidDestination
	}
	if _, err := time.Parse("15:04", in.DepartureTime); err != nil {
		return model.Trip{}, ErrInvalidDeparture
	}
	days := int(in.EndDate.Sub(in.StartDate).Hours()/24) + 1
	if in.EndDate.Before(in.StartDate) || in.StartDate.Before(dateOf(s.now())) || days > maxTripDays {
		return model.Trip{}, ErrInvalidDates
	}

	// Check-then-insert: com uma conexão SQLite e uso pessoal o risco de corrida é desprezível.
	count, err := s.trips.CountByUser(ctx, userID)
	if err != nil {
		return model.Trip{}, err
	}
	if count >= s.maxPerUser {
		return model.Trip{}, ErrTripLimitReached
	}

	loc, err := s.weather.Geocode(ctx, dest)
	switch {
	case errors.Is(err, model.ErrLocationNotFound):
		return model.Trip{}, err
	case err != nil:
		return model.Trip{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	trip := model.Trip{
		UserID: userID, Destination: dest,
		City: loc.City, State: loc.State, Country: loc.Country,
		Latitude: loc.Latitude, Longitude: loc.Longitude,
		StartDate: in.StartDate, EndDate: in.EndDate, DepartureTime: in.DepartureTime,
	}
	trip.Forecasts = s.fetchForecasts(ctx, trip)
	trip.Status = trip.ComputeStatus()

	if err := s.trips.Create(ctx, &trip); err != nil {
		return model.Trip{}, err
	}
	s.notifier.Notify(Notification{Text: newTripMessage(trip)})
	return trip, nil
}

func (s *TripService) List(ctx context.Context, userID int64) ([]model.Trip, error) {
	return s.trips.ListByUser(ctx, userID)
}

func (s *TripService) Delete(ctx context.Context, userID, id int64) error {
	return s.trips.Delete(ctx, userID, id)
}

// DeleteAllByUser é operação de admin; idempotente (devolve 0 se não houver viagens).
func (s *TripService) DeleteAllByUser(ctx context.Context, userID int64) (int64, error) {
	return s.trips.DeleteAllByUser(ctx, userID)
}

func (s *TripService) fetchForecasts(ctx context.Context, t model.Trip) []model.DailyForecast {
	forecasts, err := loadForecasts(ctx, s.weather, s.now(), t)
	if err != nil {
		slog.Warn("forecast unavailable, saving trip without it", "err", err)
		return nil
	}
	return forecasts
}

// loadForecasts limita a janela ao horizonte do provedor; fora dele não há o que buscar.
func loadForecasts(ctx context.Context, w WeatherProvider, now time.Time, t model.Trip) ([]model.DailyForecast, error) {
	horizon := dateOf(now).AddDate(0, 0, forecastHorizonDays)
	if t.StartDate.After(horizon) {
		return nil, nil
	}
	end := t.EndDate
	if end.After(horizon) {
		end = horizon
	}
	return w.Forecast(ctx, t.Latitude, t.Longitude, t.StartDate, end)
}

func dateOf(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
