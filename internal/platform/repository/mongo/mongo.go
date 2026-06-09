package mongo

import (
	"context"
	"time"
	"todo-service/internal/platform/config"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// this file contains MongoDB client initialization and helper functions for working with MongoDB

type MongoClient struct {
	client *mongo.Client
}

func (m *MongoClient) Database(name string) *mongo.Database {
	return m.client.Database(name)
}

func (m *MongoClient) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

func (m *MongoClient) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return m.client.Ping(ctx, nil)
}

func NewMongoClient(config config.Mongo) (*MongoClient, error) {

	clientOpts := options.Client().ApplyURI(config.URI)
	clientOpts.SetConnectTimeout(5 * time.Second)

	client, err := mongo.Connect(clientOpts)

	if err != nil {
		return nil, err
	}

	// Ping the database to ensure connection is established
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return &MongoClient{client: client}, nil
}
