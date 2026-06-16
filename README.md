# User API - Go Backend

A simple REST API to manage users with their date of birth. The API calculates and returns the user's age dynamically.

## Tech Stack

- Go 1.21+
- GoFiber (web framework)
- PostgreSQL (database)
- Uber Zap (logging)
- go-playground/validator (input validation)

## Prerequisites

- Go 1.21+ (https://golang.org/dl/)
- PostgreSQL with pgAdmin (already installed)

## Setup

### 1. Create Database

Open pgAdmin and create a database named `users_db`:

```sql
CREATE DATABASE users_db;
```

### 2. Create `.env` File

Create a `.env` file in the project root:

```
DATABASE_URL=postgres://postgres:your_password@localhost:5432/users_db?sslmode=disable
PORT=:3000
ENV=development
```

Replace `your_password` with your PostgreSQL password.

### 3. Install Dependencies

```bash
go mod download
go mod tidy
```

### 4. Run the Server

```bash
go run cmd/server/main.go
```

You should see logs showing the server is running on port 3000.

## API Endpoints

### 1. Create User
```bash
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

### 2. Get User by ID (with Age)
```bash
curl http://localhost:3000/api/users/1
```

Response:
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

### 3. Get All Users (Paginated)
```bash
# Default: page 1, 10 items
curl http://localhost:3000/api/users

# Custom: page 2, 5 items
curl "http://localhost:3000/api/users?page=2&page_size=5"
```

### 4. Update User
```bash
curl -X PUT http://localhost:3000/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'
```

### 5. Delete User
```bash
curl -X DELETE http://localhost:3000/api/users/1
```

## Input Validation

- **name**: Required, 2-100 characters
- **dob**: Required, format YYYY-MM-DD, must be a past date

## Run Tests

```bash
go test ./tests/...
```

## Database Schema

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Project Structure

```
cmd/server/main.go           - Entry point
config/config.go             - Environment variables
db/migrations/               - Database schema SQL
internal/handler/            - HTTP handlers
internal/service/            - Business logic
internal/repository/         - Database access
internal/routes/             - Route definitions
internal/middleware/         - Request logging & ID tracking
internal/models/             - Data structures
internal/logger/             - Logging setup
tests/                       - Unit tests
.env                         - Configuration
go.mod                       - Dependencies
```

## Troubleshooting

**Database connection error:**
- Make sure PostgreSQL is running
- Check DATABASE_URL in `.env` has correct password
- Verify `users_db` database exists

**Port 3000 already in use:**
- Change PORT in `.env` to `:3001` or another free port

**Module not found errors:**
- Run: `go mod download && go mod tidy`

That's it! 🚀
