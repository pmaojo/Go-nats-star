.PHONY: build test run clean docker-up docker-down migrate bench

# Build all microservices
build:
	@mkdir -p bin
	go build -o bin/ingress cmd/ingress/main.go
	go build -o bin/dispatcher cmd/dispatcher/main.go
	go build -o bin/worker_inbound cmd/worker_inbound/main.go
	go build -o bin/worker_recovery cmd/worker_recovery/main.go
	go build -o bin/simulation cmd/simulation/main.go

# Run tests
test:
	go test -v ./...

# Run the application stack using Docker Compose
run:
	docker-compose up --build

# Run the benchmark simulation (default scenario)
bench: build
	./bin/simulation

# Clean build artifacts
clean:
	rm -rf bin/

# Start development environment
docker-up:
	docker-compose up -d

# Stop development environment
docker-down:
	docker-compose down

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run
