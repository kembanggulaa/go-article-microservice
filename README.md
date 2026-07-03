# Go Article Microservice

A simple RESTful API for managing articles, built with **Go** (standard library), **MySQL**, and **Docker**.

## Features

- **Clean Architecture** — Handler → Service → Repository layers
- **MySQL Database** — with custom Go migration runner
- **JSON Validation** — manual validation without external libraries
- **Docker Compose** — one command to run everything
- **Basic Tests** — validation and handler tests included
- **Postman Collection** — ready to import

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) & Docker Compose
- [Go 1.21+](https://go.dev/dl/) (for local development)
- [Postman](https://www.postman.com/downloads/) (optional, for API testing)

## Quick Start (Docker)

```bash
git clone https://github.com/kembanggulaa/go-article-microservice.git
cd go-article-microservice
docker-compose up --build
```

The API will be available at `http://localhost:8080`.

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/article` | Create new article |
| GET | `/article/{limit}/{offset}` | List articles with pagination |
| GET | `/article/{id}` | Get article by ID |
| POST / PUT / PATCH | `/article/{id}` | Update article |
| DELETE | `/article/{id}` | Delete article |

## Demo with cURL

### 1. Create Article

```bash
curl -X POST http://localhost:8080/article \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Building a Go REST API with Standard Library",
    "content": "In this article we will explore how to build a production-ready REST API using only the Go standard library. We will cover routing, middleware, JSON handling, and database integration without relying on heavy frameworks. This approach gives us full control over the request lifecycle and keeps our binary size small.",
    "category": "Backend",
    "status": "publish"
  }'
```

### 2. List Articles

```bash
curl http://localhost:8080/article/10/0
```

### 3. Get Article by ID

```bash
curl http://localhost:8080/article/1
```

### 4. Update Article

```bash
curl -X PUT http://localhost:8080/article/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated: Building a Go REST API with Standard Library",
    "content": "In this updated article we will explore how to build a production-ready REST API using only the Go standard library. We will cover routing, middleware, JSON handling, and database integration without relying on heavy frameworks.",
    "category": "Golang",
    "status": "draft"
  }'
```

### 5. Delete Article

```bash
curl -X DELETE http://localhost:8080/article/1
```

## Validation Rules

All fields are validated before creation or update:

| Field | Rule |
|-------|------|
| Title | Required, minimum **20** characters |
| Content | Required, minimum **200** characters |
| Category | Required, minimum **3** characters |
| Status | Required, must be `publish`, `draft`, or `thrash` |

## Project Structure

```
.
├── cmd/server/main.go              # Entry point
├── internal/
│   ├── config/                     # DB config & migration runner
│   ├── handlers/                   # HTTP handlers
│   ├── models/                     # Structs & validation
│   ├── repositories/               # SQL queries
│   └── services/                   # Business logic
├── migrations/                     # SQL migration files
├── tests/                          # Unit tests
├── docker-compose.yml
├── Dockerfile
└── postman-collection.json
```

## Running Tests

```bash
go test ./tests/ -v
```

## Manual Setup (without Docker)

1. Start MySQL and create the `article` database
2. Set environment variables:
   ```bash
   export DB_HOST=localhost
   export DB_PORT=3306
   export DB_USER=article_user
   export DB_PASSWORD=article_password
   export DB_NAME=article
   export SERVER_PORT=8080
   ```
3. Run migrations (automatic on startup)
4. Start the server:
   ```bash
   go run cmd/server/main.go
   ```

## Postman Collection

Import `postman-collection.json` into Postman for a complete collection of all endpoints with sample request bodies.

## Tech Stack

- **Go 1.21+** — standard library `net/http`
- **MySQL 8.0** — relational database
- **Docker & Docker Compose** — containerization
- **GitHub** — version control

## License

MIT
