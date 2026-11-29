package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/dto"
)

func errorJSON(c *gin.Context, status int, msg string) {
	c.JSON(status, dto.ErrorResponse{Error: msg})
}

// internalError loga o erro real e devolve uma mensagem genérica ao cliente.
func internalError(c *gin.Context, err error) {
	slog.Error("internal error", "err", err, "route", c.FullPath())
	errorJSON(c, http.StatusInternalServerError, "internal server error")
}

func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		errorJSON(c, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}
