package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"task2/internal/mocks"
	"task2/internal/models"
)

// craetes gin engine and registering UserController
func setupRouter(uc *UserController) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/users/:id", uc.GetUserByID)
	r.GET("/users", uc.GetAllUsers)
	return r
}

// It is fake middleware
// we skip the token and just injecting variables
// helper to inject user_id and role into context

func injectAuth(userID uint, role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Set("role", role)
		c.Next()
	}
}

// regular user cant access another user's profile
func TestGetUserByID_Forbidden(t *testing.T) {
	mockSvc := mocks.NewUserService(t)
	uc := NewUserController(mockSvc)

	r := gin.New()
	r.GET("/users/:id", injectAuth(1, "user"), uc.GetUserByID)

	// user 1 trying to access user 2's profile
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users/2", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
// testing that non admin user cannot list all users 
func TestGetAllUsers_Forbidden(t *testing.T) {
	mockSvc := mocks.NewUserService(t)
	uc := NewUserController(mockSvc)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/users", injectAuth(1, "user"), uc.GetAllUsers)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
// when admin can successfully fetch all users
func TestGetAllUsers_AdminSuccess(t *testing.T) {
	mockSvc := mocks.NewUserService(t)

	mockSvc.On("GetAllUsers", mock.Anything, 1, 10).
		Return(&models.PaginationUserResponse{
			Users: []models.UserResponse{},
			Total: 0,
		}, nil)

	uc := NewUserController(mockSvc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/users", injectAuth(1, "admin"), uc.GetAllUsers)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
