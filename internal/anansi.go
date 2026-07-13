// Package internal
package internal

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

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

	// block the process from quiting
	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	fmt.Println("anansi is running. Press CTRL + c to exit...")

	sig := <-quit

	fmt.Printf("\n Recieved - %v, Initiating graceful shutdown... \n", sig)
}
