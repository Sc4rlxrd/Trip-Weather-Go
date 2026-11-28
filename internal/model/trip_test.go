package model

import (
	"testing"
	"time"
)

func day(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatalf("data inválida %q: %v", s, err)
	}
	return d
}

func TestTripComputeStatus(t *testing.T) {
	tests := []struct {
		name string
		days []string
		want ForecastStatus
	}{
		{"sem previsão", nil, ForecastUnavailable},
		{"previsão completa", []string{"2026-09-25", "2026-09-26", "2026-09-27"}, ForecastAvailable},
		{"previsão parcial", []string{"2026-09-25"}, ForecastPartial},
		{"ignora dias fora da viagem", []string{"2026-09-24", "2026-09-28"}, ForecastUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trip := Trip{StartDate: day(t, "2026-09-25"), EndDate: day(t, "2026-09-27")}
			for _, s := range tt.days {
				trip.Forecasts = append(trip.Forecasts, DailyForecast{Date: day(t, s)})
			}
			if got := trip.ComputeStatus(); got != tt.want {
				t.Errorf("ComputeStatus() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestForecastsChanged(t *testing.T) {
	base := DailyForecast{Date: day(t, "2026-09-25"), WeatherCode: 1, TempMax: 28.5, PrecipProbMax: 20}
	rainier := base
	rainier.PrecipProbMax = 80

	tests := []struct {
		name         string
		old, updated []DailyForecast
		want         bool
	}{
		{"iguais", []DailyForecast{base}, []DailyForecast{base}, false},
		{"valor mudou", []DailyForecast{base}, []DailyForecast{rainier}, true},
		{"tamanho diferente", []DailyForecast{base}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ForecastsChanged(tt.old, tt.updated); got != tt.want {
				t.Errorf("ForecastsChanged() = %v, want %v", got, tt.want)
			}
		})
	}
}
