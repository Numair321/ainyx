# 📚 User Age API - Documentation Index

Welcome to the User Age API documentation! This index will guide you to the right resources.

## 🚀 Getting Started

**New to this project?** Start here:

1. **[QUICKSTART.md](QUICKSTART.md)** - Get up and running in 5 minutes
   - Quick installation steps
   - Docker setup
   - First API call
   - Basic troubleshooting

2. **[README.md](README.md)** - Complete project documentation
   - Full feature list
   - Detailed setup instructions
   - Architecture overview
   - API reference

## 📖 Documentation Files

### Core Documentation

| File | Purpose | When to Use |
|------|---------|-------------|
| [README.md](README.md) | Main documentation | Understanding the full project |
| [QUICKSTART.md](QUICKSTART.md) | Quick start guide | Getting started quickly |
| [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) | Project overview | Understanding what's included |
| [API_TESTING_GUIDE.md](API_TESTING_GUIDE.md) | API testing examples | Testing all endpoints |
| [TROUBLESHOOTING.md](TROUBLESHOOTING.md) | Common issues & fixes | When things go wrong |

### Setup Files

| File | Purpose |
|------|---------|
| [.env.example](.env.example) | Environment variables template |
| [docker-compose.yml](docker-compose.yml) | Docker PostgreSQL setup |
| [setup.ps1](setup.ps1) | Windows setup script |
| [Makefile](Makefile) | Build automation |

### Testing & Development

| File | Purpose |
|------|---------|
| [postman_collection.json](postman_collection.json) | Postman API collection |

## 🎯 Quick Navigation

### I want to...

**...install and run the project**
- → [QUICKSTART.md](QUICKSTART.md)

**...understand the architecture**
- → [README.md#architecture](README.md#%EF%B8%8F-architecture)

**...test the API**
- → [API_TESTING_GUIDE.md](API_TESTING_GUIDE.md)

**...fix an error**
- → [TROUBLESHOOTING.md](TROUBLESHOOTING.md)

**...see what's included**
- → [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)

**...learn about endpoints**
- → [README.md#api-endpoints](README.md#-api-endpoints)

**...configure the environment**
- → [README.md#environment-variables](README.md#-environment-variables)

**...deploy to production**
- → [README.md](README.md) (see Build section)

## 📂 Project Structure

```
d:\ainyx\
├── 📄 Documentation
│   ├── README.md                    # Main documentation
│   ├── QUICKSTART.md                # Quick start guide
│   ├── PROJECT_SUMMARY.md           # Project overview
│   ├── API_TESTING_GUIDE.md         # API testing guide
│   ├── TROUBLESHOOTING.md           # Troubleshooting guide
│   └── DOCS_INDEX.md                # This file
│
├── 🚀 Application Code
│   ├── cmd/server/main.go           # Entry point
│   ├── config/config.go             # Configuration
│   ├── internal/                    # Application layers
│   │   ├── handler/                 # HTTP handlers
│   │   ├── service/                 # Business logic
│   │   ├── repository/              # Data access
│   │   ├── models/                  # Data models
│   │   ├── routes/                  # Route definitions
│   │   ├── middleware/              # HTTP middleware
│   │   └── logger/                  # Logging setup
│   └── db/                          # Database files
│       ├── migrations/              # SQL migrations
│       ├── queries/                 # SQLC queries
│       └── sqlc/                    # Generated code
│
├── ⚙️ Configuration
│   ├── .env.example                 # Environment template
│   ├── go.mod                       # Go dependencies
│   ├── sqlc.yaml                    # SQLC config
│   └── docker-compose.yml           # Docker setup
│
└── 🛠️ Tools & Scripts
    ├── Makefile                     # Build automation
    ├── setup.ps1                    # Setup script
    └── postman_collection.json      # API collection
```

## 🔑 Key Concepts

### Age Calculation
The API calculates user age dynamically from their date of birth using Go's time package. See [user_service.go](internal/service/user_service.go) for implementation.

### Clean Architecture
The project follows clean architecture with three main layers:
- **Handler** - HTTP request/response
- **Service** - Business logic
- **Repository** - Database access

See [README.md#architecture](README.md#%EF%B8%8F-architecture) for details.

### Type-Safe Queries
Uses SQLC to generate type-safe Go code from SQL queries. See [db/queries/](db/queries/) for query definitions.

## 🧪 Testing

### Quick Test
```bash
curl http://localhost:3000/health
```

### Full Test Suite
See [API_TESTING_GUIDE.md](API_TESTING_GUIDE.md) for:
- All endpoint examples
- Error case testing
- PowerShell test scripts
- Performance testing

### Using Postman
Import [postman_collection.json](postman_collection.json) for ready-to-use API requests.

## 🔧 Common Tasks

### Start the Server
```bash
go run cmd/server/main.go
```

### Build the Application
```bash
go build -o bin/server.exe cmd/server/main.go
```

### Run Migrations
```bash
psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql
```

### Run Tests
```bash
go test ./...
```

### Generate SQLC Code
```bash
sqlc generate
```

## 📊 API Endpoints Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/users` | Create user |
| GET | `/users` | List all users |
| GET | `/users/:id` | Get user by ID |
| PUT | `/users/:id` | Update user |
| DELETE | `/users/:id` | Delete user |

See [README.md#api-endpoints](README.md#-api-endpoints) for full details.

## 🛠️ Tech Stack

- **Framework**: GoFiber
- **Database**: PostgreSQL
- **Query Builder**: SQLC
- **Logging**: Uber Zap
- **Validation**: go-playground/validator

See [README.md#tech-stack](README.md#-tech-stack) for versions.

## 🆘 Need Help?

1. **Quick issues** → [QUICKSTART.md](QUICKSTART.md)
2. **Setup problems** → [TROUBLESHOOTING.md](TROUBLESHOOTING.md)
3. **API questions** → [API_TESTING_GUIDE.md](API_TESTING_GUIDE.md)
4. **General info** → [README.md](README.md)

## 📝 Examples

### Create a User
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

### Get User (with calculated age)
```bash
curl http://localhost:3000/users/1
```

Response:
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

More examples in [API_TESTING_GUIDE.md](API_TESTING_GUIDE.md).

## 🎓 Learning Resources

### Understanding the Code

1. **Entry Point**: [cmd/server/main.go](cmd/server/main.go)
2. **Request Flow**: Handler → Service → Repository → Database
3. **Age Calculation**: [internal/service/user_service.go](internal/service/user_service.go)
4. **Validation**: [internal/models/user.go](internal/models/user.go)
5. **Database Queries**: [db/queries/users.sql](db/queries/users.sql)

### Best Practices Demonstrated

- Clean Architecture
- Dependency Injection
- Input Validation
- Error Handling
- Structured Logging
- Type-Safe Database Access

## 🚀 Deployment

See [README.md](README.md) for:
- Building for production
- Environment configuration
- Running with Docker
- Performance tuning

## 📄 File Descriptions

### Documentation Files

- **README.md** (449 lines) - Complete project documentation with setup, API reference, and architecture
- **QUICKSTART.md** (204 lines) - Fast setup guide with common commands
- **PROJECT_SUMMARY.md** (277 lines) - Overview of all created files and features
- **API_TESTING_GUIDE.md** (519 lines) - Comprehensive API testing examples
- **TROUBLESHOOTING.md** (707 lines) - Solutions to common problems

### Application Files

- **main.go** - Application entry point, server initialization
- **config.go** - Configuration management from environment
- **user_handler.go** - HTTP request handlers with validation
- **user_service.go** - Business logic and age calculation
- **user_repository.go** - Database operations using SQLC
- **routes.go** - Route definitions
- **middleware.go** - Logging and error handling middleware
- **logger.go** - Uber Zap logger configuration
- **user.go** - Data models and DTOs

### Database Files

- **001_create_users_table.up.sql** - Create users table
- **001_create_users_table.down.sql** - Drop users table
- **users.sql** - SQLC query definitions
- **db.go, models.go, users.sql.go** - Generated SQLC code

## 🎯 Next Steps

After reading this index:

1. **First time?** → Start with [QUICKSTART.md](QUICKSTART.md)
2. **Want details?** → Read [README.md](README.md)
3. **Ready to test?** → Use [API_TESTING_GUIDE.md](API_TESTING_GUIDE.md)
4. **Having issues?** → Check [TROUBLESHOOTING.md](TROUBLESHOOTING.md)

---

**Project Status**: ✅ Complete and ready to use!

Last Updated: 2025-10-25
