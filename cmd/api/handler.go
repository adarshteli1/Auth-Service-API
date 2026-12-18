package main

import (
	"AUTHENTICATION_API/internal/auth"
	"AUTHENTICATION_API/internal/models"
	"AUTHENTICATION_API/internal/repository"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type userykey string

const userCtx userykey = "user"

func (app *application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var payload models.Login
	if err := readJSON(w, r, &payload); err != nil {
		app.badrequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badrequestErr(w, r, err)
		return
	}
	ctx := r.Context()
	token, err := app.service.Login(ctx, payload.Email, payload.Password)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidPassword):
			app.unauthorized(w, r, err)
		default:
			app.internalServerErr(w, r, err)
		}
		return
	}
	if err := jsonResponse(w, http.StatusOK, token); err != nil {
		app.internalServerErr(w, r, err)
		return
	}

}

func (app *application) signupHandler(w http.ResponseWriter, r *http.Request) {
	var payload models.Signup
	if err := readJSON(w, r, &payload); err != nil {
		app.badrequestErr(w, r, err)
		return
	}

	if err := validate.Struct(&payload); err != nil {
		app.badrequestErr(w, r, err)
		return
	}

	ctx := r.Context()
	token, err := app.service.Signup(ctx, payload.Username, payload.Email, payload.Password)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicateEmail):
			app.duplicateEmail(w, r, err)
		default:
			app.internalServerErr(w, r, err)
		}
		return
	}
	if err := jsonResponse(w, http.StatusCreated, token); err != nil {
		app.internalServerErr(w, r, err)
		return
	}
}

func (app *application) getUsersHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	users, err := app.service.GetUsers(ctx)
	if err != nil {
		app.internalServerErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, users); err != nil {
		app.internalServerErr(w, r, err)
		return
	}
}

func (app *application) getUserByIdHandler(w http.ResponseWriter, r *http.Request) {

	user, _ := r.Context().Value(userCtx).(models.UserModel)
	if err := jsonResponse(w, http.StatusOK, user); err != nil {
		app.internalServerErr(w, r, err)
		return
	}

}
