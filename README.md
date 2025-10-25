# User Age API

A RESTful API built with Go to manage users with their name and date of birth (DOB). The API dynamically calculates and returns a user's age when fetching user details.

## 📋 Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Database Setup](#database-setup)
- [Running the Application](#running-the-application)
- [API Endpoints](#api-endpoints)
- [Testing](#testing)
- [Environment Variables](#environment-variables)

## ✨ Features

- Create, Read, Update, and Delete (CRUD) operations for users
- Dynamic age calculation based on date of birth
- Input validation using go-playground/validator
- Structured logging with Uber Zap
- Type-safe database queries with SQLC
- Clean architecture with separation of concerns
- Graceful shutdown
- Health check endpoint

## 🛠 Tech Stack

- **Framework**: [GoFiber](https://gofiber.io/) - Fast HTTP framework
- **Database**: PostgreSQL
- **Query Builder**: [SQLC](https://sqlc.dev/) - Generate type-safe code from SQL
- **Logging**: [Uber Zap](https://github.com/uber-go/zap) - Blazing fast, structured logging
- **Validation**: [go-playground/validator](https://github.com/go-playground/validator) - Input validation
- **Configuration**: godotenv - Environment variable management

## 📁 Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── config/
│   └── config.go                # Configuration management
├── db/
│   ├── migrations/              # SQL migration files
│   │   ├── 001_create_users_table.up.sql
│   │   └── 001_create_users_table.down.sql
│   ├── queries/                 # SQLC query definitions
│   │   └── users.sql
│   └── sqlc/                    # Generated SQLC code
│       ├── db.go
│       ├── models.go
│       └── users.sql.go
├── internal/
│   ├── handler/                 # HTTP handlers
│   │   └── user_handler.go
│   ├── repository/              # Database access layer
│   │   └── user_repository.go
│   ├── service/                 # Business logic layer
│   │   └── user_service.go
│   ├── routes/                  # Route definitions
│   │   └── routes.go
│   ├── middleware/              # HTTP middleware
│   │   └── middleware.go
│   ├── models/                  # Domain models and DTOs
│   │   └── user.go
│   └── logger/                  # Logger configuration
│       └── logger.go
├── .env.example                 # Example environment variables
├── .gitignore
├── go.mod
├── go.sum
├── sqlc.yaml                    # SQLC configuration
└── README.md
```

## 📦 Prerequisites

Before you begin, ensure you have the following installed:

- [Go](https://golang.org/doc/install) (version 1.21 or higher)
- [PostgreSQL](https://www.postgresql.org/download/) (version 12 or higher)
- [SQLC](https://docs.sqlc.dev/en/latest/overview/install.html) (optional, for regenerating DB code)

## 🚀 Installation

1. **Clone the repository** (or navigate to your project directory):

```bash
cd d:\ainyx
```

2. **Install Go dependencies**:

```bash
go mod download
```

3. **Create environment file**:

```bash
copy .env.example .env
```

4. **Edit `.env` file** with your database credentials:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=userdb
DB_SSLMODE=disable

SERVER_PORT=3000
SERVER_HOST=0.0.0.0

LOG_LEVEL=info
ENV=development
```

## 🗄️ Database Setup

### 1. Create Database

Connect to PostgreSQL and create the database:

```sql
CREATE DATABASE userdb;
```

### 2. Run Migrations

Connect to the `userdb` database and run the migration:

```bash
psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql
```

Or manually execute the SQL:

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_name ON users(name);
```

### 3. (Optional) Regenerate SQLC Code

If you modify the SQL queries in `db/queries/users.sql`, regenerate the code:

```bash
sqlc generate
```

## ▶️ Running the Application

### Development Mode

```bash
go run cmd/server/main.go
```

### Build and Run

```bash
# Build the binary
go build -o bin/server cmd/server/main.go

# Run the binary
./bin/server
```

### Using Windows PowerShell

```powershell
# Build
go build -o bin/server.exe cmd/server/main.go

# Run
.\bin\server.exe
```

The server will start on `http://localhost:3000` (or the port specified in your `.env` file).

## 📡 API Endpoints

### Health Check

**GET** `/health`

**Response:**
```json
{
  "status": "ok",
  "service": "user-age-api"
}
```

### Create User

**POST** `/users`

**Request Body:**
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response:** `201 Created`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

### Get User by ID

**GET** `/users/:id`

**Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

**Error Response:** `404 Not Found`
```json
{
  "error": "User not found"
}
```

### List All Users

**GET** `/users`

**Response:** `200 OK`
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 35
  },
  {
    "id": 2,
    "name": "Bob",
    "dob": "1985-03-15",
    "age": 40
  }
]
```

### Update User

**PUT** `/users/:id`

**Request Body:**
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15",
  "age": 34
}
```

### Delete User

**DELETE** `/users/:id`

**Response:** `204 No Content`

## 🧪 Testing

### Using cURL

**Create a user:**
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

**Get a user:**
```bash
curl http://localhost:3000/users/1
```

**List all users:**
```bash
curl http://localhost:3000/users
```

**Update a user:**
```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'
```

**Delete a user:**
```bash
curl -X DELETE http://localhost:3000/users/1
```

### Using PowerShell (Windows)

**Create a user:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/users `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"name":"Alice","dob":"1990-05-10"}'
```

**Get a user:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/users/1 -Method Get
```

## 🔧 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `userdb` |
| `DB_SSLMODE` | SSL mode for database connection | `disable` |
| `SERVER_HOST` | Server host | `0.0.0.0` |
| `SERVER_PORT` | Server port | `3000` |
| `LOG_LEVEL` | Logging level (debug, info, warn, error) | `info` |
| `ENV` | Environment (development, production) | `development` |

## 🏗️ Architecture

The application follows Clean Architecture principles with clear separation of concerns:

- **Handler Layer**: Handles HTTP requests/responses and input validation
- **Service Layer**: Contains business logic and age calculation
- **Repository Layer**: Manages database operations using SQLC
- **Models**: Defines domain entities and DTOs

### Age Calculation

The age is calculated dynamically in the service layer using Go's `time` package:

```go
func calculateAge(dob time.Time) int {
    now := time.Now()
    age := now.Year() - dob.Year()
    
    // Adjust if birthday hasn't occurred this year
    if now.YearDay() < dob.YearDay() {
        age--
    }
    
    return age
}
```

## 📝 Logging

The application uses Uber Zap for structured logging. Logs include:

- HTTP request details (method, path, status, duration)
- Database operations
- Errors and warnings

Example log output:
```
2025-10-25T10:30:45.123Z INFO HTTP Request {"method": "POST", "path": "/users", "status": 201, "duration": "15ms"}
```

## 🛡️ Error Handling

The API returns appropriate HTTP status codes:

- `200 OK` - Successful GET/PUT requests
- `201 Created` - Successful POST requests
- `204 No Content` - Successful DELETE requests
- `400 Bad Request` - Invalid input or validation errors
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server errors

Error responses include descriptive messages:

```json
{
  "error": "Validation failed",
  "details": {
    "name": "required",
    "dob": "datetime"
  }
}
```

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 👥 Authors

- Your Name

## 🙏 Acknowledgments

- GoFiber team for the excellent web framework
- SQLC for type-safe SQL
- Uber for Zap logging library
