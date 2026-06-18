.PHONY: build run test docker-up docker-down swagger sqlc

# Compile the application
build:
	go build -o bin/server cmd/server/main.go

# Run the application locally
run:
	go run cmd/server/main.go

# Run the unit test suite
test:
	go test -v ./internal/...

# Build and start services using Docker Compose
docker-up:
	docker-compose up --build -d

# Shutdown services and clean volumes
docker-down:
	docker-compose down -v

# Regenerate Swagger documentation
swagger:
	swag init -g cmd/server/main.go

# Regenerate SQLC code
sqlc:
	sqlc -f db/sqlc/sqlc.yaml generate
