// Package internal
package internal

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func App() {
	databaseClient := ConnectToDatabase()

	defer func() {
		if err := databaseClient.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	database := databaseClient.Database("anansi_database")

	result, err := database.Collection("ananse_col").InsertOne(context.TODO(), bson.D{{Key: "name", Value: "anansi"}, {Key: "command", Value: "test InsertOne"}})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result)
}
