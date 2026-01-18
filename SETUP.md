# ToDo Backend - Setup and Running Guide

## Prerequisites

1. **Go** (version 1.21 or higher)
2. **PostgreSQL** (version 12 or higher)
3. **Make** (optional, for using Makefile commands)

## Setup Steps

### 1. Install Dependencies

```bash
go mod download
go mod tidy
```

### 2. Database Setup

1. Create a PostgreSQL database:
```sql
CREATE DATABASE todo_db;
```

2. Update `.env` file with your database credentials:
```bash
cp .env.example .env
# Edit .env with your database settings
```

### 3. Run Migrations

The migrations will run automatically when the server starts. Alternatively, you can run them manually:

```bash
psql -U postgres -d todo_db -f internal/database/migrations/001_create_tables.sql
```

### 4. Run the Server

```bash
# Using Make
make run

# Or directly
go run cmd/server/main.go
```

The server will start on port 8080 (or the port specified in your `.env` file).

## Testing

### Run All Tests

```bash
go test ./tests/... -v
```

### Run Tests with Coverage

```bash
make cover
# or
go test ./tests/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## API Endpoints

### Public Endpoints

- `GET /health` - Health check (no authentication required)

### Authentication Endpoints

- `POST /api/auth/register` - Register a new user
  ```json
  {
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }
  ```

- `POST /api/auth/login` - Login and get JWT token
  ```json
  {
    "email": "test@example.com",
    "password": "password123"
  }
  ```

### Task Endpoints (Require Authentication)

All task endpoints require a JWT token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

- `POST /api/tasks` - Create a new task
  ```json
  {
    "description": "Complete the project"
  }
  ```

- `GET /api/tasks/:id` - Get a task by ID

- `PUT /api/tasks/:id` - Update a task (only owner can update)
  ```json
  {
    "description": "Updated description",
    "is_completed": true
  }
  ```

- `DELETE /api/tasks/:id` - Delete a task (only owner can delete)

## Logging

Log files are created automatically when the server starts with the format:
```
log_file_YYYYMMDD_HHMMSS.txt
```

All HTTP requests and server activities are logged to this file.

## Project Structure

```
todo-backend/
├── cmd/server/          # Application entry point
├── internal/            # Private application code
│   ├── config/         # Configuration
│   ├── database/       # Database connection & migrations
│   ├── handlers/       # HTTP handlers
│   ├── logger/         # Logging utilities
│   ├── middleware/     # HTTP middleware
│   ├── models/         # Data models
│   ├── repository/     # Data access layer
│   └── services/       # Business logic
├── pkg/jwt/           # JWT utilities
└── tests/             # Unit tests
```

## Notes

- The server implements graceful shutdown on SIGINT/SIGTERM
- All database operations use prepared statements for security
- Passwords are hashed using bcrypt
- JWT tokens expire after 24 hours (configurable)
- Only task owners can update or delete their tasks
