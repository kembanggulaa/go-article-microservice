# Article Microservice

A simple RESTful API for managing articles, built with Go, MySQL, and Docker.

## Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development)
- Postman (for API testing)

## Quick Start

### Using Docker Compose

```bash
docker-compose up --build
```

The API will be available at `http://localhost:8080`.

### Manual Setup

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

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/article` | Create article |
| GET | `/article/{limit}/{offset}` | List articles |
| GET | `/article/{id}` | Get article by ID |
| POST/PUT/PATCH | `/article/{id}` | Update article |
| DELETE | `/article/{id}` | Delete article |

## Validation Rules

- Title: minimum 20 characters
- Content: minimum 200 characters
- Category: minimum 3 characters
- Status: `publish`, `draft`, or `thrash`

## Running Tests

```bash
go test ./tests/ -v
```

## Postman Collection

Import `postman-collection.json` into Postman to test all endpoints.
