# Complete Guide: Building an Attendance Management System with Go

**Target Audience:** Beginners in Backend Development and Go

This guide will walk you through building a production-ready REST API for an attendance management system using Go, Echo framework, PostgreSQL, and Clean Architecture principles.

---

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Understanding Clean Architecture](#understanding-clean-architecture)
3. [Project Setup](#project-setup)
4. [Database Setup](#database-setup)
5. [Building the Domain Layer](#building-the-domain-layer)
6. [Building the Repository Layer](#building-the-repository-layer)
7. [Building the Usecase Layer](#building-the-usecase-layer)
8. [Building the Infrastructure Layer](#building-the-infrastructure-layer)
9. [Building the Delivery Layer (HTTP)](#building-the-delivery-layer-http)
10. [Wiring Everything Together](#wiring-everything-together)
11. [Testing the API](#testing-the-api)
12. [Common Issues and Solutions](#common-issues-and-solutions)

---

## Prerequisites

### Required Software

1. **Go (Golang)** - Version 1.21 or higher
   ```bash
   # Check if Go is installed
   go version

   # Install from https://golang.org/dl/
   ```

2. **PostgreSQL** - Version 14 or higher
   ```bash
   # Check if PostgreSQL is installed
   psql --version

   # macOS: brew install postgresql
   # Ubuntu: sudo apt-get install postgresql
   # Windows: Download from https://www.postgresql.org/download/
   ```

3. **A Code Editor** - VS Code (recommended) or any text editor

4. **curl or Postman** - For testing API endpoints

### Basic Knowledge Required

- Basic understanding of programming concepts (variables, functions, loops)
- Command line basics (cd, ls, mkdir)
- Basic SQL knowledge (SELECT, INSERT, UPDATE, DELETE)
- JSON format understanding

---

## Understanding Clean Architecture

Before we start coding, let's understand the architecture we'll use:

### What is Clean Architecture?

Clean Architecture separates your code into layers, each with a specific responsibility. Think of it like a building with floors:

```
┌─────────────────────────────────────┐
│   Delivery Layer (HTTP Handlers)    │  ← Users interact here (API endpoints)
├─────────────────────────────────────┤
│   Usecase Layer (Business Logic)    │  ← Business rules live here
├─────────────────────────────────────┤
│   Repository Layer (Data Access)    │  ← Database operations
├─────────────────────────────────────┤
│   Domain Layer (Core Entities)      │  ← Core business models
└─────────────────────────────────────┘
```

### Key Principles

1. **Dependency Rule**: Outer layers depend on inner layers, never the reverse
2. **Domain Layer**: Contains business entities (User, Attendance) - NO dependencies
3. **Repository Layer**: Handles database operations - depends only on Domain
4. **Usecase Layer**: Contains business logic - depends only on Domain
5. **Delivery Layer**: Handles HTTP requests/responses - depends on Usecase
6. **Infrastructure**: Database connections, JWT, utilities - used by other layers

### Why Use Clean Architecture?

- ✅ Easy to test
- ✅ Easy to maintain
- ✅ Easy to swap databases or frameworks
- ✅ Clear separation of concerns

---

## Project Setup

### Step 1: Create Project Directory

```bash
# Create project folder
mkdir attendance-system
cd attendance-system

# Initialize Go module
go mod init attendance-system
```

**What this does:** Creates a Go module (like package.json in Node.js)

### Step 2: Create Folder Structure

```bash
# Create all necessary directories
mkdir -p cmd
mkdir -p internal/domain
mkdir -p internal/repository
mkdir -p internal/usecase
mkdir -p internal/delivery/http/handler
mkdir -p internal/delivery/http/middleware
mkdir -p internal/infrastructure/database
mkdir -p internal/infrastructure/jwt
mkdir -p internal/config
mkdir -p pkg/utils
mkdir -p migrations
```

**Folder Explanation:**
- `cmd/` - Application entry point (main.go)
- `internal/` - Private application code
- `pkg/` - Public utilities that could be used by external projects
- `migrations/` - Database schema changes

### Step 3: Install Dependencies

```bash
# Install Echo framework (web framework)
go get github.com/labstack/echo/v4

# Install PostgreSQL driver
go get github.com/lib/pq

# Install JWT library
go get github.com/golang-jwt/jwt/v5

# Install environment variable loader
go get github.com/joho/godotenv

# Install bcrypt for password hashing
go get golang.org/x/crypto/bcrypt
```

### Step 4: Create Environment Configuration

Create a `.env` file in the project root:

```bash
# Create .env file
cat > .env << 'EOF'
APP_HOST=localhost
APP_PORT=9090
DB_HOST=localhost
DB_PORT=5432
DB_USER=user
DB_PASSWORD=password
DB_NAME=attendance
JWT_SECRET=your-super-secret-key-change-this-in-production
JWT_EXPIRE_HOUR=3
EOF
```

**Important:** Never commit `.env` to Git! Add it to `.gitignore`

```bash
echo ".env" >> .gitignore
echo "bin/" >> .gitignore
```

---

## Database Setup

### Step 1: Create PostgreSQL Database

```bash
# Using psql
psql -U postgres
CREATE DATABASE attendance;
\q
```

### Step 2: Create Database User (Optional but Recommended)

```bash
# Connect to PostgreSQL
psql -U postgres

# Create a user for the application
CREATE USER user WITH PASSWORD 'password';

# Grant privileges
GRANT ALL PRIVILEGES ON DATABASE attendance TO user;

# Exit
\q
```

### Step 3: Create Migration Files

**File: `migrations/001_create_users_table.up.sql`**

```sql
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
```

**File: `migrations/001_create_users_table.down.sql`**

```sql
DROP INDEX IF EXISTS idx_users_email;
DROP TABLE IF EXISTS users;
```

**File: `migrations/002_create_attendances_table.up.sql`**

```sql
CREATE TABLE IF NOT EXISTS attendances (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    check_in TIMESTAMP NOT NULL,
    check_out TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_attendances_user_id ON attendances(user_id);
CREATE INDEX idx_attendances_check_in ON attendances(check_in);
```

**File: `migrations/002_create_attendances_table.down.sql`**

```sql
DROP INDEX IF EXISTS idx_attendances_user_id;
DROP INDEX IF EXISTS idx_attendances_check_in;
DROP TABLE IF EXISTS attendances;
```

### Step 4: Run Migrations

```bash
# Execute migrations to create tables
psql -U user -d attendance -f migrations/001_create_users_table.up.sql
psql -U user -d attendance -f migrations/002_create_attendances_table.up.sql

# Verify tables were created
psql -U user -d attendance -c "\dt"
```

**Expected Output:**
```
 Schema |    Name      | Type  | Owner
--------+--------------+-------+-------
 public | attendances  | table | user
 public | users        | table | user
```
---
