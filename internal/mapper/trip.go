package mapper

import (
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/dto"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

func TripToResponse(t model.Trip) dto.TripResponse {
	forecasts := make([]dto.DailyForecastResponse, 0, len(t.Forecasts)) // [] e não null no JSON
	for _, f := range t.Forecasts {
		forecasts = append(forecasts, dto.DailyForecastResponse{
			Date: f.Date.Format(time.DateOnly), WeatherCode: f.WeatherCode,
			TempMax: f.TempMax, TempMin: f.TempMin, PrecipProbMax: f.PrecipProbMax,
			PrecipSum: f.PrecipSum, WindSpeedMax: f.WindSpeedMax, WindGustsMax: f.WindGustsMax,
		})
	}
	return dto.TripResponse{
		ID: t.ID, Destination: t.Destination, City: t.City, State: t.State, Country: t.Country,
		StartDate: t.StartDate.Format(time.DateOnly), EndDate: t.EndDate.Format(time.DateOnly),
		DepartureTime: t.DepartureTime, ForecastStatus: string(t.Status), Forecasts: forecasts,
	}
}

func TripsToResponse(trips []model.Trip) []dto.TripResponse {
	out := make([]dto.TripResponse, 0, len(trips))
	for _, t := range trips {
		out = append(out, TripToResponse(t))
	}
	return out
}
