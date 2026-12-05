package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

type ForecastStore interface {
	ListActive(ctx context.Context, today time.Time) ([]model.Trip, error)
	ReplaceForecasts(ctx context.Context, tripID int64, status model.ForecastStatus, forecasts []model.DailyForecast) error
}

type UpdateSummary struct {
	Checked, Updated, Notified, Failed int
}

type ForecastUpdater struct {
	store    ForecastStore
	weather  WeatherProvider
	notifier Notifier
	workers  int
	now      func() time.Time
}

func NewForecastUpdater(store ForecastStore, weather WeatherProvider, notifier Notifier, workers int) *ForecastUpdater {
	return &ForecastUpdater{store: store, weather: weather, notifier: notifier, workers: max(workers, 1), now: time.Now}
}

type outcome struct {
	updated, notified bool
	err               error
}

// UpdateAll atualiza as viagens ativas com um pool de workers. Uma falha numa viagem
// não afeta as outras nem apaga a previsão que já estava guardada.
func (u *ForecastUpdater) UpdateAll(ctx context.Context) (UpdateSummary, error) {
	trips, err := u.store.ListActive(ctx, dateOf(u.now()))
	if err != nil {
		return UpdateSummary{}, err
	}

	jobs := make(chan model.Trip)
	results := make(chan outcome, len(trips)) // com buffer: os workers nunca bloqueiam ao responder

	var wg sync.WaitGroup
	for range min(u.workers, len(trips)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				results <- u.updateTrip(ctx, t)
			}
		}()
	}

feed:
	for _, t := range trips {
		select {
		case jobs <- t:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	wg.Wait()
	close(results)

	var sum UpdateSummary
	for r := range results {
		sum.Checked++
		switch {
		case r.err != nil:
			sum.Failed++
		case r.updated:
			sum.Updated++
			if r.notified {
				sum.Notified++
			}
		}
	}
	return sum, ctx.Err()
}

func (u *ForecastUpdater) updateTrip(ctx context.Context, t model.Trip) outcome {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	fresh, err := loadForecasts(ctx, u.weather, u.now(), t)
	if err != nil {
		slog.Warn("forecast refresh failed", "trip_id", t.ID, "err", err)
		return outcome{err: err}
	}

	candidate := t
	candidate.Forecasts = fresh
	status := candidate.ComputeStatus()
	if status == t.Status && !model.ForecastsChanged(t.Forecasts, fresh) {
		return outcome{}
	}

	if err := u.store.ReplaceForecasts(ctx, t.ID, status, fresh); err != nil {
		slog.Error("saving refreshed forecast failed", "trip_id", t.ID, "err", err)
		return outcome{err: err}
	}

	out := outcome{updated: true}
	if model.SignificantChange(t.Forecasts, fresh) {
		u.notifier.Notify(Notification{Text: forecastChangedMessage(t, status, fresh)})
		out.notified = true
	}
	return out
}
