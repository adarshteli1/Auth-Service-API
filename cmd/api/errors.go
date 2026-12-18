package main

import "net/http"

func (app *application) badrequestErr(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("bad request", "method", r.Method, "path", r.URL.Path, "err", err.Error())
	jsonResponse(w, http.StatusBadRequest, "error bad request")
}
func (app *application) internalServerErr(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("internal server err", "method", r.Method, "path", r.URL.Path, "err", err.Error())
	jsonResponse(w, http.StatusInternalServerError, "internal server err")
}

func (app *application) duplicateEmail(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("email already exists", "method", r.Method, "path", r.URL.Path, "err", err.Error())
	jsonResponse(w, http.StatusConflict, "user already exists")
}

func (app *application) notfound(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("not found", "method", r.Method, "path", r.URL.Path, "err", err.Error())
	jsonResponse(w, http.StatusNotFound, "not found")
}
func (app *application) unauthorized(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("unauthorized", "method", r.Method, "path", r.URL.Path, "err", err.Error())
	jsonResponse(w, http.StatusUnauthorized, "unauthorized")
}

func (app *application) forbiddenError(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Warnw("Forbidden", "method", r.Method, "path", r.URL.Path, "error", err.Error())

	jsonResponse(w, http.StatusForbidden, "Forbidden")
}
