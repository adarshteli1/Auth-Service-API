package main

import (
	"AUTHENTICATION_API/internal/models"
	"net/http"
)

func (app *application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var payload models.Login
	if err := readJSON(w, r, &payload); err != nil {
		app.badrequestErr(w, r, err)
		return
	}
	if err := app.storage.Login(payload.Email, payload.Password); err != nil {
		app.internalServerErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, nil); err != nil {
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
	if err := app.storage.Signup(payload.Username, payload.Email, payload.Password); err != nil {
		app.internalServerErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, nil); err != nil {
		app.internalServerErr(w, r, err)
		return
	}
}

func (app *application) getUsersHandler(w http.ResponseWriter, r *http.Request) {

}

func (app *application) getUserByIdHandler(w http.ResponseWriter, r *http.Request) {

}
