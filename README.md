# User Management API

A production-ready, interview-friendly REST API built with Go, Fiber, SQLC, and PostgreSQL. It contains full API documentation via Swagger UI, a complete unit test suite, and Docker integration.

---

## 🚀 Key Features & Architectural Highlights

- **Fiber Framework**: High-performance HTTP routing with minimal footprint.
- **SQLC Database Layer**: Code generation from SQL queries for type-safe, compile-time verified database interactions.
- **pgx/v5 Driver**: Modern PostgreSQL connection pool management (`pgxpool`) and binary protocol communications.
- **Custom Age Logic**: Pure age calculation handling leap-year birthdays (e.g., Feb 29 birthday falling on March 1 in non-leap years) and timezone boundaries.
- **Production-Ready Middlewares**:
  - **Request ID**: Attaches a unique UUID to context and headers.
  - **Logger**: Uber Zap structured logging containing method, path, response status, latency, and request ID.
  - **Recovery**: Intercepts panics, logs stack traces, and safely responds with a 500 error envelope.
- **API Documentation**: Automated OpenAPI 2.0 (Swagger) specs, exposed at `/swagger/*` using `github.com/gofiber/swagger`.
- **Dockerized Architecture**: Multi-stage build `Dockerfile` (using non-root system user) and `docker-compose.yml` that handles automatic migration seeding on postgres startup.

---

## 🛠️ Architecture Diagram

```mermaid
graph TD
    Client[HTTP Client] <--> Router[Fiber Router / Routes]
    Router <--> Middlewares[Middleware Pipeline: Request ID, Recovery, Logger]
    Middlewares <--> Handlers[Handlers: User, Health, Swagger]
    Handlers <--> Service[Service Layer: Business Logic & Age Calc]
    Service <--> Repository[Repository Interface]
    Repository <--> SQLC[SQLC generated db layer]
    SQLC <--> pgxpool[pgx/v5 Connection Pool]
    pgxpool <--> DB[(PostgreSQL Database)]
```

---

## ⚙️ Configuration

Environment variables are loaded from a `.env` file in local development (supported via `godotenv`).

| Variable | Description | Default |
| :--- | :--- | :--- |
| `APP_PORT` | The port the HTTP server listens on | `8080` |
| `LOG_LEVEL` | Logging level (`debug`, `info`, `warn`, `error`) | `info` |
| `APP_ENV` | Application environment (`development`, `production`) | `development` |
| `DB_HOST` | Database server address | `localhost` |
| `DB_PORT` | Database server port | `5432` |
| `DB_USER` | PostgreSQL user | `postgres` |
| `DB_PASSWORD` | PostgreSQL password | `postgres` |
| `DB_NAME` | PostgreSQL database name | `usersdb` |
| `DB_SSLMODE` | SSL Mode (`disable`, `require`) | `disable` |
| `DB_TIMEZONE` | Database session timezone | `UTC` |

---

## 📦 Getting Started

### Prerequisites

- **Go**: `1.26+` (if running locally)
- **Docker Desktop / Compose**: (for containerized setup)
- **Make**: (optional command wrapper)

---

### Method A: Running with Docker (Recommended)

1. Clone this repository and navigate to the project directory:
   ```bash
   cd go-backend-task
   ```
2. Run the services in the background:
   ```bash
   make docker-up
   # Or directly: docker-compose up --build -d
   ```
   *Note: This automatically spins up PostgreSQL, runs migrations in `db/migrations` via postgres entrypoint seeding, builds the Go application container, and mounts the API on port `8080`.*
3. To teardown services and remove persistent volumes:
   ```bash
   make docker-down
   # Or directly: docker-compose down -v
   ```

---

### Method B: Running Locally

1. Set up a PostgreSQL instance running locally on port `5432` named `usersdb`.
2. Apply the migration schema found in `db/migrations/001_create_users.sql` manually.
3. Configure the local environment variables. You can copy the example file:
   ```bash
   cp .env.example .env
   ```
4. Install Go dependencies and compile the server:
   ```bash
   go mod tidy
   make build
   ```
5. Start the server:
   ```bash
   make run
   ```

---

## 🌐 API Contract Specifications

All endpoints follow strict response shapes. Success data is return flat; errors are wrapped.

### 1. Create User
- **Route**: `POST /users`
- **Request Body**:
  ```json
  {
    "name": "Alice",
    "dob": "1990-05-10"
  }
  ```
- **Success Response (201 Created)**:
  ```json
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10"
  }
  ```

---

### 2. Retrieve User
- **Route**: `GET /users/:id`
- **Success Response (200 OK)**:
  ```json
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 35
  }
  ```

---

### 3. Update User
- **Route**: `PUT /users/:id`
- **Request Body**:
  ```json
  {
    "name": "Alice Updated",
    "dob": "1991-03-15"
  }
  ```
- **Success Response (200 OK)**:
  ```json
  {
    "id": 1,
    "name": "Alice Updated",
    "dob": "1991-03-15"
  }
  ```

---

### 4. Delete User
- **Route**: `DELETE /users/:id`
- **Success Response (204 No Content)**:
  *Completely empty body*

---

### 5. List Users (Paginated)
- **Route**: `GET /users?page=1&limit=10`
- **Success Response (200 OK)**:
  ```json
  {
    "page": 1,
    "limit": 10,
    "total": 3,
    "total_pages": 1,
    "data": [
      {
        "id": 1,
        "name": "Alice Updated",
        "dob": "1991-03-15",
        "age": 35
      }
    ]
  }
  ```

---

### 6. Health Check
- **Route**: `GET /health`
- **Success Response (200 OK)**:
  ```json
  {
    "status": "ok",
    "database": "connected"
  }
  ```
- **Failure Response (503 Service Unavailable)**:
  ```json
  {
    "status": "error",
    "database": "disconnected"
  }
  ```

---

### 7. API Documentation (Swagger UI)
- **Route**: `GET /swagger/*`
  Exposes the interactive swagger documentation inside the browser.

---

### 8. Error Responses (Standard Format)
Any error (e.g. status code `400`, `404`, `500`) returns the standard envelope:
```json
{
  "success": false,
  "message": "Detailed error message here",
  "request_id": "87b1c435-9832-411a-821f-cd98328120fa"
}
```

---

## 🧪 Testing

The project contains a comprehensive unit test suite covering age calculation logic, Leap Year corrections, date validations, database repository mock abstractions, and pagination boundary mathematics.

Run the tests using the Makefile:
```bash
make test
# Or directly: go test -v ./internal/...
```
