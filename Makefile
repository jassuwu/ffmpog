.PHONY: build run test lint clean deps update-docs install

# Build binary
build:
	go build -o bin/ffmpog ./cmd/ffmpog

# Run in development mode with hot reload
run:
	go run ./cmd/ffmpog

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Lint code
lint:
	golangci-lint run ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Install dependencies
deps:
	go mod download
	go mod tidy

# Update ffmpeg documentation
update-docs:
	@echo "Updating ffmpeg documentation..."
	@mkdir -p internal/data
	@ffmpeg -h full 2>&1 | head -1000 > internal/data/ffmpeg_help.txt || echo "ffmpeg not found, skipping docs update"

# Install binary to GOPATH
install:
	go install ./cmd/ffmpog

# Development setup
dev-setup: deps
	@echo "Setting up development environment..."
	@command -v golangci-lint >/dev/null 2>&1 || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@command -v air >/dev/null 2>&1 || (echo "Installing air for hot reload..." && go install github.com/air-verse/air@latest)

# Hot reload with air
dev:
	air

# Build for multiple platforms
build-all:
	GOOS=darwin GOARCH=amd64 go build -o bin/ffmpog-darwin-amd64 ./cmd/ffmpog
	GOOS=darwin GOARCH=arm64 go build -o bin/ffmpog-darwin-arm64 ./cmd/ffmpog
	GOOS=linux GOARCH=amd64 go build -o bin/ffmpog-linux-amd64 ./cmd/ffmpog
	GOOS=linux GOARCH=arm64 go build -o bin/ffmpog-linux-arm64 ./cmd/ffmpog
	GOOS=windows GOARCH=amd64 go build -o bin/ffmpog-windows-amd64.exe ./cmd/ffmpog

# Generate embedded documentation
generate:
	go generate ./...
