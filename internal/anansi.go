// Package internal
package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type CloudEvent struct {
	ID              string      `json:"id"`
	Source          string      `json:"source"`
	SpecVersion     string      `json:"specVersion"`
	Type            string      `json:"type"`
	Subject         string      `json:"subject,omitempty"`
	Time            int64       `json:"time,omitempty"`
	DataContentType string      `json:"datacontenttype,omitempty"`
	DataSchema      string      `json:"dataschema,omitempty"`
	Data            interface{} `json:"data"`
}
type Postage struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	ExchangeName string        `json:"exchangeName"`
	RoutingKey   string        `json:"routingKey"`
	Status       string        `json:"status"`
	AddedAt      time.Time     `bson:"addedAt" json:"addedAt"`
	UpdatedAt    time.Time     `bson:"updatedAt" json:"updatedAt"`
	ProcessedAt  time.Time     `bson:"processedAt" json:"processedAt"`
	Event        CloudEvent
}

type ChangeEvent struct {
	ID            any     `bson:"_id"`
	OperationType string  `bson:"operationType"`
	FullDocument  Postage `bson:"fullDocument"`
	DocumentKey   any     `bson:"documentKey"`
}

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

	amqpURI := viper.GetString("AMQP_URI")
	if amqpURI == "" {
		log.Fatal("AMQP URI is not set")
	}
	amqpConnection, err := amqp.Dial(amqpURI)
	if err != nil {
		log.Panicf("AMQP connection error %v \n\n", err)
	}
	defer amqpConnection.Close()

	mqChannel, err := amqpConnection.Channel()
	if err != nil {
		log.Panicf("AMQP channel error %v \n\n", err)
	}
	defer mqChannel.Close()

	go func() {
		defer changeStream.Close(context.TODO())

		for changeStream.Next(context.TODO()) {
			fmt.Println(changeStream.Current)
			var event ChangeEvent
			if err := changeStream.Decode(&event); err != nil {
				panic(err)
			}

			// FullDocument will always be available as long as the operation is an insert ops
			// Since Anansi always listen for insert operations to the outbox collection, this is SAFE
			postage := event.FullDocument

			output, err := json.MarshalIndent(postage, "", "  ")
			if err != nil {
				log.Panicf("Error from JSON MarshalIndent -: %v \n\n", err)
			}

			fmt.Printf("\n output is => \n %s\n", output)

			payload, err := json.Marshal(postage.Event.Data)
			if err != nil {
				log.Panicf("Error from JSON Marshal postage message -: %v \n\n", err)
			}
			mqChannel.PublishWithContext(context.TODO(), postage.ExchangeName, postage.RoutingKey, false, false, amqp.Publishing{
				ContentType: postage.Event.DataContentType,
				Body:        payload,
			})
		}
		if err := changeStream.Err(); err != nil {
			log.Panicf("Error from changeStream.Err \n %v \n", err)
		}
	}()

	for i := range 10 {

		now := time.Now()

		event := CloudEvent{
			ID:              strconv.Itoa(i),
			Source:          "ng.com.ukor.anansi.simulation",
			SpecVersion:     "1.0",
			Type:            "ng.com.ukor.test_anansis",
			Subject:         "test.simulation",
			Time:            now.Unix(),
			DataContentType: "application/json",
			DataSchema:      "",
			Data: struct {
				Name    string `json:"name"`
				Command string `json:"command"`
				Counter int64  `json:"counter"`
			}{
				Name:    "anansi",
				Command: fmt.Sprintf("%s %d", "test InsertOne", i),
				Counter: int64(i) + time.Now().UnixMilli(),
			},
		}

		document := Postage{
			ID:           bson.ObjectID{},
			ExchangeName: "",
			RoutingKey:   "",
			Status:       "pending",
			AddedAt:      now,
			UpdatedAt:    now,
			ProcessedAt:  now,
			Event:        event,
		}

		result, err := col.InsertOne(context.TODO(), document)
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
