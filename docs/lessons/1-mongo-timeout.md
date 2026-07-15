## Global Timeout on Mongo client

It took me a while to figure out that, setting `SetTimeout` on the client had an effect on the lifecycle of mongo change stream. 

Initially a timeout of 300 millisecond was set on the connection

```go
opts := options.Client().ApplyURI(uri).SetServerAPIOptions(serverAPI).SetTimeout(300 * time.Millisecond)

client, err := mongo.Connect(opts)

if err != nil {
	log.Panic(err)
}
```

I initially thought that this was affecting the connection, so I increased the timeout to 10 seconds, still no luck then I increased the value to 30 seconds.

Only after some trial and error (adding `log.Printf()` all over the place), I realise that the connection succeeded and the timeout was from 
```go

if err := changeStream.Err(); err != nil {
	log.Panicf("error from changeStream.Err \n %v \n", err)
}
``` 

The solution to this issue was still not obvious to me until some Googling and using the Gemini AI feature on google search did I realise this. 

Light reading from the reference below solidified my understanding of how the timeout works and its inheritance properties. 

## Solution 

To resolve this, I removed the `SetTimeout` completely, then set `timeout` on a per-query basis using Go contexts.

```go

opts := options.Client().ApplyURI(uri).SetServerAPIOptions(serverAPI)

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


```


### Reference
- [Client Side Operations Timeout Proposal for MongoDB](https://github.com/mongodb/specifications/blob/master/source/client-side-operations-timeout/client-side-operations-timeout.md)

- [Limit Server Execution Time Doc](https://www.mongodb.com/docs/drivers/go/current/connect/connection-options/csot/)
