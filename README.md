# Assignment Backend API

A simple RESTful API for managing assignments built with Go and Gorilla Mux.

## Project Structure

```
.
├── main.go              # Entry point and router setup
├── go.mod              # Go module file
├── models/
│   └── assignment.go   # Assignment data models
├── handlers/
│   └── assignment.go   # HTTP request handlers
├── storage/
│   └── memory.go       # In-memory data storage
└── README.md           # This file
```

## Features

- RESTful API endpoints for CRUD operations on assignments
- In-memory storage (can be replaced with database)
- Structured request/response handling
- Health check endpoint
- Thread-safe operations with mutex locks

## API Endpoints

### Assignments

- `GET /api/v1/assignments` - Get all assignments
- `POST /api/v1/assignments` - Create new assignment
- `GET /api/v1/assignments/{id}` - Get specific assignment
- `PUT /api/v1/assignments/{id}` - Update assignment
- `DELETE /api/v1/assignments/{id}` - Delete assignment

### Health Check

- `GET /health` - Server health status

## Data Model

```json
{
  "id": "20060102150405",
  "title": "Assignment Title",
  "description": "Assignment description",
  "status": "pending",
  "dueDate": "2026-02-15T00:00:00Z",
  "createdAt": "2026-02-11T00:00:00Z",
  "updatedAt": "2026-02-11T00:00:00Z"
}
```

## Status Values

- `pending` - Assignment not yet started
- `in-progress` - Assignment currently being worked on
- `completed` - Assignment completed

## Running the Server

1. Install dependencies:
```bash
go mod download
```

2. Run the server:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## Example Requests

### Create Assignment
```bash
curl -X POST http://localhost:8080/api/v1/assignments \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete Project",
    "description": "Finish the assignment project",
    "status": "pending",
    "dueDate": "2026-02-15T00:00:00Z"
  }'
```

### Get All Assignments
```bash
curl http://localhost:8080/api/v1/assignments
```

### Get Single Assignment
```bash
curl http://localhost:8080/api/v1/assignments/{id}
```

### Update Assignment
```bash
curl -X PUT http://localhost:8080/api/v1/assignments/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Title",
    "description": "Updated description",
    "status": "in-progress",
    "dueDate": "2026-02-15T00:00:00Z"
  }'
```

### Delete Assignment
```bash
curl -X DELETE http://localhost:8080/api/v1/assignments/{id}
```

### Health Check
```bash
curl http://localhost:8080/health
```

## Future Enhancements

- [ ] Add database persistence (PostgreSQL/MySQL)
- [ ] Add authentication/authorization
- [ ] Add input validation
- [ ] Add logging middleware
- [ ] Add error handling middleware
- [ ] Add unit tests
- [ ] Add Docker support
- [ ] Add API documentation (Swagger)
