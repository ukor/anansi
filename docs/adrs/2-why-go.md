
# Title: Go as the programming language of choice

## Status:
Approved

## context
This project was inspired by a problem I am facing while working on a NodeJs codebase.
Naturally Typescript would have been the language of choice but after hurdles with deployment and dependency management with PNPM I thought it will be great to have a single binary that is fast support, Type without any extra tooling or build process. 

Go was the only language that fit the box for me. I did consider C++ for a brief period tho.


## Decision
Go offer speed, native concurrency and a single binary that run as daemon and does not require a Node runtime which also improve deployment process. 
It also offer me the opportunity to learn and understand the language more.

## Consequence  

### Positive

* **Native concurrency support:** CDC tools are fundamentally I/O-bound pipeline systems (read from MongoDB $\rightarrow$ transform $\rightarrow$ publish to RabbitMQ). Go’s goroutines and channels are purpose-built for managing streaming data, backpressure, and worker pools efficiently.

* **Strong ecosystem for your stack:** Go has official, highly mature drivers for both components of your stack: the official MongoDB Go Driver (which has excellent support for Change Streams and resume tokens) and amqp091-go for RabbitMQ.

* **Memory footprint:** Compared to V8 (Node.js), Go’s memory footprint is typically much smaller and more predictable, making Anansi cheaper to run continuously in the background.

* **Eliminates extra tooling for Type:**

* **Education:** I get to learn a new language and learn about it inner workings.

### Negative
* **Learning curve and new mental model:** Because I am fairly still new at Go, I will need to understand context and pointers. This may impact the speed at which I get the first MVP


