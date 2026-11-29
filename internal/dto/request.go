package dto

type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// O binding "datetime" valida o formato; o parse real acontece no handler.
type CreateTripRequest struct {
	Destination   string `json:"destination" binding:"required,max=100"`
	StartDate     string `json:"startDate" binding:"required,datetime=2006-01-02"`
	EndDate       string `json:"endDate" binding:"required,datetime=2006-01-02"`
	DepartureTime string `json:"departureTime" binding:"required,datetime=15:04"`
}
