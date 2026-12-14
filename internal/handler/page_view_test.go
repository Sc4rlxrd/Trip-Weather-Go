package handler

import (
	"testing"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

func TestWeatherInfo(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{0, "Céu limpo"}, {3, "Nublado"}, {61, "Chuva"}, {80, "Pancadas de chuva"},
		{95, "Trovoadas"}, {999, "Sem descrição"},
	}
	for _, tt := range tests {
		if _, got := weatherInfo(tt.code); got != tt.want {
			t.Errorf("weatherInfo(%d) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestToTripView(t *testing.T) {
	day := func(s string) time.Time { d, _ := time.Parse(time.DateOnly, s); return d }
	trip := model.Trip{
		ID: 3, Destination: "Angra dos Reis, RJ", City: "Angra dos Reis", State: "Rio de Janeiro", Country: "Brasil",
		StartDate: day("2026-12-05"), EndDate: day("2026-12-07"), DepartureTime: "22:00",
		Status: model.ForecastPartial,
		Forecasts: []model.DailyForecast{{
			Date: day("2026-12-05"), WeatherCode: 61, TempMin: 21.4, TempMax: 28.6,
			PrecipProbMax: 80, PrecipSum: 12.44, WindSpeedMax: 8.3, WindGustsMax: 25.9,
		}},
	}

	v := toTripView(trip)
	if v.Place != "Angra dos Reis - Rio de Janeiro - Brasil" || v.Dates != "05/12/2026 → 07/12/2026" ||
		v.StatusLabel != "Previsão parcial" || v.StatusClass != "partial" {
		t.Errorf("view = %+v", v)
	}
	want := dayView{
		Date: "sáb 05/12", Emoji: "🌧️", Summary: "Chuva", TempMin: "21", TempMax: "29",
		Rain: 80, Precip: "12,4", Wind: "8", Gusts: "26",
	}
	if len(v.Days) != 1 || v.Days[0] != want {
		t.Errorf("day = %+v, want %+v", v.Days, want)
	}
}
