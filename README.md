
## Running instructions

At the project's root folder, execute:

```
go run cmd/lunar_rockets/main.go
```

You should see the Web Server starting up:

```
 ┌───────────────────────────────────────────────────┐ 
 │                   Fiber v2.52.9                   │ 
 │               http://127.0.0.1:8080               │ 
 │       (bound on host 0.0.0.0 and port 8080)       │ 
 │                                                   │ 
 │ Handlers ............. 6  Processes ........... 1 │ 
 │ Prefork ....... Disabled  PID ............. 84918 │ 
 └───────────────────────────────────────────────────┘ 
```

Then, launch the test tool from the directory where it is stored:

```
rockets launch "http://localhost:8080/messages" --message-delay=500ms --concurrency-level=1
```

In the server logs, you can see the requests being logged:

```
23:12:01 | 200 |    1.004437ms | 127.0.0.1 | POST | /messages | -
23:12:01 | 200 |     452.112µs | 127.0.0.1 | POST | /messages | -
23:12:02 | 200 |     336.454µs | 127.0.0.1 | POST | /messages | -
23:12:02 | 200 |    1.355821ms | 127.0.0.1 | POST | /messages | -

```

Then, in order to get the status of a particular rocket (jq helps reading the JSON):

```
curl -s -X GET localhost:8080/rockets?id=f9fd3459-ed56-5d78-b1fe-b547966417b9 | jq .
{
  "rocket_id": "f9fd3459-ed56-5d78-b1fe-b547966417b9",
  "seq_number": 1,
  "speed": 500,
  "type": "Titan-IIID",
  "mission": "APOLLO_SOYUZ",
  "exploded_reason": ""
}

```

To get all rockets:

```
 curl -X GET -s localhost:8080/rockets/all | jq .

[
  {
    "rocket_id": "0e9e9df5-38fd-52e2-916f-c858b9eb4ea5",
    "seq_number": 1,
    "rocket_type": "Atlas-H",
    "speed": 500,
    "mission": "APOLLO"
  },
  {
    "rocket_id": "467cbde6-01a1-5883-b6df-9bb52c2a468d",
    "seq_number": 1,
    "rocket_type": "Thor-Agena",
    "speed": 500,
    "mission": "SKYLAB"
  },
  [...]
```


## Project structure and tech stack

### cmd/lunar_rockets

Program entrypoint. Eventually this will be the entrypoint of a Docker image.

### e2e

End to end tests and auxiliary code (stages, options and assertions).

### Infrastructure/sqllite

Code that connects to the in-memory database and executes DDL statements to create the DB schema.

### Internal

- API: The service bootstrap, web handlers and models.
- Domain: Domain objects (`message` and `rocket aggregate`).
- Repository: Two repositories for the above entities.
- Snapshot: A snapshot manager that reconstructs the rocket state from the events and stores snapshots when all messages are account for.

## Design decisions

The approach taken, given the requirements and time constraints, is to create a simple Event Sourcing service with two main components:
- A `HTTP handler` that stores incoming messages into a persistent storage. No semantic validation is to be done at this point, besides checking for duplicated messages (which will be just ignored for idempotency).
- A `Snapshot manager` that will:
    - Receive `GET` requests and return the latest state (snapshot) for a given rocket.
- The strategy for calculating the snapshot is an eager one. See "Point of Discussion: Snapshot strategy".

TODO: Diagram?

The usage of these two components introduces a decoupling point between writing and reading. We could even use such decoupling point to separate both components in services that could be scaled up independently.

## Testing strategy

Given the time constraints, I have taken the approach of having just end-to-end test cases that cover all the use cases:

- Receiving messages of each type and getting the status of the rocket.
- Receive duplicated messages.
- Receive out of order messages.

## Shortcuts taken

### DBMS
I have chosen `SQL-Lite3` in-memory database in order to speed up development. This is obviously not suitable for production and instead something like an external `PostgreSQL` database should be used, which should include:
- Configuration settings injected via environment variables.
- Migration files should be kept in order to store and apply any future schema changes. 
 
To fix this, expected changes in the code are minimal, as the database connection is passed via dependency injection.

### Docker

I wanted to focus on the functionality and the test coverage so I have not added the usual Docker image. Such ouput is the most reasonable output for production services (even a Helm Chart with all the K8s resources related to the service would be appropriate.).

### Missing functionalities

Also, the service does not implement:
- Proper signal catching and graceful shutdown.
- Logging: Only the access logs from the web server are available, as well as some error logs from the Snapshot manager
- Caching
- Monitoring

## Points of discussion

### Snapshot strategy

TODO: Why eager, options available

### Error handling

Malformed requests and duplicated events are answered with either a `400 Bad Request` or `409 Conflict` as it is the common practice. We don´t expect the customer to retry such requests.
In real life, we could consider saving the faulty request and try to fix it manually, after all, our customers are rockets flying millions of KMs away. 

### Speed change message

Would it be more reasonable, for future designs, sending an absolute speed measurement and not an increase? It would make the system more reliable as lost speed messages would break the calculation for the rest of the mission.

### Terminal status

The only status than seems terminal is defined by the `RocketExploded` event (can not the mission end in success?). It might be interesting to:
- Clean up related events?
- Moving them to cold storage?
- Consolidate them into a snapshot even if there are missing events?