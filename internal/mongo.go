package internal

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func ConnectToDatabase() *mongo.Client {
	// uri := `mongodb://${appConfig.MONGO_USER}:${appConfig.MONGO_PASSWORD}@${appConfig.MONGO_HOST}:27017/${appConfig.MONGO_NAME}?authSource=admin`;

	uri := os.Getenv("MONGO_DB_URI")

	if uri == "" {
		log.Fatal("Mongo Url is not set")
	}

	serverAPI := options.ServerAPI(options.ServerAPIVersion1).SetStrict(true).SetDeprecationErrors(true)

	opts := options.Client().ApplyURI(uri).SetServerAPIOptions(serverAPI).SetTimeout(300 * time.Millisecond)

	client, err := mongo.Connect(opts)
	if err != nil {
		panic(err)
	}

	var pingResult bson.M
	if err := client.Database("admin").RunCommand(context.TODO(), bson.D{{Key: "ping", Value: 1}}).Decode(&pingResult); err != nil {
		panic(err)
	}

	fmt.Println(pingResult)

	return client
}
