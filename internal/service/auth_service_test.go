package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"

	"task2/internal/mocks"
	"task2/internal/models"
)

// test login flow with email checking in db and password(rteurning token)
func TestLogin_Success(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	hashed, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	mockDAO.On("FindByEmail", mock.Anything, "test@test.com").
		Return(&models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@test.com",
			Role:     "user",
			Password: string(hashed),
		}, nil)

	svc := NewAuthService(mockDAO, "mysecret", 24*60*60*1000000000)

	req := &models.LoginRequest{
		Email:    "test@test.com",
		Password: "secret123",
	}
	result, err := svc.Login(context.Background(), req)

	assert.NoError(t, err)
	assert.NotEmpty(t, result.Token)
	assert.Equal(t, "testuser", result.User.Username)
}

// test when no user exist with given email
func TestLogin_WrongEmail(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	mockDAO.On("FindByEmail", mock.Anything, "nobody@test.com").
		Return(nil, errors.New("record not found"))

	svc := NewAuthService(mockDAO, "mysecret", 24*60*60*1000000000)

	req := &models.LoginRequest{
		Email:    "nobody@test.com",
		Password: "secret123",
	}
	result, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestLogin_WrongPassword(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)

	hashed, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	mockDAO.On("FindByEmail", mock.Anything, "test@test.com").
		Return(&models.User{
			ID:       1,
			Email:    "test@test.com",
			Password: string(hashed),
		}, nil)

	svc := NewAuthService(mockDAO, "mysecret", 24*60*60*1000000000)

	req := &models.LoginRequest{
		Email:    "test@test.com",
		Password: "wrongpassword",
	}
	result, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, result)
}
