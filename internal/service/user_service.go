package service

import (
	"context"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"task2/internal/dao"
	"task2/internal/models"
)

type UserService interface {
	CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error)
	GetUserByID(ctx context.Context, id uint) (*models.UserResponse, error)
	GetAllUsers(ctx context.Context, page, pageSize int) (*models.PaginationUserResponse, error)
}

type userServiceImpl struct {
	userDao dao.UserDAO
}

// constructor
func NewUserService(userDao dao.UserDAO) UserService {
	return &userServiceImpl{userDao: userDao}
}

func (s *userServiceImpl) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error) {
	existing, err := s.userDao.FindByEmail(ctx, req.Email)
	if err == nil && existing != nil {
		return nil, errors.New("email already in useage")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("Error occurs!")
	}
	role := req.Role
	if role == "" {
		role = "user"
	}

	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     role,
	}
	if err := s.userDao.Create(ctx, user); err != nil {
		return nil, errors.New("Error occurs!")
	}

	response := user.ToResponse()
	return &response, nil
}
func (s *userServiceImpl) GetUserByID(ctx context.Context, id uint) (*models.UserResponse, error) {
	user, error := s.userDao.FindByID(ctx, id)
	if error != nil {
		return nil, errors.New("Error occurs!")
	}
	response := user.ToResponse()
	return &response, nil
}
func (s *userServiceImpl) GetAllUsers(ctx context.Context, page, pageSize int) (*models.PaginationUserResponse, error) {
	users, total, err := s.userDao.FindByAll(ctx, page, pageSize)
	if err != nil {
		return nil, errors.New("Error occurs1")
	}

	var UserResponses []models.UserResponse
	for _, user := range users {
		UserResponses = append(UserResponses, user.ToResponse())
	}
	totalPages := total / int64(pageSize)
	if int(total)%pageSize != 0 {
		totalPages++
	}
	return &models.PaginationUserResponse{
		Users:      UserResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int(totalPages),
	}, nil
}
