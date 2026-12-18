package repository

import (
	"AUTHENTICATION_API/internal/models"
	"AUTHENTICATION_API/internal/storage"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	ErrDuplicateEmail    = errors.New("email already exists")
	QueryTimeOutDuration = time.Second * 5
)

type UserRepository struct {
	storage *storage.MongoStore
}

func NewUserRepository(userRepository *storage.MongoStore) UserRepository {
	return UserRepository{
		storage: userRepository,
	}
}

func (u *UserRepository) Signup(ctx context.Context, user *models.UserModel) error {

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	filter := bson.M{"email": user.Email}
	count, err := u.storage.Users().CountDocuments(ctx, filter)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrDuplicateEmail
	}

	_, err = u.storage.Users().InsertOne(ctx, user)
	if err != nil {
		return err
	}
	return nil
}

func (u *UserRepository) GetUsers(ctx context.Context) ([]models.UserModel, error) {

	var users []models.UserModel

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	cursor, err := u.storage.Users().Find(ctx, bson.M{})
	if err != nil {
		return []models.UserModel{}, err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &users); err != nil {
		return []models.UserModel{}, err
	}
	return users, err
}

func (u *UserRepository) GetUserById(ctx context.Context, userId string) (models.UserModel, error) {

	var user models.UserModel

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	id, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return models.UserModel{}, err
	}

	filter := bson.M{"_id": id}

	if err := u.storage.Users().FindOne(ctx, filter).Decode(&user); err != nil {
		return models.UserModel{}, err
	}
	return user, nil
}

func (u *UserRepository) GetUserByEmail(ctx context.Context, email string) (models.UserModel, error) {

	var user models.UserModel

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	filter := bson.M{"email": email}

	if err := u.storage.Users().FindOne(ctx, filter).Decode(&user); err != nil {
		return user, err
	}
	return user, nil
}
func (u *UserRepository) UpdateRefreshToken(ctx context.Context, user models.UserModel, refreshToken string) error {
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	filter := bson.M{"_id": user.ID}
	update := bson.M{
		"$set": bson.M{
			"refresh_token": refreshToken,
		},
	}

	_, err := u.storage.Users().UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}
