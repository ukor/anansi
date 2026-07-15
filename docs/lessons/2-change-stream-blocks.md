## Mongo Change Stream Blocks

I have the connection, ping, and insert setup and tested; what is left is to make sure that Anansi can capture the `insert` ops event on a given mongo collection.

It is in this process that I found out that the Mongo change stream listener blocks. What do I mean?

Given a function like (for brevity, I have removed some err checking and defer statement)

```go
func App() {
    databaseClient := ConnectToDatabase()

    database := databaseClient.Database("doc_database")

    col := database.Collection("some_duck_col")

    pipeline := mongo.Pipeline{
	bson.D{
	    {Key: "$match", Value: bson.D{{Key: "operationType", Value: "insert"}}}
	}
    }
    changeStream, err := col.Watch(context.TODO(), pipeline)

    for changeStream.Next(context.TODO()) {
	fmt.Println(changeStream.Current)
    }
    if err := changeStream.Err(); err != nil {
	log.Panicf("error from changeStream.Err \n %v \n", err)
    }

    for i := range 10 {

	result, err := col.InsertOne(context.TODO(), bson.D{
	    {Key: "name", Value: "duck duck go"}, 
	    {Key: "counter", Value: int64(i) + time.Now().UnixMilli()}
	})

    }

    // block the process from quitting
    quit := make(chan os.Signal, 1)

    signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

    fmt.Println("Press CTRL + c to exit...")

    sig := <-quit

    fmt.Printf("\n Recieved - %v, Initiating graceful shutdown... \n", sig)
}

```

in the code above 

- connect to a MongoDB instance and collection
- Watch the collection for insert operations
- Listen for changes
- Insert 10 documents into the collection
- Wait for the user or OS to terminate the process

All seems fair and fine until the program is run, you realise that the insert operations never happen; why, you may wonder. 
Maybe after some minutes, you realise that listening for a change stream is a blocking operation, so you do the next logical thing: you move the listening part of the code just between the `insert` operation and the `quit` variable declaration.

Voila, the insert works now, and you can see the insert event being intercepted by the change stream listener. All is done, except you have just created a new problem.

** The graceful shutdown feature does not work as expected **, why??

Because the ** change stream is blocking! **.

## Solution - Go Routine 

> [!IMPORTANT]
> Anytime there is a long-running blocking loop like a Mongo change stream, reading from a message queue, and you want the application to do something else after the operation. 
> The long-running blocking loop must go inside a **goroutine** 

```go

func App() {

    // ...

    pipeline := mongo.Pipeline{bson.D{{Key: "$match", Value: bson.D{{Key: "operationType", Value: "insert"}}}}}

    changeStream, err := col.Watch(context.TODO(), pipeline)
    if err != nil {
	log.Panicf("change stream watech error %v \n\n", err)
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
		// this is from the Nigeria pigin english,
		// which translate to - this is where the problem happened!
		log.Panicf("omo na here kasala burst ooh! -: %v \n\n", err)
	    }

	    fmt.Printf("\n output is => \n %s\n", output)
	}
	if err := changeStream.Err(); err != nil {
	    log.Panicf("kasala burst for changeStream.Err \n %v \n", err)
	}
    }()


    for i := range 10 {

	result, err := col.InsertOne(context.TODO(), bson.D{
	    {Key: "name", Value: "duck duck go"}, 
	    {Key: "counter", Value: int64(i) + time.Now().UnixMilli()}
	})

    }

    // ...
}
```
