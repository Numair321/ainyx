# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=server
BINARY_PATH=bin/$(BINARY_NAME)

# Main package path
MAIN_PATH=./cmd/server

.PHONY: all build clean test run deps sqlc migrate-up migrate-down help

all: deps build

## help: Show this help message
help:
	@echo "Available targets:"
	@echo "  make deps        - Download Go dependencies"
	@echo "  make build       - Build the application"
	@echo "  make run         - Run the application"
	@echo "  make test        - Run tests"
	@echo "  make clean       - Clean build files"
	@echo "  make sqlc        - Generate SQLC code"
	@echo "  make migrate-up  - Run database migrations (requires psql)"
	@echo "  make migrate-down- Rollback database migrations (requires psql)"

## deps: Download Go dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

## build: Build the application binary
build:
	$(GOBUILD) -o $(BINARY_PATH) $(MAIN_PATH)

## run: Run the application without building
run:
	$(GOCMD) run $(MAIN_PATH)/main.go

## test: Run tests
test:
	$(GOTEST) -v ./...

## clean: Remove build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_PATH)

## sqlc: Generate SQLC code from SQL queries
sqlc:
	sqlc generate

## migrate-up: Run database migrations (PostgreSQL)
migrate-up:
	@echo "Running migrations..."
	psql -U $(DB_USER) -d $(DB_NAME) -f db/migrations/001_create_users_table.up.sql

## migrate-down: Rollback database migrations
migrate-down:
	@echo "Rolling back migrations..."
	psql -U $(DB_USER) -d $(DB_NAME) -f db/migrations/001_create_users_table.down.sql

.DEFAULT_GOAL := help
