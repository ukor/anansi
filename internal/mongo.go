package internal

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func ConnectToDatabase() *mongo.Database {
	uri := ""

	if uri == "" {
		log.Fatal("Mongo Url is not set")
	}

	serverApi := options.ServerAPI(options.ServerAPIVersion1).SetStrict(true).SetDeprecationErrors(true)

	opts := options.Client().ApplyURI(uri).SetServerAPIOptions(serverApi).SetTimeout(30 * time.Millisecond)

	client, err := mongo.Connect(opts)
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := client.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	var pingResult bson.M
	if err := client.Database("admin").RunCommand(context.TODO(), bson.D{{Key: "ping", Value: 1}}).Decode(&pingResult); err != nil {
		panic(err)
	}

	database := client.Database("")

	return database
}
