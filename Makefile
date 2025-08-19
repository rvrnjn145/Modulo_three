# Modulo Three Exercise - Go Implementation

.PHONY: all run test bench clean demo help build install

# Default target
all: test

# Run the demonstration
run:
	go run cmd/modulo/main.go

# Run with specific inputs (example: make run-examples)
run-examples:
	go run cmd/modulo/main.go 1101 1110 1111 110 1010

# Build the executable
build:
	go build -o modulo cmd/modulo/main.go

# Install the executable
install:
	go install cmd/modulo/main.go

# Run all tests
test:
	go test ./...

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Run benchmarks
bench:
	go test -bench=. ./...

# Run tests with coverage
test-coverage:
	go test -cover ./...

# Run tests with detailed coverage
test-coverage-detailed:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Run property-based tests
test-property:
	go test -v ./pkg/modulo -run TestProperty

# Run tests and benchmarks
test-all: test bench

# Clean build artifacts
clean:
	go clean ./...
	rm -f modulo coverage.out coverage.html

# Show demonstration with detailed output
demo: run

# Format code
fmt:
	go fmt ./...

# Vet code for issues
vet:
	go vet ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Show help
help:
	@echo "Available targets:"
	@echo "  run              - Run the demonstration program"
	@echo "  run-examples     - Run with example inputs (1101, 1110, 1111, 110, 1010)"
	@echo "  build            - Build the executable"
	@echo "  install          - Install the executable"
	@echo "  test             - Run all unit tests"
	@echo "  test-verbose     - Run tests with verbose output"
	@echo "  test-coverage    - Run tests with coverage report"
	@echo "  test-property    - Run property-based tests"
	@echo "  bench            - Run performance benchmarks"
	@echo "  test-all         - Run both tests and benchmarks"
	@echo "  demo             - Show demonstration (same as run)"
	@echo "  fmt              - Format code"
	@echo "  vet              - Vet code for issues"
	@echo "  lint             - Run linter (requires golangci-lint)"
	@echo "  clean            - Clean build artifacts"
	@echo "  help             - Show this help message"
	@echo ""
	@echo "Examples:"
	@echo "  make run"
	@echo "  make test"
	@echo "  make bench"
	@echo "  make build && ./modulo 1010 1101"
