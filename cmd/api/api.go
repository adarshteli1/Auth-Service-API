package main

import (
	"net/http"

	"github.com/go-chi/chi"
)

type application struct {
	config config
}
type config struct {
	addr string
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()

	//Public Routes
	router.Route("/user", func(r chi.Router) {
		r.Post("/login", app.loginHandler)
		r.Post("/signup", app.signupHandler)
	})

	//Protected Routes
	router.Route("/admin", func(r chi.Router) {
		r.Get("/users", app.getUsersHandler)
		r.Get("/user/{id}", app.getUserByIdHandler)
	})
	return router
}

func (app *application) run(mux http.Handler) error {
	srv := &http.Server{
		Addr:    app.config.addr,
		Handler: mux,
	}
	if err := srv.ListenAndServe(); err != nil {
		return err
	}
	return nil
}
