package model

import (
	"slices"
	"time"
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
