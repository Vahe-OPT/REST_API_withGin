package dao

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"task2/internal/models"
)

// fake in-memory db connection for testing (instead of hitting real db ,go-sqlmock)
func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	assert.NoError(t, err)

	return gormDB, mock
}

func TestUserDAO_FindByID_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	dao := NewUserDAO(gormDB)

	// defining fake result
	rows := sqlmock.NewRows([]string{"id", "username", "email", "password", "role"}).
		AddRow(1, "alice", "alice@test.com", "hashed", "user")
	
		// when we are selecting user (1,1) returns the rows above this 
	mock.ExpectQuery("SELECT (.+) FROM `users`").
		WithArgs(1, 1).
		WillReturnRows(rows)

	result, err := dao.FindByID(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), result.ID)
	assert.Equal(t, "alice", result.Username)
}
// when no user exists it returns nil,error
func TestUserDAO_FindByID_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	dao := NewUserDAO(gormDB)

	mock.ExpectQuery("SELECT (.+) FROM `users`").
		WithArgs(99, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	result, err := dao.FindByID(context.Background(), 99)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// looking up a user by email
func TestUserDAO_FindByEmail_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	dao := NewUserDAO(gormDB)

	rows := sqlmock.NewRows([]string{"id", "username", "email", "password", "role"}).
		AddRow(1, "alice", "alice@test.com", "hashed", "user")
// and this is with same logic as above
	mock.ExpectQuery("SELECT (.+) FROM `users`").
		WithArgs("alice@test.com", 1).
		WillReturnRows(rows)

	result, err := dao.FindByEmail(context.Background(), "alice@test.com")

	assert.NoError(t, err)
	assert.Equal(t, "alice@test.com", result.Email)
}

func TestUserDAO_FindByEmail_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	dao := NewUserDAO(gormDB)

	mock.ExpectQuery("SELECT (.+) FROM `users`").
		WithArgs("nobody@test.com", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	result, err := dao.FindByEmail(context.Background(), "nobody@test.com")

	assert.Error(t, err)
	assert.Nil(t, result)
}

// inserting new user 
func TestUserDAO_Create_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	dao := NewUserDAO(gormDB)

	// GORM always wraps writes in a transaction — must match the exact sequence
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `users`").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	user := &models.User{
		Username: "alice",
		Email:    "alice@test.com",
		Password: "hashed",
		Role:     "user",
	}
	err := dao.Create(context.Background(), user)

	assert.NoError(t, err)
}

// duplicate email of users or DB shutdowned
func TestUserDAO_Create_Failure(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	dao := NewUserDAO(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `users`").
		WillReturnError(assert.AnError)
	mock.ExpectRollback()

	user := &models.User{
		Username: "alice",
		Email:    "alice@test.com",
		Password: "hashed",
		Role:     "user",
	}
	err := dao.Create(context.Background(), user)

	assert.Error(t, err)
}
