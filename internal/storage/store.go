package storage

import "go.mongodb.org/mongo-driver/mongo"

type MongoStore struct {
	db    *mongo.Database
	users *mongo.Collection
}

func NewMongoD(db *mongo.Database) *MongoStore {
	return &MongoStore{
		db:    db,
		users: db.Collection("users"),
	}
}
func (m *MongoStore) Users() *mongo.Collection {
	return m.users
}
