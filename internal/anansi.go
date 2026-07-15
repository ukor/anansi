// Package internal
package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func App() {
	databaseClient := ConnectToDatabase()

	defer func() {
		if err := databaseClient.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	database := databaseClient.Database("anansi_database")

	col := database.Collection("ananse_col")

	pipeline := mongo.Pipeline{bson.D{{Key: "$match", Value: bson.D{{Key: "operationType", Value: "insert"}}}}}
	changeStream, err := col.Watch(context.TODO(), pipeline)
	if err != nil {
		log.Panicf("Error from change stream watch %v \n\n", err)
	}

	go func() {
		defer changeStream.Close(context.TODO())

		for changeStream.Next(context.TODO()) {
			fmt.Println(changeStream.Current)
			var event bson.M
			if err := changeStream.Decode(&event); err != nil {
				panic(err)
			}

			output, err := json.MarshalIndent(event["fullDocument"], "", "  ")
			if err != nil {
				log.Panicf("Error from JSON MarshalIndent -: %v \n\n", err)
			}

			fmt.Printf("\n output is => \n %s\n", output)
		}
		if err := changeStream.Err(); err != nil {
			log.Panicf("Error from changeStream.Err \n %v \n", err)
		}
	}()

	for i := range 10 {

		result, err := col.InsertOne(context.TODO(), bson.D{{Key: "name", Value: "anansi"}, {Key: "command", Value: fmt.Sprintf("%s %d", "test InsertOne", i)}, {Key: "counter", Value: int64(i) + time.Now().UnixMilli()}})
		if err != nil {
			log.Panicf("Error from InsertOne, \n %v \n", err)
		}

		fmt.Println(result)

	}

	// block the process from quiting
	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	fmt.Println("anansi is running. Press CTRL + c to exit...")

	sig := <-quit

	fmt.Printf("\n Recieved - %v, Initiating graceful shutdown... \n", sig)
}
