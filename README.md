# Golang REST Backend with Performance Profiling

## Features
- REST APIs built using Golang and Gin
- CRUD operations
- Middleware support
- Goroutines-based concurrency
- pprof performance profiling

## Run Project
```bash
go mod tidy
go run cmd/server/main.go
```

## APIs
POST /api/users  
GET /api/users  
GET /api/users/:id  

## Profiling
http://localhost:8080/debug/pprof/
