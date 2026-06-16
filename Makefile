.PHONY: help build run test clean deps lint format docker-build docker-run

help:
	@echo "Available commands:"
	@echo "  make deps       - Download and tidy dependencies"
	@echo "  make build      - Build the application"
	@echo "  make run        - Run the application"
	@echo "  make test       - Run all tests"
	@echo "  make test-age   - Run age calculation tests"
	@echo "  make coverage   - Run tests with coverage report"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make lint       - Run linter (requires golangci-lint)"
	@echo "  make format     - Format code with gofmt"
	@echo "  make dev        - Run in development mode with hot reload (requires air)"

deps:
	go mod download
	go mod tidy
	@echo "Dependencies downloaded and tidied"

build:
	go build -o bin/server cmd/server/main.go
	@echo "Build successful: bin/server"

run: build
	./bin/server

test:
	go test -v ./...

test-age:
	go test -v -run TestCalculateAge ./tests/...

coverage:
	go test -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	rm -f bin/server
	rm -f coverage.out coverage.html
	go clean
	@echo "Clean complete"

format:
	go fmt ./...
	@echo "Code formatted"

lint:
	@which golangci-lint > /dev/null || (echo "golangci-lint not found. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run ./...

docker-build:
	docker build -t go-user-api:latest .

docker-run:
	docker run -p 3000:3000 \
		-e DATABASE_URL="postgres://postgres:postgres@host.docker.internal:5432/users_db?sslmode=disable" \
		go-user-api:latest
