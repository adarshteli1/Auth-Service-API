package main

import "net/http"

func (app *application) badrequestErr(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("bad request", "method", r.Method, "path", r.URL.Path, "err", err.Error())
	writeJSONError(w, http.StatusBadRequest, "error bad request")
}
func (app *application) internalServerErr(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("internal server err", "method", r.Method, "path", r.URL.Path, "err", err.Error())
	writeJSONError(w, http.StatusInternalServerError, "internal server err")
}
