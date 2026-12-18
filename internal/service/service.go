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
	auth       auth.Authenticator
}

func NewUserService(userRepository repository.UserRepository, authenticator auth.Authenticator) UserService {
	return UserService{
		repository: userRepository,
		auth:       authenticator,
	}
}

func (m *UserService) Login(ctx context.Context, Email, password string) (string, error) {

	user, err := m.repository.GetUserByEmail(ctx, Email)
	if err != nil {
		return "", err
	}
	if err := m.auth.ValidatePassword(password, user.Password); err != nil {
		return "", err
	}
	accesstoken, err := m.auth.GenerateAccessToken(user)
	if err != nil {
		return "", err
	}
	refrestoken, err := m.auth.GenerateRefreshToken(user)
	if err != nil {
		return "", err
	}

	if err := m.repository.UpdateRefreshToken(ctx, user, refrestoken); err != nil {
		return "", err
	}
	return accesstoken, nil
}

func (m *UserService) Signup(ctx context.Context, username, email, password string) (string, error) {

	hashedPass, err := m.auth.GeneratePassword(password)
	if err != nil {
		return "", err
	}
	user := models.UserModel{
		Username:  username,
		Email:     email,
		Password:  hashedPass,
		CreatedAt: time.Now().UTC(),
		UserRole:  "user",
	}

	if err := m.repository.Signup(ctx, &user); err != nil {
		return "", err
	}
	accesstoken, err := m.auth.GenerateAccessToken(user)
	if err != nil {
		return "", err
	}
	refrestoken, err := m.auth.GenerateRefreshToken(user)
	if err != nil {
		return "", err
	}
	user.RefreshToken = refrestoken
	return accesstoken, nil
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
