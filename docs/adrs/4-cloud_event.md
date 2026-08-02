# Title: Cloud Events

## Status:
Approved

## Context 
The project is highly dependent on listening and processing event stored via a database transaction; so it make sense to standardise how the events are stored irrespective of their origin, destination and data. 
To achieve this I considered the [Cloud Event Specification](https://cloudevents.io/).

A spec designed to standardise how events are structured and moved within services in distributed systems or microservice environment


## Decision
The entire goal of Anansi is to process events, I have decided to build upon the `cloud event specification`. This decision helps in standardising the structure of each message and also make it align with industry standard.

```
{
    "specversion" : "1.0",
    "type" : "com.github.pull_request.opened",
    "source" : "https://github.com/cloudevents/spec/pull",
    "subject" : "123",
    "id" : "A234-1234-1234",
    "time" : "2018-04-05T17:31:00Z",
    "comexampleextension1" : "value",
    "comexampleothervalue" : 5,
    "datacontenttype" : "text/xml",
    "data" : "<much wow=\"xml\"/>"
}
```

The `json object` above was from https://github.com/cloudevents/spec/blob/main/cloudevents/spec.md#example 

More examples can be found in [Sending and receiving cloudevents with amazon eventbridge](https://aws.amazon.com/blogs/compute/sending-and-receiving-cloudevents-with-amazon-eventbridge/) and [Cloudevents—Event sourcing guide](https://www.eventsourcing.dev/first-principles/cloudevents)

Although CloudEvents allows for extension, it also discourages attaching destination to the `Event`, the data stored in the outbox collection will be regarded as the `postage`.

A postage will contain the routing information(destination) and the event(letter). The information allows `Anansi` to send messages via AMQP 

The structure of the data stored in the collection will take this form

```json

{
    "_id": "string", // required
    "exchangeName": "string", // required 
    "routingKey": "string", // required
    "event": {}, // Cloudevent Object
}
```


In production, application will not publish messages directly to the queue. So every outbox document(row) MUST include `exchangeName` and `routingKey` at the root level alongside  the event payload, giving `Anansi` the precise delivery instructions it needs.

## Consequence  

### Positive

* **Standard Structure:** Building on the cloud event spec gives the message a structure that is standard and predictable

* **Simplified communication:** By using the same event everywhere, the communication and process becomes simplified (Basig, 2021)


### Negative
* **Payload Overhead:** CloudEvents adds mandatory metadata fields to every message, which increases storage and network payload sizes 

* **Vendor Lock-in:** The addition of `excahngeName` and `routingKey` in the outbox collection has lock Anansi to `AMQP` which is actively used by RabbitMQ and lavinMQ. This is not a concern right now as Anansi is designed for that ecosystem. This might lead to breaking changes if the need to support other protocol comes up


## Reference 
- Basig, L., & Lazzaretti, F. (2021). Reliable Messaging Using the CloudEvents Router (Doctoral dissertation, OST Ostschweizer Fachhochschule).

- Sending and receiving cloudevents with amazon eventbridge | aws compute blog. (2024, March 14). https://aws.amazon.com/blogs/compute/sending-and-receiving-cloudevents-with-amazon-eventbridge/

- Takalkar, J. (2026, January 4). Cloudevents: The missing standards of event-driven architecture. Medium. https://medium.com/@jittakal/cloudevents-the-missing-standards-of-event-driven-architecture-50b92ee03935

- Team, G. (n.d.). Cloudevents—Event sourcing guide. Retrieved August 2, 2026, from https://www.eventsourcing.dev/first-principles/cloudevents



