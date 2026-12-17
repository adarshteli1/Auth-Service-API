package main

import (
	"AUTHENTICATION_API/internal/auth"
	"AUTHENTICATION_API/internal/repository"
	"AUTHENTICATION_API/internal/service"
	store "AUTHENTICATION_API/internal/storage"
	"os"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

const version = "0.0.1"

func main() {

	//Load the Env
	_ = godotenv.Load()

	//Logger
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	//Config
	addr := os.Getenv("ADDR")
	cfg := config{
		addr: addr,
	}

	//storage

	mongoURI := os.Getenv("mongo_uri")

	db, err := store.Connect(mongoURI)
	if err != nil {
		logger.Fatal("Error Connecting to DB:", err)
	}

	logger.Info("Connected to Database")
	mongostore := store.NewMongoD(db)

	//repository
	userrepository := repository.NewUserRepository(mongostore)

	//auth
	secret := os.Getenv("JWT_SECRET")

	Authenticator := auth.Authenticator{
		Secret: secret,
	}

	//service
	userservice := service.NewUserService(userrepository, Authenticator)

	//application
	app := &application{
		config:    cfg,
		logger:    logger,
		service:   userservice,
		storage:   mongostore,
		repsitory: userrepository,
		auth:      Authenticator,
	}

	mux := app.mount()
	logger.Fatal(app.run(mux))
}
