package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserModel struct {
	ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Username     string             `json:"username" bson:"username" `
	Password     []byte             `json:"-" bson:"password"`
	Email        string             `json:"email" bson:"email" validate:"email,required"`
	UserRole     string             `json:"role" bson:"role"`
	RefreshToken string             `json:"-" bson:"refresh_token"`
	CreatedAt    time.Time          `json:"created_at" bson:"created_at"`
}

type Login struct {
	Email    string `json:"email" bson:"email" validate:"required,email"`
	Password string `json:"password" bson:"password" validate:"required"`
}

type Signup struct {
	Username string `json:"username" validate:"required,min=3"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" `
}
