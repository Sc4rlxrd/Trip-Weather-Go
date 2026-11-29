package dto

type ErrorResponse struct {
	Error string `json:"error"`
}

type TokenResponse struct {
	Token     string `json:"token"`
	TokenType string `json:"tokenType"`
}

type UserResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type DeletedResponse struct {
	Deleted int64 `json:"deleted"`
}

type DailyForecastResponse struct {
	Date          string  `json:"date"`
	WeatherCode   int     `json:"weatherCode"`
	TempMax       float64 `json:"tempMax"`
	TempMin       float64 `json:"tempMin"`
	PrecipProbMax int     `json:"precipProbMax"`
	PrecipSum     float64 `json:"precipSum"`
	WindSpeedMax  float64 `json:"windSpeedMax"`
	WindGustsMax  float64 `json:"windGustsMax"`
}

type TripResponse struct {
	ID             int64                   `json:"id"`
	Destination    string                  `json:"destination"`
	City           string                  `json:"city"`
	State          string                  `json:"state"`
	Country        string                  `json:"country"`
	StartDate      string                  `json:"startDate"`
	EndDate        string                  `json:"endDate"`
	DepartureTime  string                  `json:"departureTime"`
	ForecastStatus string                  `json:"forecastStatus"`
	Forecasts      []DailyForecastResponse `json:"forecasts"`
}
