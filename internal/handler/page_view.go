package handler

import (
	"fmt"
	"strings"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

type dayView struct {
	Date, Emoji, Summary, TempMin, TempMax, Precip, Wind, Gusts string
	Rain                                                        int
}

type tripView struct {
	ID                                   int64
	Destination, Place, Dates, Departure string
	StatusLabel, StatusClass             string
	Days                                 []dayView
}

type tripForm struct{ Destination, StartDate, EndDate, DepartureTime string }

type pageData struct {
	Title    string
	LoggedIn bool
	Error    string
	Email    string
	Trips    []tripView
	Form     tripForm
	Today    string
}

var weekdays = [...]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}

func toTripView(t model.Trip) tripView {
	v := tripView{
		ID:          t.ID,
		Destination: t.Destination,
		Place:       joinNonEmpty(" - ", t.City, t.State, t.Country),
		Dates:       t.StartDate.Format("02/01/2006") + " → " + t.EndDate.Format("02/01/2006"),
		Departure:   t.DepartureTime,
		Days:        make([]dayView, 0, len(t.Forecasts)),
	}
	v.StatusLabel, v.StatusClass = statusView(t.Status)
	for _, f := range t.Forecasts {
		emoji, summary := weatherInfo(f.WeatherCode)
		v.Days = append(v.Days, dayView{
			Date:    weekdays[f.Date.Weekday()] + " " + f.Date.Format("02/01"),
			Emoji:   emoji,
			Summary: summary,
			TempMin: fmt.Sprintf("%.0f", f.TempMin),
			TempMax: fmt.Sprintf("%.0f", f.TempMax),
			Rain:    f.PrecipProbMax,
			Precip:  decimal(f.PrecipSum),
			Wind:    fmt.Sprintf("%.0f", f.WindSpeedMax),
			Gusts:   fmt.Sprintf("%.0f", f.WindGustsMax),
		})
	}
	return v
}

func statusView(s model.ForecastStatus) (label, class string) {
	switch s {
	case model.ForecastAvailable:
		return "Previsão completa", "ok"
	case model.ForecastPartial:
		return "Previsão parcial", "partial"
	default:
		return "Sem previsão", "none"
	}
}

func decimal(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}

func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}

// weatherInfo traduz os códigos WMO usados pelo Open-Meteo.
func weatherInfo(code int) (emoji, text string) {
	switch {
	case code == 0:
		return "☀️", "Céu limpo"
	case code == 1:
		return "🌤️", "Predominantemente limpo"
	case code == 2:
		return "⛅", "Parcialmente nublado"
	case code == 3:
		return "☁️", "Nublado"
	case code == 45 || code == 48:
		return "🌫️", "Neblina"
	case code >= 51 && code <= 57:
		return "🌦️", "Garoa"
	case code >= 61 && code <= 67:
		return "🌧️", "Chuva"
	case code >= 71 && code <= 77:
		return "❄️", "Neve"
	case code >= 80 && code <= 82:
		return "🌦️", "Pancadas de chuva"
	case code == 85 || code == 86:
		return "🌨️", "Pancadas de neve"
	case code >= 95 && code <= 99:
		return "⛈️", "Trovoadas"
	default:
		return "🌡️", "Sem descrição"
	}
}
