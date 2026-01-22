# Go REST API

A production-ready REST API built with Go, following clean architecture principles.

## Features

- **Clean Architecture**: Clear separation of concerns across handlers, services, and stores
- **Chi Router**: Fast and lightweight HTTP router
- **PostgreSQL**: Robust relational database with pgx driver
- **Structured Logging**: JSON logging with slog
- **Input Validation**: Request validation with go-playground/validator
- **Graceful Shutdown**: Proper server shutdown handling
- **Security**: Bcrypt password hashing, prepared statements
- **Middleware**: Request ID tracking, logging, panic recovery
- **Environment Config**: Configuration via environment variables

## Project Structure

```
go-rest-api/
├── cmd/api/               # Application entry point (minimal wiring)
├── internal/
│   ├── config/           # Configuration management
│   ├── domain/           # Domain models
│   ├── store/            # Data access layer
│   │   └── postgres/     # PostgreSQL implementation
│   ├── service/          # Business logic
│   ├── handler/          # HTTP handlers
│   ├── middleware/       # HTTP middleware
│   └── server/           # HTTP server and routing
├── pkg/
│   ├── logger/           # Structured logging
│   └── password/         # Password utilities
├── migrations/           # Database migrations
└── docker-compose.yml    # PostgreSQL container
```

## Prerequisites

- Go 1.23 or later
- PostgreSQL 16
- Docker (optional, for running PostgreSQL)

## Getting Started

### 1. Clone the repository

```bash
cd go-rest-api
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Set up environment variables

Create a `.env` file:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
DATABASE_URL=postgres://postgres:postgres@localhost:5432/goapi?sslmode=disable
```

### 4. Start PostgreSQL

Using Docker:

```bash
make docker-up
```

Or use your own PostgreSQL instance.

### 5. Run migrations

Install golang-migrate:

```bash
# macOS
brew install golang-migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/

# Windows
# Download from https://github.com/golang-migrate/migrate/releases
```

Run migrations:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/goapi?sslmode=disable"
make migrate-up
```

### 6. Run the application

```bash
make run
```

The server will start on `http://localhost:8080`

### 7. Test the API

Health check:

```bash
curl http://localhost:8080/health
```

Create a user:

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "name": "John Doe",
    "password": "securepass123"
  }'
```

List users:

```bash
curl http://localhost:8080/api/v1/users
```

Get user by ID:

```bash
curl http://localhost:8080/api/v1/users/{uuid}
```

Update user:

```bash
curl -X PUT http://localhost:8080/api/v1/users/{uuid} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith"
  }'
```

Delete user:

```bash
curl -X DELETE http://localhost:8080/api/v1/users/{uuid}
```

## API Endpoints

| Method | Endpoint              | Description          |
|--------|-----------------------|----------------------|
| GET    | /health               | Health check         |
| POST   | /api/v1/users         | Create user          |
| GET    | /api/v1/users         | List users (paginated)|
| GET    | /api/v1/users/{id}    | Get user by ID       |
| PUT    | /api/v1/users/{id}    | Update user          |
| DELETE | /api/v1/users/{id}    | Delete user          |

## Makefile Commands

- `make help` - Show all available commands
- `make build` - Build the application
- `make run` - Run the application
- `make test` - Run tests
- `make docker-up` - Start PostgreSQL container
- `make docker-down` - Stop PostgreSQL container
- `make migrate-up` - Run database migrations
- `make migrate-down` - Rollback migrations
- `make lint` - Run linter
- `make tidy` - Tidy go modules

## Architecture

### Clean Architecture Layers

1. **Domain** (`internal/domain`): Pure business entities with no external dependencies
2. **Store** (`internal/store`): Data access abstraction with interfaces and implementations
3. **Service** (`internal/service`): Business logic that orchestrates stores
4. **Handler** (`internal/handler`): HTTP transport layer
5. **Server** (`internal/server`): HTTP server and routing configuration

### Server Struct Pattern

The `internal/server` package encapsulates all HTTP server concerns:
- Router setup and middleware configuration
- Route registration and endpoint mapping
- Server lifecycle management (startup, graceful shutdown)
- Keeps `main.go` minimal and focused on dependency wiring
- Scalable pattern for adding new domains as the application grows

### Dependency Injection

All dependencies are created and wired in `cmd/api/main.go` (~50 lines), demonstrating:
- Constructor injection throughout all layers
- Programming to interfaces
- Easy testability and swapping of implementations
- Clear separation between wiring (main.go) and routing (server package)

### Context Propagation

Every method accepts `context.Context` as the first parameter, enabling:
- Request cancellation
- Timeouts
- Request tracing
- Passing request-scoped values

## Security

- **Password Hashing**: Bcrypt with cost factor 12
- **SQL Injection Prevention**: Parameterized queries with pgx
- **Input Validation**: Request validation with struct tags
- **Error Handling**: Generic errors to clients, detailed logs server-side
- **Timeouts**: Read/write/idle timeouts configured

## Testing

Run tests:

```bash
make test
```

The architecture supports easy testing with mock interfaces for stores and services.

## Future Enhancements

- Authentication/authorization (JWT)
- Rate limiting
- CORS middleware
- API versioning
- Integration tests
- Docker containerization
- CI/CD pipeline
- Additional domain entities

## License

MIT
