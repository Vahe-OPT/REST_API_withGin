package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"task2/internal/mocks"
	"task2/internal/models"
)

func TestCreateUser_Success(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	mockDAO.On("FindByEmail", mock.Anything, "test@test.com").
		Return(nil, errors.New("not found"))
	mockDAO.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).
		Return(nil)

	svc := NewUserService(mockDAO)

	req := &models.CreateUserRequest{
		Username: "testuser",
		Email:    "test@test.com",
		Password: "secret123",
	}
	result, err := svc.CreateUser(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, "testuser", result.Username)
	assert.Equal(t, "test@test.com", result.Email)
}

func TestCreateUser_EmailTaken(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	mockDAO.On("FindByEmail", mock.Anything, "taken@test.com").
		Return(&models.User{Email: "taken@test.com"}, nil)

	svc := NewUserService(mockDAO)

	req := &models.CreateUserRequest{
		Username: "testuser",
		Email:    "taken@test.com",
		Password: "secret123",
	}
	result, err := svc.CreateUser(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, result)
}
// TestGetUserByID_Success tests that fetching an existing user by ID
// returns the correct user data without error.
func TestGetUserByID_Success(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	mockDAO.On("FindByID", mock.Anything, uint(1)).
		Return(&models.User{ID: 1, Username: "testuser", Email: "test@test.com"}, nil)

	svc := NewUserService(mockDAO)

	result, err := svc.GetUserByID(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), result.ID)
	assert.Equal(t, "testuser", result.Username)
}
// fetching non existing user by id
func TestGetUserByID_NotFound(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	mockDAO.On("FindByID", mock.Anything, uint(99)).
		Return(nil, errors.New("record not found"))

	svc := NewUserService(mockDAO)

	result, err := svc.GetUserByID(context.Background(), 99)

	assert.Error(t, err)
	assert.Nil(t, result)
}
// this is for getting all users
func TestGetAllUsers_Success(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	users := []models.User{
		{ID: 1, Username: "alice", Email: "alice@test.com"},
		{ID: 2, Username: "bob", Email: "bob@test.com"},
	}
	mockDAO.On("FindByAll", mock.Anything, 1, 10).
		Return(users, int64(2), nil)

	svc := NewUserService(mockDAO)

	result, err := svc.GetAllUsers(context.Background(), 1, 10)

	assert.NoError(t, err)
	assert.Equal(t, int64(2), result.Total)
	assert.Len(t, result.Users, 2)
}
