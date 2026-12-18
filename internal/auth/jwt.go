package auth

import (
	"AUTHENTICATION_API/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (a *Authenticator) GenerateAccessToken(user models.UserModel) (string, error) {
	claims := jwt.MapClaims{
		"sub":        user.ID.Hex(),
		"exp":        time.Now().Add(time.Minute * 15).Unix(),
		"iat":        time.Now().Unix(),
		"iss":        "authentication-api",
		"token_type": "access",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)

	SignedToken, err := token.SignedString([]byte(a.Secret))
	if err != nil {
		return "", err
	}
	return SignedToken, nil
}

func (a *Authenticator) GenerateRefreshToken(user models.UserModel) (string, error) {
	claims := jwt.MapClaims{
		"sub":        user.ID.Hex(),
		"exp":        time.Now().Add(time.Hour * 24).Unix(),
		"iat":        time.Now().Unix(),
		"iss":        "authentication-api",
		"token_type": "refresh",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)

	SignedToken, err := token.SignedString([]byte(a.Secret))
	if err != nil {
		return "", err
	}
	return SignedToken, nil
}

func (a *Authenticator) ValidateToken(tokenstring string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenstring, func(t *jwt.Token) (any, error) {
		return []byte(a.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, ErrInvalidToken
	}
	return token, nil
}
