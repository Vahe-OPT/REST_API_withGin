package router

import (
	"github.com/gin-gonic/gin"
	"task2/internal/controller"
	"task2/internal/middleware"
)

func SetUpRouter(authController *controller.AuthController, userController *controller.UserController, secret string) *gin.Engine {
	r := gin.Default()

	r.POST("/login", authController.Login)
	r.POST("/users", userController.CreateUser)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(secret))
	{
		protected.POST("/logout", authController.Logout)
		protected.GET("/users", userController.GetAllUsers)
		protected.GET("/users/me", userController.GetMe)
		protected.GET("/users/:id", userController.GetUserByID)
	}
	return r
}
