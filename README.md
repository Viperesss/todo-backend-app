# TODO Backend App

A REST API for user management written in Go. The project uses PostgreSQL for data storage and separates HTTP transport, application logic, and data access.

## Features

- Create users.
- Retrieve a user by ID.
- Retrieve a paginated list of users (`limit`, `offset`).
- Partially update users (`PATCH`).
- Delete users.
- Validate incoming requests and domain entities.
- Handle application errors with appropriate HTTP status codes.
- HTTP middleware: request IDs, request logging, and panic recovery.
- Graceful HTTP server shutdown.
- PostgreSQL database migrations.
- Unit tests for the service layer and HTTP handlers.

The user management functionality is implemented and has been manually tested with Postman.

## Tech Stack

- **Go** — programming language.
- **net/http** — HTTP server and routing.
- **PostgreSQL** — database.
- **pgx** — PostgreSQL driver and connection pool.
- **Docker Compose** — local development environment.
- **golang-migrate** — database migrations.
- **Zap** — structured logging.
- **envconfig** — configuration through environment variables.
- **validator** — request validation.
- **Testify, Mockery** — testing and mock generation.

## Architecture

The project is organized by feature. Shared infrastructure lives in `internal/core`, while feature-specific code is located in `internal/features`.

The users feature is split into three layers:

- **Transport** — HTTP routes, request handling, and response generation.
- **Service** — application logic.
- **Repository** — PostgreSQL data access.

Dependencies between layers are defined through interfaces. This keeps business logic independent of infrastructure and allows it to be tested with mocks.

```text
HTTP request
    |
    v
HTTP handler
    |
    v
Service
    |
    v
Repository interface
    |
    v
PostgreSQL repository
    |
    v
PostgreSQL
```

`PATCH` requests use a generic `Nullable[T]` type to distinguish an omitted field from a field explicitly set to `null`.

## Project Structure

```text
.
├── cmd/
│   └── todoapp/           # Application entry point
├── internal/
│   ├── core/              # Shared application components
│   │   ├── domain/
│   │   ├── errors/
│   │   ├── logger/
│   │   ├── repository/
│   │   └── transport/
│   └── features/
│       └── users/
│           ├── repository/
│           ├── service/
│           └── transport/
├── migrations/            # SQL migrations
├── .env.example
├── Dockerfile
├── docker-compose.yaml
├── Makefile
├── go.mod
└── go.sum
```

## Getting Started

### Requirements

- Go version specified in `go.mod`.
- Docker and Docker Compose.
- Make.

### 1. Clone the repository

```bash
git clone https://github.com/Viperesss/todo-backend-app.git
cd todo-backend-app
```

### 2. Create the configuration file

```bash
cp .env.example .env
```

Example environment variables:

```dotenv
HTTP_ADDR=:5050
HTTP_SHUTDOWN_TIMEOUT=30s

POSTGRES_USER=user
POSTGRES_PASSWORD=password
POSTGRES_DB=db
POSTGRES_TIMEOUT=10s

LOGGER_LEVEL=DEBUG
```

### 3. Start PostgreSQL

```bash
make env-up
```

### 4. Set up port forwarding

```bash
make env-port-forward
```

### 5. Apply database migrations

```bash
make migrate-up
```

### 6. Run the application

```bash
make todoapp-run
```

By default, the server listens on `http://localhost:5050`. The API uses the `/api/v1` prefix.

## API

Base URL: `http://localhost:5050/api/v1`.

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/users` | Create a user |
| `GET` | `/users` | List users |
| `GET` | `/users/{id}` | Get a user |
| `PATCH` | `/users/{id}` | Partially update a user |
| `DELETE` | `/users/{id}` | Delete a user |

### Request Examples

Create a user:

```bash
curl -X POST http://localhost:5050/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Alex Smith",
    "phone_number": "+12345678901"
  }'
```

List users with pagination:

```bash
curl "http://localhost:5050/api/v1/users?limit=20&offset=0"
```

Get a user:

```bash
curl http://localhost:5050/api/v1/users/1
```

Partially update a user:

```bash
curl -X PATCH http://localhost:5050/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": null
  }'
```

Delete a user:

```bash
curl -X DELETE http://localhost:5050/api/v1/users/1
```

### Error Handling

API errors are returned as JSON:

```json
{
  "message": "failed to get user",
  "error": "user with id=`123`: not found"
}
```

HTTP status codes:

| HTTP Status | Description |
|---|---|
| `400 Bad Request` | Invalid request or validation error |
| `404 Not Found` | Resource not found |
| `409 Conflict` | Data conflict |
| `500 Internal Server Error` | Internal server error |

## Testing

Run all tests:

```bash
make tests
```

Run tests with verbose output:

```bash
make tests-v
```

Run service layer tests:

```bash
make tests-service
make tests-service-v
```

Run HTTP handler tests:

```bash
make tests-http
make tests-http-v
```

Mockery-generated mocks are used to isolate dependencies during testing.

## Useful Make Commands

| Command | Description |
|---|---|
| `make env-up` | Start PostgreSQL |
| `make env-down` | Stop the environment |
| `make env-cleanup` | Stop the environment and remove volumes |
| `make env-port-forward` | Start PostgreSQL port forwarding |
| `make env-port-close` | Stop port forwarding |
| `make todoapp-run` | Run the application |
| `make migrate-up` | Apply migrations |
| `make migrate-down` | Roll back migrations |
| `make migrate-create seq=name` | Create a migration |
| `make tests` | Run tests |
| `make tests-v` | Run tests with verbose output |

> `make env-cleanup` removes Docker volumes, including the volume containing PostgreSQL data.

## Project Status

The user management feature is implemented. The initial database migration also creates a `tasks` table, but the task management API and application logic have not been implemented yet.
