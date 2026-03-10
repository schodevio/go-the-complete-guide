package routes

import (
	"github.com/gin-gonic/gin"
	"schodev.it/rest-api/middlewares"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", IndexEvents)
	server.GET("/events/:id", ShowEvent)

	authenticated := server.Group("/")
	authenticated.Use(middlewares.Authenticate)

	authenticated.POST("/events", CreateEvent)
	authenticated.PUT("/events/:id", UpdateEvent)
	authenticated.DELETE("/events/:id", DeleteEvent)

	authenticated.POST("/events/:id/registration", CreateEventRegistration)
	authenticated.DELETE("/events/:id/registration", DeleteEventRegistration)

	server.POST("/signup", SignupUser)
	server.POST("/login", LoginUser)
}
