# User API - Go Backend

A production-ready RESTful API built with Go, GoFiber, PostgreSQL, and SQLC. This API manages users with their date of birth and dynamically calculates their age.

## 🎯 Features

- **RESTful API** using GoFiber for fast HTTP handling
- **PostgreSQL Database** with type-safe queries using SQLC
- **Dynamic Age Calculation** - Age is calculated on-the-fly from the stored date of birth
- **Input Validation** using go-playground/validator with custom DOB validation
- **Logging** using Uber Zap for structured logging
- **Request ID Tracking** - Every request gets a unique ID for tracing
- **Pagination Support** - List users with configurable page and page_size
- **Error Handling** - Comprehensive error responses with proper HTTP status codes
- **Unit Tests** - Includes tests for age calculation logic
- **Graceful Shutdown** - Proper server shutdown handling

## 📋 Project Structure

```
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── config/
│   └── config.go                   # Configuration management
├── db/
│   ├── migrations/
│   │   └── 001_create_users_table.sql
│   └── sqlc/
│       ├── schema.sql              # SQLC schema
│       ├── queries.sql             # SQLC queries
│       └── sqlc.yaml               # SQLC configuration
├── internal/
│   ├── handler/
│   │   └── handler.go              # HTTP request handlers
│   ├── repository/
│   │   ├── repository.go           # Data access layer
│   │   └── db.go                   # Database initialization
│   ├── service/
│   │   └── service.go              # Business logic layer
│   ├── routes/
│   │   └── routes.go               # Route definitions
│   ├── middleware/
│   │   └── middleware.go           # Middleware (logging, request ID, etc.)
│   ├── models/
│   │   ├── models.go               # Data models and DTOs
│   │   ├── validator.go            # Custom validation rules
│   │   └── age.go                  # Age calculation utility
│   └── logger/
│       └── logger.go               # Logger initialization and utilities
├── tests/
│   └── age_test.go                 # Unit tests for age calculation
├── .env.example                    # Environment variables example
├── .gitignore                      # Git ignore rules
├── go.mod                          # Go module definition
├── go.sum                          # Go dependencies checksum
└── README.md                       # This file
```

## 🔧 Tech Stack

- **Go 1.21+** - Programming language
- **GoFiber v2.50** - Web framework (fast and lightweight)
- **PostgreSQL** - Relational database
- **PGX v5** - PostgreSQL driver for Go
- **SQLC** - Type-safe SQL code generator
- **Uber Zap** - Structured logging
- **go-playground/validator** - Input validation

## 📦 Prerequisites

Before running the application, ensure you have:

- **Go 1.21+** installed ([Download](https://golang.org/dl/))
- **PostgreSQL 12+** installed and running ([Download](https://www.postgresql.org/download/))
- **Git** installed for version control

## 🚀 Installation & Setup

### Step 1: Clone the Repository

```bash
git clone https://github.com/yourusername/go-user-api.git
cd go-user-api
```

### Step 2: Install Dependencies

```bash
go mod download
go mod tidy
```

### Step 3: Configure Environment Variables

Copy the example environment file and update it:

```bash
cp .env.example .env
```

Edit `.env` with your PostgreSQL credentials:

```env
DATABASE_URL=postgres://postgres:yourpassword@localhost:5432/users_db?sslmode=disable
PORT=:3000
ENV=development
```

### Step 4: Create PostgreSQL Database

Open PostgreSQL and create the database:

```sql
CREATE DATABASE users_db;
```

Or using `psql`:

```bash
psql -U postgres -c "CREATE DATABASE users_db;"
```

### Step 5: Run the Application

```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:3000`

You should see logs like:
```
{"level":"info","ts":1234567890.123,"logger":"","msg":"starting application","env":"development"}
{"level":"info","ts":1234567890.234,"logger":"","msg":"successfully connected to database"}
{"level":"info","ts":1234567890.345,"logger":"","msg":"migrations completed successfully"}
{"level":"info","ts":1234567890.456,"logger":"","msg":"starting server","port":":3000"}
```

## 🧪 Running Tests

Run all tests:

```bash
go test ./tests/...
```

Run tests with verbose output:

```bash
go test -v ./tests/...
```

Run with coverage:

```bash
go test -cover ./tests/...
```

Run specific test:

```bash
go test -run TestCalculateAge ./tests/...
```

## 📚 API Endpoints

### Health Check

Check if the API is running:

```bash
GET /health

Response (200 OK):
{
  "status": "healthy",
  "message": "API is running"
}
```

### Create User

Create a new user:

```bash
POST /api/users

Request body:
{
  "name": "Alice",
  "dob": "1990-05-10"
}

Response (201 Created):
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID

Retrieve a user with calculated age:

```bash
GET /api/users/1

Response (200 OK):
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

### Update User

Update user information:

```bash
PUT /api/users/1

Request body:
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}

Response (200 OK):
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

Delete a user:

```bash
DELETE /api/users/1

Response (204 No Content)
```

### List All Users (with Pagination)

List all users with pagination:

```bash
GET /api/users?page=1&page_size=10

Response (200 OK):
{
  "data": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 34
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

Query parameters:
- `page`: Page number (default: 1)
- `page_size`: Items per page, max 100 (default: 10)

## 📝 Request Validation Rules

### Create/Update User

- `name`: Required, 2-100 characters
- `dob`: Required, valid date in format `YYYY-MM-DD`, must be a past date, max 150 years old

### Error Response

```json
{
  "error": "Validation failed",
  "fields": {
    "name": "name is too short",
    "dob": "dob must be a valid past date in format YYYY-MM-DD"
  }
}
```

## 🔍 Logging

The application uses Uber Zap for structured logging. All important operations are logged:

- Application startup/shutdown
- Database connections
- Request received and completed (with duration)
- User CRUD operations
- Validation errors
- Database errors

Logs include:
- `request_id` - Unique identifier for tracing requests
- `duration` - Request processing time
- `user_id` - ID of affected user (when applicable)
- Error stack traces

## 🗄️ Database Schema

### Users Table

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_name ON users(name);
```

## 🧮 Age Calculation

Age is calculated dynamically using the following logic:

```
Age = Current Year - Birth Year
If (Current Month < Birth Month) OR (Current Month = Birth Month AND Current Day < Birth Day):
    Age = Age - 1
```

This ensures accurate age calculation accounting for whether the birthday has passed in the current year.

## 🔐 Security Considerations

- Input validation on all requests
- SQL injection prevention via parameterized queries
- Proper error handling without exposing sensitive information
- Request ID tracking for audit trails
- Graceful error responses

## 📦 Building for Production

### Build the application:

```bash
go build -o bin/server cmd/server/main.go
```

### Run the built binary:

```bash
./bin/server
```

Or with environment variables:

```bash
DATABASE_URL="postgres://user:password@prod-db:5432/users_db" \
PORT=":8080" \
ENV="production" \
./bin/server
```

## 🐛 Troubleshooting

### Database Connection Error

**Error**: `failed to connect to database`

**Solution**:
1. Ensure PostgreSQL is running
2. Verify DATABASE_URL in `.env` is correct
3. Check PostgreSQL user credentials
4. Ensure the database `users_db` exists

### Port Already in Use

**Error**: `listen tcp :3000: bind: address already in use`

**Solution**: Change the PORT in `.env` to an available port

### Migration Error

**Error**: `failed to run migrations`

**Solution**:
1. Drop and recreate the database: `DROP DATABASE users_db; CREATE DATABASE users_db;`
2. Run the application again

### Module Import Error

**Error**: `cannot find module`

**Solution**:
```bash
go mod download
go mod tidy
```

## 📚 Documentation

### Age Calculation Tests

Run the age calculation tests:

```bash
go test -run TestCalculateAge -v ./tests/
```

This includes tests for:
- Birthday already passed this year
- Birthday hasn't passed yet this year
- Birthday is today
- Edge cases around month boundaries

## 🚀 Deployment

### Docker Deployment (Optional)

Create a `Dockerfile` in the project root:

```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o bin/server cmd/server/main.go

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/server .
EXPOSE 3000
CMD ["./server"]
```

Build and run:

```bash
docker build -t go-user-api .
docker run -p 3000:3000 \
  -e DATABASE_URL="postgres://user:password@db:5432/users_db" \
  go-user-api
```

## 📋 Checklist for Production

- [ ] Change `yourusername` in module imports to your actual GitHub username
- [ ] Update DATABASE_URL with production database credentials
- [ ] Set ENV to `production`
- [ ] Enable HTTPS/TLS if needed
- [ ] Set up proper database backups
- [ ] Configure logging to external service (ELK, Datadog, etc.)
- [ ] Add request rate limiting if needed
- [ ] Set up monitoring and alerting
- [ ] Run security audit: `go list -m all | nancy sleuth`

## 📞 Support & Questions

For questions or issues:
1. Check the Troubleshooting section above
2. Review the API documentation
3. Check application logs for error details

## 📄 License

This project is open source and available under the MIT License.

## ✨ Code Quality

- **Clean Architecture**: Separation of concerns with handler → service → repository layers
- **Error Handling**: Comprehensive error handling with meaningful messages
- **Logging**: Structured logging for debugging and monitoring
- **Testing**: Unit tests for business logic
- **Documentation**: Clear comments and README
- **Best Practices**: Follows Go conventions and idioms

## 🎓 Learning Resources

- [GoFiber Documentation](https://docs.gofiber.io/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [SQLC Documentation](https://sqlc.dev/)
- [Uber Zap Documentation](https://pkg.go.dev/go.uber.org/zap)
- [Go Best Practices](https://golang.org/doc/effective_go)

---

**Last Updated**: January 2025  
**Go Version**: 1.21+  
**Status**: Production Ready ✅
