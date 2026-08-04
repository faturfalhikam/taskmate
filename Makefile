.PHONY: run build test lint migrate-up migrate-down migrate-drop migrate-status sqlc clean install-tools

# ─── Config ────────────────────────────────────────────────────────────────────
APP_NAME   := taskmate
MAIN       := ./cmd/api
BINARY     := ./bin/$(APP_NAME)
MIGRATIONS := database/migration
SQLC       := sqlc

# Auto-load .env if it exists (so DATABASE_URL is always available)
ifneq (,$(wildcard ./.env))
  include .env
  export
endif

# Resolve migrate binary: prefer system PATH, fall back to go/bin
MIGRATE := $(shell which migrate 2>/dev/null || echo "$(shell go env GOPATH)/bin/migrate")

# DB_URL from env (loaded from .env above)
DB_URL ?= $(DATABASE_URL)

# ─── Development ───────────────────────────────────────────────────────────────

## run: Start the application in development mode
run:
	go run $(MAIN)

## build: Compile the binary
build:
	@mkdir -p bin
	CGO_ENABLED=0 go build -ldflags="-w -s" -o $(BINARY) $(MAIN)
	@echo "Built: $(BINARY)"

## test: Run all unit tests
test:
	go test ./... -v -race -count=1

## test-cover: Run tests with coverage report
test-cover:
	go test ./... -race -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# ─── Database ──────────────────────────────────────────────────────────────────

## migrate-up: Apply all database migrations
migrate-up:
	@echo "Running migrations UP..."
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DB_URL)" up

## migrate-down: Roll back the last migration
migrate-down:
	@echo "Rolling back last migration..."
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DB_URL)" down 1

## migrate-drop: Drop everything (DANGER)
migrate-drop:
	@echo "Dropping all migrations..."
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DB_URL)" drop -f

## migrate-status: Show current migration version
migrate-status:
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DB_URL)" version

# ─── Code Generation ───────────────────────────────────────────────────────────

## sqlc: Generate type-safe SQL code
sqlc:
	$(SQLC) generate

# ─── Code Quality ──────────────────────────────────────────────────────────────

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## fmt: Format code
fmt:
	gofmt -s -w .
	goimports -w .

## vet: Run go vet
vet:
	go vet ./...

# ─── Docker ────────────────────────────────────────────────────────────────────

## docker-up: Start all services via Docker Compose
docker-up:
	docker compose up -d --build

## docker-down: Stop all services
docker-down:
	docker compose down

## docker-logs: Follow container logs
docker-logs:
	docker compose logs -f taskmate

# ─── Helpers ───────────────────────────────────────────────────────────────────

## install-tools: Install migrate CLI and sqlc
install-tools:
	@echo "Installing golang-migrate..."
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "Installing sqlc..."
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	@echo "Done. Make sure $(shell go env GOPATH)/bin is in your PATH."

## clean: Remove build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html

## help: Show available targets
help:
	@echo "TaskMate - Available make targets:"
	@grep -E '^## ' Makefile | sed 's/## /  /'
