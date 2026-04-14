//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"gorm.io/gorm"
	"task2/config"
	"task2/internal/controller"
	"task2/internal/dao"
	"task2/internal/service"

	"github.com/gin-gonic/gin"
)

// here is the wire injector and dependency injection
// Injector
func InitializeApp(cfg *config.Config, db *gorm.DB) (*gin.Engine, error) {
	// dependencies
	wire.Build(
		dao.NewUserDAO,
		service.NewUserService,
		service.NewAuthService,
		controller.NewUserController,
		controller.NewAuthController,
		ProvideJWTSecret,
		ProvideJWTExpiry,
		ProvideRouter,
	)
	return nil, nil
}
