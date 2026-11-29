package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/dto"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/mapper"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/middleware"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/service"
)

type TripHandler struct{ svc *service.TripService }

func NewTripHandler(svc *service.TripService) *TripHandler { return &TripHandler{svc: svc} }

func (h *TripHandler) Create(c *gin.Context) {
	id, _ := middleware.IdentityFrom(c)

	var req dto.CreateTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorJSON(c, http.StatusBadRequest, "invalid request body")
		return
	}
	start, err1 := time.Parse(time.DateOnly, req.StartDate)
	end, err2 := time.Parse(time.DateOnly, req.EndDate)
	if err1 != nil || err2 != nil {
		errorJSON(c, http.StatusBadRequest, "dates must use YYYY-MM-DD")
		return
	}

	trip, err := h.svc.Create(c.Request.Context(), id.UserID, service.CreateTripInput{
		Destination: req.Destination, StartDate: start, EndDate: end, DepartureTime: req.DepartureTime,
	})
	switch {
	case err == nil:
		c.JSON(http.StatusCreated, mapper.TripToResponse(trip))
	case errors.Is(err, service.ErrInvalidDestination),
		errors.Is(err, service.ErrInvalidDates),
		errors.Is(err, service.ErrInvalidDeparture):
		errorJSON(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrTripLimitReached):
		errorJSON(c, http.StatusConflict, err.Error())
	case errors.Is(err, model.ErrLocationNotFound):
		errorJSON(c, http.StatusUnprocessableEntity, "destination not found")
	case errors.Is(err, service.ErrUpstream):
		errorJSON(c, http.StatusBadGateway, "weather provider unavailable")
	default:
		internalError(c, err)
	}
}

func (h *TripHandler) List(c *gin.Context) {
	id, _ := middleware.IdentityFrom(c)
	trips, err := h.svc.List(c.Request.Context(), id.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.TripsToResponse(trips))
}

// Delete devolve 404 tanto para viagem inexistente quanto para viagem de outro usuário.
func (h *TripHandler) Delete(c *gin.Context) {
	id, _ := middleware.IdentityFrom(c)
	tripID, ok := pathID(c)
	if !ok {
		return
	}
	switch err := h.svc.Delete(c.Request.Context(), id.UserID, tripID); {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, service.ErrTripNotFound):
		errorJSON(c, http.StatusNotFound, "trip not found")
	default:
		internalError(c, err)
	}
}
