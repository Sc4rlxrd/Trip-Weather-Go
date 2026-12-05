package service

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
)

type funcWeather struct {
	forecast func(start, end time.Time) ([]model.DailyForecast, error)
}

func (funcWeather) Geocode(context.Context, string) (model.Location, error) {
	return model.Location{City: "Angra dos Reis", State: "Rio de Janeiro", Country: "Brasil", Latitude: -23, Longitude: -44.3}, nil
}

func (f funcWeather) Forecast(_ context.Context, _, _ float64, start, end time.Time) ([]model.DailyForecast, error) {
	return f.forecast(start, end)
}

func daily(start, end time.Time, precip int) []model.DailyForecast {
	var out []model.DailyForecast
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		out = append(out, model.DailyForecast{Date: d, WeatherCode: 1, TempMax: 28, PrecipProbMax: precip})
	}
	return out
}

func withPrecip(precip int) funcWeather {
	return funcWeather{forecast: func(s, e time.Time) ([]model.DailyForecast, error) { return daily(s, e, precip), nil }}
}

type recorder struct {
	mu   sync.Mutex
	msgs []Notification
}

func (r *recorder) Notify(n Notification) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.msgs = append(r.msgs, n)
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.msgs)
}

type updaterEnv struct {
	repo   *repository.TripRepo
	trips  *TripService
	userID int64
}

func newUpdaterEnv(t *testing.T, maxTrips int) updaterEnv {
	t.Helper()
	ctx := context.Background()
	db, err := repository.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := repository.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	u := model.User{Email: "a@b.com", PasswordHash: "x", Role: model.RoleUser}
	if err := repository.NewUserRepo(db).Create(ctx, &u); err != nil {
		t.Fatal(err)
	}

	repo := repository.NewTripRepo(db)
	svc := NewTripService(repo, withPrecip(10), maxTrips) // previsão inicial: 10% de chuva
	svc.now = func() time.Time { return fixedNow }
	return updaterEnv{repo: repo, trips: svc, userID: u.ID}
}

func (e updaterEnv) createTrip(t *testing.T) {
	t.Helper()
	_, err := e.trips.Create(context.Background(), e.userID, CreateTripInput{
		Destination: "Angra dos Reis, RJ", StartDate: day(1), EndDate: day(3), DepartureTime: "22:00"})
	if err != nil {
		t.Fatal(err)
	}
}

func newUpdater(e updaterEnv, w WeatherProvider, n Notifier, workers int) *ForecastUpdater {
	u := NewForecastUpdater(e.repo, w, n, workers)
	u.now = func() time.Time { return fixedNow }
	return u
}

func TestForecastUpdaterDetectsChanges(t *testing.T) {
	ctx := context.Background()
	env := newUpdaterEnv(t, 5)
	env.createTrip(t)
	rec := &recorder{}
	up := newUpdater(env, withPrecip(80), rec, 3)

	sum, err := up.UpdateAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum != (UpdateSummary{Checked: 1, Updated: 1, Notified: 1}) {
		t.Errorf("1ª rodada: %+v", sum)
	}
	trips, _ := env.repo.ListByUser(ctx, env.userID)
	if got := trips[0].Forecasts[0].PrecipProbMax; got != 80 {
		t.Errorf("previsão guardada = %d%%, want 80%%", got)
	}

	sum, err = up.UpdateAll(ctx) // mesmo dado: nada a fazer
	if err != nil {
		t.Fatal(err)
	}
	if sum.Updated != 0 || sum.Notified != 0 || rec.count() != 1 {
		t.Errorf("2ª rodada: %+v, notificações = %d", sum, rec.count())
	}
}

func TestForecastUpdaterKeepsStoredDataOnFailure(t *testing.T) {
	ctx := context.Background()
	env := newUpdaterEnv(t, 5)
	env.createTrip(t)
	failing := funcWeather{forecast: func(_, _ time.Time) ([]model.DailyForecast, error) {
		return nil, errors.New("boom")
	}}

	sum, err := newUpdater(env, failing, &recorder{}, 3).UpdateAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Failed != 1 || sum.Updated != 0 {
		t.Errorf("summary = %+v", sum)
	}
	trips, _ := env.repo.ListByUser(ctx, env.userID)
	if len(trips[0].Forecasts) != 3 || trips[0].Forecasts[0].PrecipProbMax != 10 {
		t.Errorf("a previsão guardada foi alterada: %+v", trips[0].Forecasts)
	}
}

func TestForecastUpdaterLimitsConcurrency(t *testing.T) {
	env := newUpdaterEnv(t, 10)
	for range 7 {
		env.createTrip(t)
	}

	var inFlight, maxSeen atomic.Int32
	slow := funcWeather{forecast: func(s, e time.Time) ([]model.DailyForecast, error) {
		cur := inFlight.Add(1)
		defer inFlight.Add(-1)
		for {
			old := maxSeen.Load()
			if cur <= old || maxSeen.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		return daily(s, e, 80), nil
	}}

	sum, err := newUpdater(env, slow, &recorder{}, 3).UpdateAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Checked != 7 || sum.Updated != 7 {
		t.Errorf("summary = %+v", sum)
	}
	if got := maxSeen.Load(); got > 3 || got < 2 {
		t.Errorf("máximo de chamadas simultâneas = %d, want entre 2 e 3", got)
	}
}
