package storage

import "go.mongodb.org/mongo-driver/mongo"

type MongoStore struct {
	db *mongo.Database
}

func NewMongoD(db *mongo.Database) *MongoStore {
	return &MongoStore{
		db: db,
	}
}
