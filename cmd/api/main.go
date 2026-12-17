package main

import (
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
		logger.Info("Error Connecting to DB:", err)
	}
	logger.Info("Connected to Database")
	mongostore := store.NewMongoD(db)

	//application
	app := &application{
		config:  cfg,
		logger:  logger,
		storage: mongostore,
	}

	mux := app.mount()
	logger.Fatal(app.run(mux))
}
