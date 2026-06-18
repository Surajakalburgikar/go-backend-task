# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency definition and download packages
COPY go.mod go.sum ./
RUN go mod download

# Copy source files
COPY . .

# Compile statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server cmd/server/main.go

# Production stage
FROM alpine:latest

# Install base packages
RUN apk add --no-cache ca-certificates tzdata

# Create non-root system user
RUN adduser -D -g '' appuser

USER appuser
WORKDIR /app

# Copy compiled binary and migrations from builder
COPY --from=builder /app/server .
COPY --from=builder /app/db/migrations ./db/migrations

EXPOSE 8080

CMD ["./server"]
