package service

import (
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

func (m *UserService) Login(username, password string) error {

	return nil
}

func (m *UserService) Signup(ctx context.Context, username, email, password string) error {
	user := &models.UserModel{
		Username:  username,
		Email:     email,
		CreatedAt: time.Now().UTC(),
	}
	if err := user.Password.Set(password); err != nil {
		return err
	}
	if err := m.repository.Signup(ctx, user); err != nil {
		return err
	}

	return nil
}
func (m *UserService) GetUsers()    {}
func (m *UserService) GetUserById() {}
