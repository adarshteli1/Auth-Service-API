package main

import (
	"AUTHENTICATION_API/internal/auth"
	"AUTHENTICATION_API/internal/repository"
	"AUTHENTICATION_API/internal/service"
	"AUTHENTICATION_API/internal/storage"
	"net/http"

	"github.com/go-chi/chi"
	"go.uber.org/zap"
)

type application struct {
	config    config
	logger    *zap.SugaredLogger
	storage   *storage.MongoStore
	service   service.UserService
	repsitory repository.UserRepository
	auth      auth.Authenticator
}

type config struct {
	addr string
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()

	//Public Routes
	router.Route("/users", func(r chi.Router) {
		r.Get("/version", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(200)
			w.Write([]byte(version))
		})
		r.Post("/login", app.loginHandler)
		r.Post("/signup", app.signupHandler)
	})

	//Protected Routes
	router.Route("/admin", func(r chi.Router) {
		r.Use(app.AuthMiddleware)
		r.With(app.AdminCheck).Get("/users", app.getUsersHandler)
		r.Get("/user/{id}", app.getUserByIdHandler)
	})
	return router
}

func (app *application) run(mux http.Handler) error {
	srv := &http.Server{
		Addr:    app.config.addr,
		Handler: mux,
	}
	app.logger.Info("Server has started")
	if err := srv.ListenAndServe(); err != nil {
		return err
	}
	return nil
}
