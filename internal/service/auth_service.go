package service

import (
	"context"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"task2/internal/dao"
	"task2/internal/models"
	jwtpkg "task2/pkg/jwt"
	"time"
)

// Login,Logout

type AuthService interface {
	Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error)
	Logout(ctx context.Context, token string) error
}

type authServiceImpl struct {
	userDao   dao.UserDAO
	jwtSecret string
	jwtExpiry time.Duration
}

// constructor of auth service
func NewAuthService(userDao dao.UserDAO, secret string, expiry time.Duration) AuthService {
	return &authServiceImpl{
		userDao:   userDao,
		jwtSecret: secret,
		jwtExpiry: expiry,
	}
}

func (a *authServiceImpl) Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error) {
	user, err := a.userDao.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password!")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password!")
	}

	token, err := jwtpkg.GenerateToken(user.ID, user.Role, a.jwtSecret, a.jwtExpiry)
	if err != nil {
		return nil, errors.New("Error occurs")
	}
	return &models.LoginResponse{
		Token: token,
		User:  user.ToResponse(),
	}, nil

}

func (a *authServiceImpl) Logout(ctx context.Context, token string) error {
	return nil
}
