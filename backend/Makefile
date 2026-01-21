.PHONY: build run test clean deps docker-up docker-down

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=event-engine
MAIN_PATH=./cmd/server

# Build the application
build:
	$(GOBUILD) -o $(BINARY_NAME) $(MAIN_PATH)

# Run the application
run:
	$(GOCMD) run $(MAIN_PATH)

# Run tests
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Start Docker services
docker-up:
	docker-compose -f ../docker/docker-compose.yml up -d

# Stop Docker services
docker-down:
	docker-compose -f ../docker/docker-compose.yml down

# Start with database
start: docker-up
	@echo "Waiting for PostgreSQL to start..."
	@sleep 3
	$(GOCMD) run $(MAIN_PATH)

# Format code
fmt:
	$(GOCMD) fmt ./...

# Lint code
lint:
	golangci-lint run

# Generate API documentation
docs:
	swag init -g cmd/server/main.go
