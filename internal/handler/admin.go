package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/dto"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/middleware"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/service"
)

type AdminHandler struct{ trips *service.TripService }

func NewAdminHandler(trips *service.TripService) *AdminHandler { return &AdminHandler{trips: trips} }

// DeleteUserTrips apaga todas as viagens de um usuário (cenário: usuário criando viagens em excesso).
func (h *AdminHandler) DeleteUserTrips(c *gin.Context) {
	admin, _ := middleware.IdentityFrom(c)
	userID, ok := pathID(c)
	if !ok {
		return
	}
	n, err := h.trips.DeleteAllByUser(c.Request.Context(), userID)
	if err != nil {
		internalError(c, err)
		return
	}
	slog.Info("admin deleted user trips", "admin_id", admin.UserID, "target_user_id", userID, "deleted", n)
	c.JSON(http.StatusOK, dto.DeletedResponse{Deleted: n})
}
