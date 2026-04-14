package dao

import (
	"context"
	"task2/internal/models"

	"gorm.io/gorm"
	// object mapper from go
)

type UserDAO interface {
	Create(ctx context.Context, user *models.User) error
	FindByID(ctx context.Context, id uint) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByAll(ctx context.Context, page, pageSize int) ([]models.User, int64, error)
}

type userDAOImpl struct {
	db *gorm.DB
}

// constructor
func NewUserDAO(db *gorm.DB) UserDAO {
	return &userDAOImpl{db: db}
}

func (u *userDAOImpl) Create(ctx context.Context, user *models.User) error {
	// WithContext change current instance db's context to ctx
	result := u.db.WithContext(ctx).Create(user)
	return result.Error
}

func (u *userDAOImpl) FindByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User

	//First finds the first record ordered
	result := u.db.WithContext(ctx).First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (u *userDAOImpl) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	// here I find the line where is email then by placeholdeer where i pass the email
	result := u.db.WithContext(ctx).Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (u *userDAOImpl) FindByAll(ctx context.Context, page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// how many rows to skip
	offset := (page - 1) * pageSize

	u.db.WithContext(ctx).Model(&models.User{}).Count(&total)
	result := u.db.WithContext(ctx).Offset(offset).Limit(pageSize).Find(&users)
	if result.Error != nil {
		return nil, 0, result.Error
	}
	return users, total, nil
}
