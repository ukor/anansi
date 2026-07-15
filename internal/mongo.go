package internal

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func ConnectToDatabase() *mongo.Client {
	uri := viper.GetString("MONGO_DB_URI")

	if uri == "" {
		log.Fatal("Mongo Url is not set")
	}

	uri = fmt.Sprintf("%s%s", uri, "&directConnection=true")

	serverAPI := options.ServerAPI(options.ServerAPIVersion1).SetStrict(true).SetDeprecationErrors(true)

	// timeout will be handled on per query basis,
	// because this timeout prevents change stream constantly listening for changes
	opts := options.Client().ApplyURI(uri).SetServerAPIOptions(serverAPI) //.SetTimeout(30 * time.Second)

	client, err := mongo.Connect(opts)
	if err != nil {
		log.Panic(err)
	}

	pingCtx, cancel := context.WithTimeout(context.TODO(), 10*time.Second)
	defer cancel()

	var pingResult bson.M
	if err := client.Database("admin").RunCommand(pingCtx, bson.D{{Key: "ping", Value: 1}}).Decode(&pingResult); err != nil {
		log.Panic(err)
	}

	log.Printf("\n ping result : %v", pingResult)

	return client
}
