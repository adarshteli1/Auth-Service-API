package main

import (
	"AUTHENTICATION_API/internal/auth"
	"AUTHENTICATION_API/internal/models"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.mongodb.org/mongo-driver/mongo"
)

func (app *application) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			app.unauthorized(w, r, fmt.Errorf("authorization Header is Missing"))
			return
		}
		token := strings.Split(authHeader, " ")
		if len(token) != 2 || token[0] != "Bearer" || token[1] == "" {
			app.unauthorized(w, r, fmt.Errorf("authorization Header is Malformed"))
			return
		}
		ValidateToken, err := app.auth.ValidateToken(token[1])
		if err != nil {
			app.unauthorized(w, r, auth.ErrInvalidToken)
			return
		}
		userId, err := ValidateToken.Claims.GetSubject()
		if err != nil {
			app.internalServerErr(w, r, err)
			return
		}

		user, err := app.GetUser(ctx, userId)
		if err != nil {
			if errors.Is(err, mongo.ErrNoDocuments) {
				app.notfound(w, r, err)
				return
			}

			app.internalServerErr(w, r, err)
			return
		}
		ctx = context.WithValue(ctx, userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

func (app *application) GetUser(ctx context.Context, userId string) (models.UserModel, error) {
	user, err := app.service.GetUserById(ctx, userId)
	if err != nil {
		return models.UserModel{}, err
	}
	return user, nil
}

func (app *application) AdminCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(userCtx).(models.UserModel)
		if !ok {
			app.internalServerErr(w, r, fmt.Errorf("user not found in context"))
			return
		}
		if user.UserRole != "admin" {
			app.forbiddenError(w, r, fmt.Errorf("user is not an admin"))
			return
		}
		next.ServeHTTP(w, r)

	})
}
