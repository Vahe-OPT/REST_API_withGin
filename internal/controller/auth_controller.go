package controller

import (
	"task2/internal/models"
	"task2/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	AuthService service.AuthService
}

func NewAuthController(authService service.AuthService) *AuthController {
	return &AuthController{AuthService: authService}
}

func (ac *AuthController) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	res, err := ac.AuthService.Login(c, &req)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, res)
}

func (ac *AuthController) Logout(c *gin.Context) {

	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(401, gin.H{"error": "missing authorization header"})
		return
	}
	err := ac.AuthService.Logout(c, token)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Logged out succesfully"})

}
