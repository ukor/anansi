package internal

import "context"

func run() {
	database := ConnectToDatabase()

	database.Collection("order_outbox_stream").Watch(context.TODO())
}
