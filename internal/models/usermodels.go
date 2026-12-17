package models

import (
	"AUTHENTICATION_API/internal/auth"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserModel struct {
	ID        bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Username  string        `json:"username" bson:"username" validate:"email,required"`
	Password  auth.Password `json:"password" bson:"password"`
	Email     string        `json:"email" bson:"email"`
	CreatedAt time.Time     `json:"created_at" bson:"created_at"`
}

type Login struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type Signup struct {
	Username string `json:"username" validate:"required,min=3"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" `
}
