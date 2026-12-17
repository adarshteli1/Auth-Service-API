package service

import (
	"AUTHENTICATION_API/internal/auth"
	"AUTHENTICATION_API/internal/models"
	"AUTHENTICATION_API/internal/repository"
	"context"
	"time"
)

type UserService struct {
	repository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) UserService {
	return UserService{
		repository: userRepository,
	}
}

func (m *UserService) Login(ctx context.Context, Email, password string) error {
	user, err := m.repository.GetUserByEmail(ctx, Email)
	if err != nil {
		return err
	}
	if err := auth.ValidatePassword(password, user.Password); err != nil {
		return err
	}
	return nil
}

func (m *UserService) Signup(ctx context.Context, username, email, password string) error {

	hashedPass, err := auth.Set(password)
	if err != nil {
		return err
	}
	user := &models.UserModel{
		Username:  username,
		Email:     email,
		Password:  hashedPass,
		CreatedAt: time.Now().UTC(),
	}

	if err := m.repository.Signup(ctx, user); err != nil {
		return err
	}

	return nil
}
func (m *UserService) GetUsers(ctx context.Context) ([]models.UserModel, error) {

	users, err := m.repository.GetUsers(ctx)
	if err != nil {
		return []models.UserModel{}, err
	}
	return users, nil
}
func (m *UserService) GetUserById(ctx context.Context, userId string) (models.UserModel, error) {

	user, err := m.repository.GetUserById(ctx, userId)
	if err != nil {
		return models.UserModel{}, err
	}
	return user, nil
}
