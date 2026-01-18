.PHONY: help test test-unit test-integration test-coverage test-verbose clean

# Default target
help:
	@echo "LinguaLink Backend - Testing Commands"
	@echo ""
	@echo "Usage:"
	@echo "  make test              - Run all tests"
	@echo "  make test-unit         - Run only unit tests (fast)"
	@echo "  make test-integration  - Run integration tests"
	@echo "  make test-coverage     - Run tests with coverage report"
	@echo "  make test-verbose      - Run tests with verbose output"
	@echo "  make test-watch        - Run tests in watch mode (requires watchexec)"
	@echo "  make clean             - Clean test artifacts"
	@echo ""

# Run all tests
test:
	@echo "Running all tests..."
	go test -short ./...

# Run only unit tests (skip integration tests)
test-unit:
	@echo "Running unit tests..."
	go test -v -short ./...

# Run integration tests only
test-integration:
	@echo "Running integration tests..."
	go test -v -run Integration ./tests/integration/...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out -covermode=atomic ./...
	@echo ""
	@echo "Coverage summary:"
	go tool cover -func=coverage.out | grep total
	@echo ""
	@echo "Generating HTML coverage report..."
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with verbose output
test-verbose:
	@echo "Running tests with verbose output..."
	go test -v ./...

# Run tests in watch mode (requires watchexec: cargo install watchexec-cli)
test-watch:
	@echo "Running tests in watch mode..."
	@echo "Press Ctrl+C to stop"
	watchexec -e go -r -- go test -short ./...

# Run specific package tests
test-pkg:
	@if [ -z "$(PKG)" ]; then \
		echo "Usage: make test-pkg PKG=./internal/domain/entity"; \
	else \
		go test -v $(PKG); \
	fi

# Run specific test by name
test-name:
	@if [ -z "$(NAME)" ]; then \
		echo "Usage: make test-name NAME=TestUserRepository_Create"; \
	else \
		go test -v -run $(NAME) ./...; \
	fi

# Clean test artifacts
clean:
	@echo "Cleaning test artifacts..."
	rm -f coverage.out coverage.html
	@echo "Clean complete!"

# Run tests with race detector
test-race:
	@echo "Running tests with race detector..."
	go test -race -short ./...

# Benchmark tests
test-bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

# Generate test coverage by package
test-coverage-by-pkg:
	@echo "Generating coverage by package..."
	@mkdir -p coverage
	@for pkg in $$(go list ./...); do \
		go test -coverprofile=coverage/`echo $$pkg | tr '/' '-'`.out $$pkg; \
	done
	@echo "Coverage files generated in coverage/ directory"
