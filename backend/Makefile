OK_COLOR=\033[32;01m
NO_COLOR=\033[0m

# Load environment variables from .env if the file exists
ifneq (,$(wildcard .env))
    include .env
    export
endif

APP_NAME=webpage-analyzer
CMD_DIR=./cmd/server
BINARY=bin/$(APP_NAME)

# Build the binary
build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(BINARY) $(CMD_DIR)

# Run the server with .env variables
run:
	@echo "$(OK_COLOR)==> Starting $(APP_NAME) on port $(PORT)...$(NO_COLOR)"
	@PORT=$(PORT) DB_PATH=$(DB_PATH) go run $(CMD_DIR)

# Clean build artifacts
clean:
	@echo "Cleaning up..."
	@rm -rf $(BINARY)

# Run tests
test:
	@echo "Running tests..."
	mkdir -p reports
	go test -v -race -coverprofile=reports/cov.out ./...

# Run linting
lint:
	@printf "$(OK_COLOR)==> Running Linter following https://github.com/golang/go/wiki/CodeReviewComments $(NO_COLOR)\n"
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run --timeout=5m ./...

# Run formating
fmt:
	go install mvdan.cc/gofumpt@latest
	gofumpt -w ./...

.PHONY: build run clean deps test lint fmt
