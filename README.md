
# Go Key-Value Store

## Overview

A persistent command-line key-value database implemented in Go.
The project demonstrates database indexing, append-only storage,
transaction management, expiration, and structured data operations.

## Features

- Custom slice-based in-memory index without built-in maps.
- Persistent append-only storage using data.db.
- Database recovery through log replay.
- Key expiration and time-to-live management.
- Lexicographically ordered range queries.
- Transactions with commit and rollback.
- Hash and list data structures.
- Numeric increment and decrement operations.
- Automated testing and continuous integration.

## Project Architecture

| File | Responsibility |
|---|---|
| main.go | Command parsing and CLI responses |
| database.go | In-memory index and database operations |
| persistence.go | Append-only logging and database recovery |
| transactions.go | Transaction buffering, commit and rollback |
| collections.go | Hash and list operations |
| database_test.go | Automated unit tests |
| .github/workflows/ci.yml | Continuous integration and linting |

## Build Instructions

Install Go and clone the repository.

    git clone https://github.com/HellspawnCC/go-key-value-store.git
    cd go-key-value-store
    go build .

## Running the Database

    go run .

The database accepts commands through standard input and returns
responses through standard output.

## Supported Commands

| Command | Description |
|---|---|
| SET key value | Store or overwrite a value |
| GET key | Retrieve a value |
| DEL key | Delete a key |
| EXISTS key | Check whether a key exists |
| MSET k1 v1 k2 v2 | Store multiple values |
| MGET k1 k2 | Retrieve multiple values |
| EXPIRE key seconds | Set key expiration |
| TTL key | Return remaining lifetime |
| RANGE start end | Retrieve sorted keys within bounds |
| BEGIN | Start a transaction |
| COMMIT | Persist transaction changes |
| ABORT | Roll back transaction changes |
| HSET hash field value | Store a hash field |
| HGET hash field | Retrieve a hash field |
| HGETALL hash | Retrieve all hash fields |
| LPUSH key value | Insert at the beginning of a list |
| RPUSH key value | Insert at the end of a list |
| LPOP key | Remove the first list element |
| RPOP key | Remove the last list element |
| LRANGE key start stop | Retrieve list elements |
| INCR key | Increment an integer value |
| DECR key | Decrement an integer value |
| FLUSHDB | Clear the database |
| EXIT | Close the database |

## Persistence

Database modifications are recorded in data.db using JSON log
records. The log is replayed when the program starts to reconstruct
the database state.

Committed transactions are stored as a single transaction record.
Aborted transactions restore the previous in-memory state.

## Custom Index

The database uses a slice of entries instead of Go's built-in map.
Each entry stores a key, value, and expiration timestamp.

Key lookup uses linear search with O(n) time complexity.
Range queries return keys in lexicographic order.

## Error Handling

Commands validate argument counts and numeric input.
Persistence errors are checked before applying database changes.
Invalid commands return ERROR.

## Automated Testing

Run the unit tests:

    go test -v ./...

Check test coverage:

    go test -cover ./...

Run static analysis:

    go vet ./...

## Continuous Integration

GitHub Actions automatically checks formatting, static analysis,
linting, compilation, and automated tests.

## Limitations

The database is designed for single-process command-line usage.
Linear lookup becomes slower as the number of entries increases.
Hashes and lists are serialized within the existing value storage.
Recovery from partially written log records is not guaranteed.

## Conclusion

This project demonstrates the fundamental components of a
persistent key-value database without relying on built-in
dictionary structures or external database engines.
