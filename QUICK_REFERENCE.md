# Quick Reference Guide - Attendance System

**For developers who want a condensed reference without AI assistance**

---

## Initial Setup Commands

```bash
# Create project
mkdir attendance-system && cd attendance-system
go mod init attendance-system

# Install dependencies
go get github.com/labstack/echo/v4
go get github.com/lib/pq
go get github.com/golang-jwt/jwt/v5
go get github.com/joho/godotenv
go get golang.org/x/crypto/bcrypt

# Create folder structure
mkdir -p cmd internal/{domain,repository,usecase,delivery/http/{handler,middleware},infrastructure/{database,jwt},config} pkg/utils migrations
```

---

## Database Setup

```bash
# Create database
createdb attendance

# Create user and grant permissions
psql -d attendance << 'EOF'
CREATE USER user WITH PASSWORD 'password';
GRANT ALL PRIVILEGES ON DATABASE attendance TO user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO user;
EOF

# Run migrations
psql -U user -d attendance -f migrations/001_create_users_table.up.sql
psql -U user -d attendance -f migrations/002_create_attendances_table.up.sql

# Verify
psql -U user -d attendance -c "\dt"
```

---

## Build & Run

```bash
# Build
go build -o bin/server cmd/main.go

# Run
./bin/server
# or
go run cmd/main.go

# Expected output:
# Server starting on port 9090
```

---

## API Testing Commands

### Register User
```bash
curl -X POST http://localhost:9090/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"secret123"}'
```

### Login (Returns JWT + Auto-creates Attendance)
```bash
curl -X POST http://localhost:9090/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

### Protected Endpoints (Requires JWT)
```bash
# Set token from login response
TOKEN="your_token_here"

# Create attendance
curl -X POST http://localhost:9090/api/attendances \
  -H "Authorization: Bearer $TOKEN"

# Check out
curl -X PUT http://localhost:9090/api/attendances/checkout \
  -H "Authorization: Bearer $TOKEN"

# Delete attendance
curl -X DELETE http://localhost:9090/api/attendances/1 \
  -H "Authorization: Bearer $TOKEN"

# Delete user
curl -X DELETE http://localhost:9090/api/users/1 \
  -H "Authorization: Bearer $TOKEN"
```

---

## Project Structure

```
attendance-system/
├── cmd/
│   └── main.go                          # Entry point
├── internal/
│   ├── domain/                          # Core entities
│   │   ├── user.go
│   │   └── attendance.go
│   ├── repository/                      # Database layer
│   │   ├── user_repository.go
│   │   └── attendance_repository.go
│   ├── usecase/                         # Business logic
│   │   ├── user_usecase.go
│   │   └── attendance_usecase.go
│   ├── delivery/http/                   # HTTP layer
│   │   ├── handler/
│   │   │   ├── auth_handler.go
│   │   │   ├── user_handler.go
│   │   │   └── attendance_handler.go
│   │   ├── middleware/
│   │   │   └── jwt_middleware.go
│   │   └── router.go
│   ├── infrastructure/                  # External services
│   │   ├── database/
│   │   │   └── postgres.go
│   │   └── jwt/
│   │       └── jwt.go
│   └── config/
│       └── config.go
├── pkg/
│   └── utils/
│       └── password.go
├── migrations/
│   ├── 001_create_users_table.up.sql
│   ├── 001_create_users_table.down.sql
│   ├── 002_create_attendances_table.up.sql
│   └── 002_create_attendances_table.down.sql
├── .env
├── .gitignore
└── go.mod
```

---

## Implementation Checklist

### Layer 1: Domain (Core Entities)
- [ ] `internal/domain/user.go` - User entity + UserRepository interface
- [ ] `internal/domain/attendance.go` - Attendance entity + AttendanceRepository interface

### Layer 2: Infrastructure
- [ ] `internal/config/config.go` - Config loader
- [ ] `internal/infrastructure/database/postgres.go` - DB connection
- [ ] `internal/infrastructure/jwt/jwt.go` - JWT generator
- [ ] `pkg/utils/password.go` - Password hashing utilities

### Layer 3: Repository (Data Access)
- [ ] `internal/repository/user_repository.go` - User DB operations
- [ ] `internal/repository/attendance_repository.go` - Attendance DB operations

### Layer 4: Usecase (Business Logic)
- [ ] `internal/usecase/user_usecase.go` - User business logic
- [ ] `internal/usecase/attendance_usecase.go` - Attendance business logic

### Layer 5: Delivery (HTTP)
- [ ] `internal/delivery/http/middleware/jwt_middleware.go` - JWT validation
- [ ] `internal/delivery/http/handler/auth_handler.go` - Register/Login
- [ ] `internal/delivery/http/handler/user_handler.go` - User endpoints
- [ ] `internal/delivery/http/handler/attendance_handler.go` - Attendance endpoints
- [ ] `internal/delivery/http/router.go` - Route setup

### Layer 6: Main
- [ ] `cmd/main.go` - Dependency injection + server startup

### Database
- [ ] Create migration files
- [ ] Run migrations
- [ ] Grant permissions

---

## Critical Code Snippets

### .env Format
```env
APP_HOST=localhost
APP_PORT=9090
DB_HOST=localhost
DB_PORT=5432
DB_USER=user
DB_PASSWORD=password
DB_NAME=attendance
JWT_SECRET=your-secret-key-change-in-production
JWT_EXPIRE_HOUR=3
```

### SQL Injection Prevention
```go
// GOOD - Use placeholders
db.QueryRowContext(ctx, "SELECT * FROM users WHERE email = $1", email)

// BAD - String concatenation (vulnerable!)
db.QueryRowContext(ctx, "SELECT * FROM users WHERE email = '" + email + "'")
```

---

## Testing Database Queries

```bash
# View users
psql -U user -d attendance -c "SELECT id, name, email FROM users;"

# View attendances
psql -U user -d attendance -c "SELECT * FROM attendances;"

# Check password is hashed
psql -U user -d attendance -c "SELECT password FROM users LIMIT 1;"

# Delete all data (for testing)
psql -U user -d attendance -c "TRUNCATE users CASCADE;"
```

---

## Production Checklist

- [ ] Change JWT_SECRET to strong random value
- [ ] Add input validation
- [ ] Add request rate limiting
- [ ] Enable CORS if needed
- [ ] Add logging (structured logs)
- [ ] Add health check endpoint
- [ ] Use connection pooling
- [ ] Add database indexes
- [ ] Add API documentation (Swagger)
- [ ] Add unit tests
- [ ] Add integration tests
- [ ] Use environment-specific configs
- [ ] Add graceful shutdown
- [ ] Add monitoring/metrics

---

## Useful Go Commands

```bash
# Format code
go fmt ./...

# Check for errors
go vet ./...

# Run tests
go test ./...

# Build for production
CGO_ENABLED=0 GOOS=linux go build -o bin/server cmd/main.go

# Clean dependencies
go mod tidy

# Update dependencies
go get -u ./...
```

---

## Architecture Pattern Summary

**Clean Architecture Layers (Outer → Inner):**

```
HTTP → Handlers → Usecases → Repositories → Database
                      ↓
                   Domain (Core)
```

**Dependency Rule:**
- Outer layers depend on inner layers
- Inner layers NEVER depend on outer layers
- All layers depend on Domain (entities + interfaces)

**Key Benefits:**
- Testable (mock interfaces)
- Swappable (change DB without changing business logic)
- Maintainable (clear separation)

---


## Next Steps and Improvements

### 1. Add Data Validation
- Validate email format
- Check password strength
- Validate required fields

### 2. Add Error Handling
- Custom error types
- Better error messages
- Error logging

### 3. Add Tests
- Unit tests for usecases
- Integration tests for repositories
- API tests for handlers

### 4. Add Features
- Get user profile endpoint
- List user's attendance history
- Filter attendances by date range
- Update user profile

### 5. Production Readiness
- Use migration tool (golang-migrate)
- Add request rate limiting
- Add CORS configuration
- Use environment-specific configs
- Add health check endpoint
- Add graceful shutdown

---


## Next Features to Implement

1. **Get user profile** - `GET /api/users/me`
2. **List attendance history** - `GET /api/attendances?user_id=1`
3. **Filter by date range** - `GET /api/attendances?from=2024-01-01&to=2024-01-31`
4. **Update user profile** - `PUT /api/users/:id`
5. **Forgot password** - Password reset flow
6. **Email verification** - Verify email on registration
7. **Admin role** - View all users/attendances
8. **Export to CSV** - Download attendance reports
9. **Pagination** - Limit results for large datasets
10. **Real-time updates** - WebSocket for live attendance

---

## Resources

- **Go Documentation**: https://go.dev/doc/
- **Echo Framework**: https://echo.labstack.com/
- **PostgreSQL**: https://www.postgresql.org/docs/
- **JWT**: https://jwt.io/
- **Clean Architecture**: https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html

---
