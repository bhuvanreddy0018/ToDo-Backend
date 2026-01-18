# ToDo Backend API

A Go backend API server for managing a simple To-Do list with JWT authentication, PostgreSQL database, and comprehensive logging.

## Features

- CRUD operations for tasks
- JWT-based authentication
- Authorization (only task owners can update/delete)
- Persistent logging with timestamped files
- Health check endpoint
- Comprehensive unit tests (>85% coverage)

## Project Structure

```
todo-backend/
├── cmd/server/          # Application entry point
├── internal/            # Private application code
│   ├── config/         # Configuration management
│   ├── database/       # Database connection and migrations
│   ├── handlers/       # HTTP handlers
│   ├── logger/         # Logging utilities
│   ├── middleware/     # HTTP middleware
│   ├── models/         # Data models
│   ├── repository/     # Data access layer
│   └── services/       # Business logic
├── pkg/                # Public packages
│   └── jwt/           # JWT utilities
└── tests/              # Unit tests
```

## Setup

1. Install dependencies:
   ```bash
   go mod download
   ```

2. Set up PostgreSQL database

3. Copy `.env.example` to `.env` and configure:
   ```bash
   cp .env.example .env
   ```

4. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

## API Endpoints

- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login and get JWT token
- `GET /health` - Health check (no auth)
- `POST /api/tasks` - Create task (auth required)
- `GET /api/tasks/:id` - Get task by ID (auth required)
- `PUT /api/tasks/:id` - Update task (auth + owner required)
- `DELETE /api/tasks/:id` - Delete task (auth + owner required)

## Testing

Run tests with coverage:
```bash
go test -v -cover ./...
```
