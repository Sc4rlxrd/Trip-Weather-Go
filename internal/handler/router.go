package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/middleware"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

type Deps struct {
	Auth   *AuthHandler
	Trips  *TripHandler
	Admin  *AdminHandler
	Tokens middleware.TokenParser
}

func NewRouter(d Deps) *gin.Engine {
	r := gin.New()
	_ = r.SetTrustedProxies(nil) // por ora o IP é o do peer; o gateway ajusta isso depois
	r.Use(gin.Recovery(), middleware.RequestLogger(), middleware.MaxBody(1<<20))

	r.GET("/api/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "UP"}) })

	api := r.Group("/api")
	api.POST("/auth/register", d.Auth.Register)
	api.POST("/auth/login", d.Auth.Login)

	secured := api.Group("", middleware.Auth(d.Tokens))
	secured.POST("/trips", d.Trips.Create)
	secured.GET("/trips", d.Trips.List)
	secured.DELETE("/trips/:id", d.Trips.Delete)

	admin := secured.Group("/admin", middleware.RequireRole(model.RoleAdmin))
	admin.DELETE("/users/:id/trips", d.Admin.DeleteUserTrips)

	return r
}
