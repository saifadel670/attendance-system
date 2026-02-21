# API Response Patterns

This document demonstrates the standardized response formats for all API endpoints.

---

## Response Format Standards

### ✅ Success Response Pattern

```json
{
  "message": "Operation successful message",
  "data": {
    // Response data (optional, can be null)
  }
}
```

### ❌ Error Response Pattern

```json
{
  "message": "High-level error context",
  "error": {
    "message": "Detailed error message"
  }
}
```

---

## Error Messages - Single Source

All error messages are centralized in `pkg/errors/errors.go`:

```go
// Authentication errors
ErrInvalidCredentials = "Invalid email or password"
ErrMissingAuthHeader  = "Missing authorization header"
ErrInvalidToken       = "Invalid or expired token"

// User errors
ErrInvalidUserID      = "Invalid user ID"
ErrUnauthorizedDelete = "You can only delete your own account"

// Attendance errors
ErrInvalidAttendanceID = "Invalid attendance ID"
ErrCreateAttendance   = "Failed to create attendance"

// And many more...
```

---

## API Endpoints with Response Examples

### 1. Register User

**Endpoint:** `POST /api/auth/register`

**Request:**
```bash
curl -X POST http://localhost:9090/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "secret123"
  }'
```

**✅ Success Response (201 Created):**
```json
{
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com"
  }
}
```

**❌ Error Response (400 Bad Request):**
```json
{
  "message": "Registration failed",
  "error": {
    "message": "Invalid request format"
  }
}
```

---

### 2. Login

**Endpoint:** `POST /api/auth/login`

**Request:**
```bash
curl -X POST http://localhost:9090/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "secret123"
  }'
```

**✅ Success Response (200 OK):**
```json
{
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com"
    },
    "attendance": {
      "id": 1,
      "check_in": "2024-02-21T10:30:00Z"
    }
  }
}
```

**❌ Error Response - Invalid Credentials (401 Unauthorized):**
```json
{
  "message": "Login failed",
  "error": {
    "message": "Invalid email or password"
  }
}
```

**❌ Error Response - Invalid Request (400 Bad Request):**
```json
{
  "message": "Login failed",
  "error": {
    "message": "Invalid request format"
  }
}
```

---

### 3. Create Attendance (Check-in)

**Endpoint:** `POST /api/attendances`

**Request:**
```bash
TOKEN="your_jwt_token_here"

curl -X POST http://localhost:9090/api/attendances \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json"
```

**✅ Success Response (201 Created):**
```json
{
  "message": "Attendance created successfully",
  "data": {
    "id": 2,
    "user_id": 1,
    "check_in": "2024-02-21T14:30:00Z"
  }
}
```

**❌ Error Response - Missing Token (401 Unauthorized):**
```json
{
  "message": "Authentication required",
  "error": {
    "message": "Missing authorization header"
  }
}
```

**❌ Error Response - Invalid Token (401 Unauthorized):**
```json
{
  "message": "Authentication failed",
  "error": {
    "message": "Invalid or expired token"
  }
}
```

---

### 4. Check Out

**Endpoint:** `PUT /api/attendances/:id/checkout`

**Request:**
```bash
TOKEN="your_jwt_token_here"

curl -X PUT http://localhost:9090/api/attendances/1/checkout \
  -H "Authorization: Bearer $TOKEN"
```

**✅ Success Response (200 OK):**
```json
{
  "message": "Checkout successful",
  "data": {
    "attendance_id": 1,
    "checked_out_at": "2024-02-21T18:00:00Z"
  }
}
```

**❌ Error Response - Invalid ID (400 Bad Request):**
```json
{
  "message": "Checkout failed",
  "error": {
    "message": "Invalid attendance ID"
  }
}
```

**❌ Error Response - Database Error (500 Internal Server Error):**
```json
{
  "message": "Checkout failed",
  "error": {
    "message": "Failed to update checkout"
  }
}
```

---

### 5. Delete Attendance

**Endpoint:** `DELETE /api/attendances/:id`

**Request:**
```bash
TOKEN="your_jwt_token_here"

curl -X DELETE http://localhost:9090/api/attendances/1 \
  -H "Authorization: Bearer $TOKEN"
```

**✅ Success Response (200 OK):**
```json
{
  "message": "Attendance deleted successfully",
  "data": null
}
```

**❌ Error Response - Invalid ID (400 Bad Request):**
```json
{
  "message": "Delete attendance failed",
  "error": {
    "message": "Invalid attendance ID"
  }
}
```

---

### 6. Delete User

**Endpoint:** `DELETE /api/users/:id`

**Request:**
```bash
TOKEN="your_jwt_token_here"

curl -X DELETE http://localhost:9090/api/users/1 \
  -H "Authorization: Bearer $TOKEN"
```

**✅ Success Response (200 OK):**
```json
{
  "message": "User deleted successfully",
  "data": null
}
```

**❌ Error Response - Invalid ID (400 Bad Request):**
```json
{
  "message": "Delete user failed",
  "error": {
    "message": "Invalid user ID"
  }
}
```

**❌ Error Response - Unauthorized (403 Forbidden):**
```json
{
  "message": "Delete user failed",
  "error": {
    "message": "You can only delete your own account"
  }
}
```

---

### 7. Invalid Endpoint

**Endpoint:** Any undefined route

**Request:**
```bash
curl -X GET http://localhost:9090/api/invalid-endpoint
```

**❌ Error Response (400 Bad Request):**
```json
{
  "message": "Invalid request",
  "error": {
    "message": "Invalid endpoint or method"
  }
}
```

---

### 8. Wrong HTTP Method

**Endpoint:** Valid route but wrong method

**Request:**
```bash
curl -X GET http://localhost:9090/api/auth/register
```

**❌ Error Response (400 Bad Request):**
```json
{
  "message": "Invalid request",
  "error": {
    "message": "Invalid endpoint or method"
  }
}
```

---

## HTTP Status Codes Used

| Status Code | Usage |
|-------------|-------|
| 200 OK | Successful GET, PUT, DELETE operations |
| 201 Created | Successful POST operations (resource created) |
| 400 Bad Request | Invalid request format, invalid IDs, undefined endpoints |
| 401 Unauthorized | Missing or invalid authentication token |
| 403 Forbidden | Authenticated but not authorized for the operation |
| 500 Internal Server Error | Server-side errors (database errors, etc.) |

---

## Architecture - Centralized Error Management

### Error Constants (`pkg/errors/errors.go`)

Single source of truth for all error messages:

```go
const (
    // Authentication
    ErrInvalidCredentials = "Invalid email or password"
    ErrInvalidToken       = "Invalid or expired token"

    // User
    ErrInvalidUserID      = "Invalid user ID"
    ErrUnauthorizedDelete = "You can only delete your own account"

    // Attendance
    ErrInvalidAttendanceID = "Invalid attendance ID"

    // Success messages
    MsgUserRegistered     = "User registered successfully"
    MsgLoginSuccess       = "Login successful"
)
```

### Response Helpers (`pkg/response/response.go`)

Standardized response functions:

```go
// Success response
response.Success(c, http.StatusOK, "Success message", data)

// Error responses
response.BadRequest(c, "Context message", "Error detail")
response.Unauthorized(c, "Context message", "Error detail")
response.Forbidden(c, "Context message", "Error detail")
response.InternalServerError(c, "Context message", "Error detail")
```

---

## Benefits of This Pattern

✅ **Consistency** - All responses follow the same structure
✅ **Maintainability** - Error messages in one place, easy to update
✅ **Clarity** - Clear separation between context and error details
✅ **Frontend-Friendly** - Predictable structure for parsing
✅ **Internationalization Ready** - Easy to add translations

---

## Testing All Responses

Run this script to test all response patterns:

```bash
#!/bin/bash

BASE_URL="http://localhost:9090"

echo "=== Testing Registration ==="
curl -X POST $BASE_URL/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","email":"test@test.com","password":"test123"}' \
  | jq

echo -e "\n=== Testing Login ==="
RESPONSE=$(curl -s -X POST $BASE_URL/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@test.com","password":"test123"}')
echo $RESPONSE | jq

TOKEN=$(echo $RESPONSE | jq -r '.data.token')

echo -e "\n=== Testing Create Attendance ==="
curl -X POST $BASE_URL/api/attendances \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  | jq

echo -e "\n=== Testing Invalid Endpoint ==="
curl -X GET $BASE_URL/api/invalid | jq

echo -e "\n=== Testing Missing Auth ==="
curl -X POST $BASE_URL/api/attendances | jq

echo -e "\n=== Testing Invalid Token ==="
curl -X POST $BASE_URL/api/attendances \
  -H "Authorization: Bearer invalid_token" | jq
```

Save this as `test_responses.sh`, make it executable with `chmod +x test_responses.sh`, and run it.

---

## Next Steps

1. **Add request validation** - Validate email format, password strength, etc.
2. **Add field-level error details** - Return which specific fields are invalid
3. **Add error codes** - Numeric codes for programmatic error handling
4. **Add request IDs** - Track requests for debugging
5. **Add rate limiting** - Return proper 429 Too Many Requests responses

---

**All responses now follow a consistent, maintainable pattern!** 🎉
