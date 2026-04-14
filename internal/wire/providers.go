package wire

import (
	"time"

	"github.com/gin-gonic/gin"
	"task2/config"
	"task2/internal/controller"
	"task2/internal/middleware"
	"task2/internal/router"
)

func ProvideJWTSecret(cfg *config.Config) string {
	return cfg.JWT.Secret
}

func ProvideJWTExpiry(cfg *config.Config) time.Duration {
	return cfg.JWT.Expiration
}

func ProvideRouter(
	authController *controller.AuthController,
	userController *controller.UserController,
	cfg *config.Config,
) *gin.Engine {
	return router.SetUpRouter(authController, userController, cfg.JWT.Secret)
}

func ProvideAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return middleware.AuthMiddleware(cfg.JWT.Secret)
}
