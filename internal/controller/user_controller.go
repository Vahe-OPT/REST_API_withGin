package controller

// valiations here

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"task2/internal/models"
	"task2/internal/service"
)

type UserController struct {
	userService service.UserService
}

// controller
func NewUserController(userService service.UserService) *UserController {
	return &UserController{userService: userService}
}

func (uc *UserController) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	res, err := uc.userService.CreateUser(c, &req)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, res)
}

func (uc *UserController) GetMe(c *gin.Context) {
	userID, _ := c.Get("user_id")
	res, err := uc.userService.GetUserByID(c, userID.(uint))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, res)
}

func (uc *UserController) GetUserByID(c *gin.Context) {
	// parse requested id from URL
	requestedID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user id"})
		return
	}
	// get current user from context
	currentUserID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	if role.(string) != "admin" && currentUserID.(uint) != uint(requestedID) {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}

	res, err := uc.userService.GetUserByID(c, uint(requestedID))
	if err != nil {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	c.JSON(200, res)
}

func (uc *UserController) GetAllUsers(c *gin.Context) {
	role, _ := c.Get("role")
	if role.(string) != "admin" {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	res, err := uc.userService.GetAllUsers(c, page, pageSize)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, res)
}
