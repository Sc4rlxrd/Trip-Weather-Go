package model

import (
	"math"
	"slices"
	"time"
)

const (
	significantPrecipProbDelta = 30   // pontos percentuais
	significantTempDelta       = 4.0  // °C
	significantGustsDelta      = 20.0 // km/h
)

type DailyForecast struct {
	Date          time.Time
	WeatherCode   int
	TempMax       float64
	TempMin       float64
	PrecipProbMax int
	PrecipSum     float64
	WindSpeedMax  float64
	WindGustsMax  float64
}

func (f DailyForecast) Equal(o DailyForecast) bool {
	return f.Date.Equal(o.Date) &&
		f.WeatherCode == o.WeatherCode &&
		f.TempMax == o.TempMax &&
		f.TempMin == o.TempMin &&
		f.PrecipProbMax == o.PrecipProbMax &&
		f.PrecipSum == o.PrecipSum &&
		f.WindSpeedMax == o.WindSpeedMax &&
		f.WindGustsMax == o.WindGustsMax
}

func ForecastsChanged(old, updated []DailyForecast) bool {
	return !slices.EqualFunc(old, updated, DailyForecast.Equal)
}

// SignificantChange diz se a previsão nova merece notificação.
func SignificantChange(old, updated []DailyForecast) bool {
	if len(updated) == 0 {
		return false
	}
	if len(old) == 0 {
		return true // primeira previsão disponível
	}
	prev := make(map[string]DailyForecast, len(old))
	for _, f := range old {
		prev[f.Date.Format(time.DateOnly)] = f
	}
	for _, n := range updated {
		o, ok := prev[n.Date.Format(time.DateOnly)]
		if !ok ||
			absInt(n.PrecipProbMax-o.PrecipProbMax) >= significantPrecipProbDelta ||
			math.Abs(n.TempMax-o.TempMax) >= significantTempDelta ||
			math.Abs(n.WindGustsMax-o.WindGustsMax) >= significantGustsDelta {
			return true
		}
	}
	return false
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

