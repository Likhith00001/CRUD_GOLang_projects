package routes

import (
	"User_Auth/handlers"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(router *gin.Engine) {
	api := router.Group("/api")

	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)
		api.POST("/Forgot", handlers.ForgetId)
		api.POST("/passwordchange", handlers.ForgetPassword)
	}
}
