package model

type ForecastStatus string

const (
	ForecastAvailable   ForecastStatus = "AVAILABLE"
	ForecastPartial     ForecastStatus = "PARTIAL"
	ForecastUnavailable ForecastStatus = "UNAVAILABLE"
)
