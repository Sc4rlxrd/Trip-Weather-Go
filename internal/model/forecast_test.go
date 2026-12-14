package model

import "testing"

func TestSignificantChange(t *testing.T) {
	base := DailyForecast{Date: day(t, "2026-09-25"), TempMax: 28, PrecipProbMax: 20, WindGustsMax: 30}
	with := func(mutate func(*DailyForecast)) []DailyForecast {
		f := base
		mutate(&f)
		return []DailyForecast{f}
	}
	newDay := DailyForecast{Date: day(t, "2026-09-26")}

	tests := []struct {
		name         string
		old, updated []DailyForecast
		want         bool
	}{
		{"sem previsão nova", []DailyForecast{base}, nil, false},
		{"primeira previsão", nil, []DailyForecast{base}, true},
		{"idênticas", []DailyForecast{base}, []DailyForecast{base}, false},
		{"variação pequena", []DailyForecast{base}, with(func(f *DailyForecast) { f.PrecipProbMax = 35; f.TempMax = 29 }), false},
		{"chuva muda muito", []DailyForecast{base}, with(func(f *DailyForecast) { f.PrecipProbMax = 60 }), true},
		{"temperatura muda muito", []DailyForecast{base}, with(func(f *DailyForecast) { f.TempMax = 33 }), true},
		{"rajada muda muito", []DailyForecast{base}, with(func(f *DailyForecast) { f.WindGustsMax = 55 }), true},
		{"dia novo entrou no horizonte", []DailyForecast{base}, []DailyForecast{base, newDay}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SignificantChange(tt.old, tt.updated); got != tt.want {
				t.Errorf("SignificantChange() = %v, want %v", got, tt.want)
			}
		})
	}
}
