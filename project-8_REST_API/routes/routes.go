package routes

import (
	"example.com/rest_api/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoute(server *gin.Engine) {
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)
	Authenticated := server.Group("/")
	Authenticated.Use(middlewares.Auth)

	Authenticated.POST("/events", createEvent)
	Authenticated.PUT("events/:id", updateEvent)
	Authenticated.DELETE("events/:id", deleteEvent)

	Authenticated.POST("events/:id/register", RegisterForEvent)
	Authenticated.DELETE("events/:id/register", CancelRegistration)
	server.POST("/signup", signUp)
	server.POST("/login", logIn)

}
