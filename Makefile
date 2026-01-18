.PHONY: run test cover clean migrate

# Run the application
run:
	go run cmd/server/main.go

# Run tests
test:
	go test -v ./...

# Run tests with coverage
cover:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	rm -f todo-backend
	rm -f coverage.out coverage.html
	rm -f log_file_*.txt

# Install dependencies
deps:
	go mod download
	go mod tidy
