# QUICK START GUIDE

Get the API running in 5 minutes!

## Prerequisites

- Go 1.21+
- PostgreSQL 12+

## Windows Quick Start

1. **Install dependencies**
   ```bash
   setup.bat
   ```

2. **Update .env** (optional, defaults are provided)
   ```
   DATABASE_URL=postgres://postgres:postgres@localhost:5432/users_db?sslmode=disable
   ```

3. **Create database**
   ```sql
   CREATE DATABASE users_db;
   ```

4. **Run the server**
   ```bash
   go run cmd/server/main.go
   ```

5. **Test the API**
   ```bash
   # Health check
   curl http://localhost:3000/health

   # Create user
   curl -X POST http://localhost:3000/api/users \
     -H "Content-Type: application/json" \
     -d '{"name":"Alice","dob":"1990-05-10"}'

   # Get users
   curl http://localhost:3000/api/users
   ```

## Using Postman

1. Import `postman_collection.json` into Postman
2. Set the `baseUrl` variable to `http://localhost:3000`
3. Start testing endpoints

## Using Docker

```bash
# Start both API and database
docker-compose up

# The API will be available at http://localhost:3000
```

## Build for Production

```bash
make build
./bin/server
```

## See Full Documentation

Read [README.md](README.md) for complete documentation.
