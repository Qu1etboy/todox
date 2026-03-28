.PHONY: run build test test-v test-cover clean

## Start the development server
dev:
	go run main.go

## Build production binary to ./bin/todo-app
build:
	mkdir -p bin
	go build -o bin/todo-app .

## Run all tests
test:
	go test ./...

## Run tests with verbose output
test-v:
	go test -v ./...

## Run tests with coverage report
test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## Remove build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html
