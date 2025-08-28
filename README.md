
## Summary

This is the implementation of the Lunar Rockets code challenge by Victor Ferrer Posa.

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

Then, in order to get the status of a particular rocket (`jq` helps reading the JSON):

```
curl -s -X GET localhost:8080/rockets=<<rocket uuid>>
```

Sample:

```
curl -s -X GET localhost:8080/rockets?f9fd3459-ed56-5d78-b1fe-b547966417b9 | jq .
{
  "rocket_id": "f9fd3459-ed56-5d78-b1fe-b547966417b9",
  "seq_number": 1,
  "speed": 500,
  "type": "Titan-IIID",
  "mission": "APOLLO_SOYUZ",
  "exploded_reason": ""
}

```

To get all rockets (ordered by their ID):

```
 curl -X GET -s localhost:8080/rockets/ | jq .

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

Also you can run the E2E tests with: 

```
go test -v -coverprofile=/tmp/cover lunar_rockets/e2e/ 
ok  	lunar_rockets/e2e	5.577s	coverage: 94.0% of statements

```

## Project structure and tech stack

### cmd/lunar_rockets

Program entrypoint. Eventually this will be the entrypoint of a `docker` image.

### e2e

End to end tests and auxiliary code (stages, options and assertions).

### Infrastructure/sqllite

Code that connects to the in-memory database and executes DDL statements to create the DB schema.

### Internal

- API: Web handlers and models.
- Domain: Domain objects (`message` and `rocket aggregate`).
- Repository: Two repositories for the above entities.
- Snapshot: A snapshot manager that reconstructs the rocket state from the events and stores snapshots when all messages are account for.
- `service.go`: Component initialization and bootstrap.

## Design decisions

### High level components

The approach taken, given the requirements and time constraints, is to create a simple `Event Sourcing` service with three main functionalities:

- A `message writer` that stores incoming messages into a persistent storage. This message storage will be our source of truth.
No semantic validation is to be done at this point, besides checking for duplicated messages (which will be just ignored for idempotency).

- A `snapshot manager` that will calculate the latest state (snapshot) for a given rocket and store it in the database, as long as all the pending messages have arrived. If there are missing events, the snapshot will not be calculated in order to avoid returning inconsistent information to the user (like, a negative speed value if a `RocketSpeedIncreased` message is temporarily lost).
- The strategy for calculating the snapshot is an `eager` one. See `Points of Discussion: Snapshot strategy`.

- A `snapshot reader` that will read the available snapshots from the database.

The usage of these three components introduces a decoupling point between writing messages and calculating and reading snapshots. We could even use such decoupling point to separate both components in services that could be scaled up independently.

### Database entities

Messages:

```
	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		rocket_id TEXT not NULL,
		message_number INTEGER not null,
		message_type TEXT NOT NULL,
		payload TEXT NOT NULL,
		message_time TIMESTAMP NOT NULL,
		UNIQUE(rocket_id, message_number)
	);
```

There is a `unique` constraint in the pair (`rocket_id` and `message_number`). This prevents duplicated events to be stored if received more than once.

Also, to simplify the management of the different messages types, the payload is stored as `TEXT` and deserialized when needed (namely, to apply the message on top of the current snapshot).

Snapshots:

```
	CREATE TABLE IF NOT EXISTS snapshots (
		id TEXT PRIMARY KEY,
		rocket_id TEXT not NULL,
		seq_number INTEGER NOT NULL,
		type TEXT NOT NULL,
		speed INTEGER NOT NULL,
		mission TEXT NOT NULL,
		exploded_reason TEXT,
		UNIQUE(rocket_id, seq_number)
	);
```
This is a projection of the state of the rocket after the receival of the messages. As discussed above, this is not the source of truth (messages are) and it will not be recalculated until all the messages with lower sequence numbers are accounted for.

## Testing strategy

Given the time constraints, I have taken the approach of having just end-to-end test cases that cover all the use cases:

- Receiving messages of each type and getting the status of the rocket.
- Receive duplicated messages.
- Receive out of order messages.
- Retrieve both all snapshots and by ID.

A better approach would be to also include unit tests in places where algorithm complexity is found (like when applying domain events or when deciding whether the snapshot should be calculated or not).

## Shortcuts taken

### DBMS

I have chosen `SQL-Lite3` in-memory database in order to speed up development. This is obviously not suitable for production and instead something like an external `PostgreSQL` database should be used, which should include:
- Configuration settings injected via environment variables.
- Migration files should be kept in order to store and apply any future schema changes. If `K8s` is going to be chosen as the container orchestator, such migration is to be done in an init container.
 
To swap `SQL-Lite` by other more serious DBMS, we should expect minimal changes in the code, as the database connection is passed via dependency injection.

### Docker

I wanted to focus on the functionality and the test coverage so I have not added the usual Docker image. Such ouput is the most reasonable output for production services (even a `helm chart` with all the K8s resources related to the service would be appropriate.).

### Missing functionalities

Also, the service does not implement:
- Configuration: Port and database connection settings are hardcoded.
- Proper signal catching and graceful shutdown.
- Logging: Only the access logs from the web server are available, as well as some error logs from the Snapshot manager.
- Caching.
- Monitoring.

## Points of discussion

### Snapshot strategy

The strategy for calculating snapshots used in this implementations is an `eager` one. What does that mean? It means that whenever an event is stored for a rocket, we try to update the rocket snapshot (we do so in the message handler although in a separate Go routine).

This has some advantages:
- Faster to implement. Also less complex and less error prone.
- Snapshots are made available for the customer faster.

And some drawbacks:
- This puts a lot of pressure on the database as whenever an event is received, we check if we can rebild the snapshot by querying the rocket events whose sequence number is higher than the snapshot sequence number.

Other alternatives to calculate the snapshot could be:
- Do it every X seconds.
- Do it every X messages received.

Usually, we could know which strategy is better if we knew the traffic patterns, for instance:
- What is the expected peak load?
- When a message is misplaced, how long does it usually take to arrive?
- etc.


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