package model

import (
	"time"
)

type Trip struct {
	ID            int64
	UserID        int64
	Destination   string
	City          string
	State         string
	Country       string
	Latitude      float64
	Longitude     float64
	StartDate     time.Time // meia-noite UTC
	EndDate       time.Time
	DepartureTime string // "HH:MM"
	Status        ForecastStatus
	Forecasts     []DailyForecast
}

func (t Trip) Days() int {
	return int(t.EndDate.Sub(t.StartDate).Hours()/24) + 1
}

func (t Trip) ComputeStatus() ForecastStatus {
	covered := 0

	for _, f := range t.Forecasts {
		if !f.Date.Before(t.StartDate) && !f.Date.After(t.EndDate) {
			covered++
		}
	}
	switch {
	case covered == 0:
		return ForecastUnavailable
	case covered >= t.Days():
		return ForecastAvailable
	default:
		return ForecastPartial
	}
}
