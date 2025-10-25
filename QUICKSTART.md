# Quick Start Guide

## 🚀 Get Started in 5 Minutes

### Option 1: Using Docker (Recommended)

1. **Start PostgreSQL with Docker:**
   ```bash
   docker-compose up -d
   ```

2. **Copy environment file:**
   ```bash
   copy .env.example .env
   ```

3. **Run the application:**
   ```bash
   go run cmd/server/main.go
   ```

4. **Test the API:**
   ```bash
   curl http://localhost:3000/health
   ```

### Option 2: Using PowerShell Script (Windows)

1. **Run the setup script:**
   ```powershell
   .\setup.ps1
   ```

2. **Start PostgreSQL and create database**

3. **Run migrations:**
   ```powershell
   psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql
   ```

4. **Start the server:**
   ```powershell
   .\bin\server.exe
   ```

### Option 3: Manual Setup

1. **Install dependencies:**
   ```bash
   go mod download
   ```

2. **Setup environment:**
   ```bash
   copy .env.example .env
   # Edit .env with your database credentials
   ```

3. **Create database:**
   ```sql
   CREATE DATABASE userdb;
   ```

4. **Run migrations:**
   ```bash
   psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql
   ```

5. **Start the server:**
   ```bash
   go run cmd/server/main.go
   ```

## 🧪 Test the API

### Create a User

**Using cURL:**
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Alice\",\"dob\":\"1990-05-10\"}"
```

**Using PowerShell:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/users `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"name":"Alice","dob":"1990-05-10"}'
```

**Expected Response:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

### Get All Users

```bash
curl http://localhost:3000/users
```

### Get User by ID

```bash
curl http://localhost:3000/users/1
```

### Update User

```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Alice Updated\",\"dob\":\"1991-03-15\"}"
```

### Delete User

```bash
curl -X DELETE http://localhost:3000/users/1
```

## 📦 Using Postman

Import the `postman_collection.json` file into Postman for easy testing.

## 🐛 Troubleshooting

### Database Connection Error

**Error:** `Failed to connect to database`

**Solution:**
- Ensure PostgreSQL is running
- Check your `.env` credentials
- Verify database exists: `psql -l`

### Port Already in Use

**Error:** `bind: address already in use`

**Solution:**
- Change `SERVER_PORT` in `.env`
- Or kill the process using port 3000:
  ```powershell
  # Windows
  netstat -ano | findstr :3000
  taskkill /PID <PID> /F
  ```

### Migration Errors

**Error:** `relation "users" already exists`

**Solution:**
- Run rollback migration:
  ```bash
  psql -U postgres -d userdb -f db/migrations/001_create_users_table.down.sql
  ```
- Then run up migration again

## 📚 Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Check out the [API endpoints](README.md#-api-endpoints)
- Explore the [project structure](README.md#-project-structure)
- Learn about [architecture](README.md#%EF%B8%8F-architecture)

## 💡 Tips

- Use `LOG_LEVEL=debug` in `.env` for detailed logs
- Import Postman collection for easier API testing
- Check logs for any errors: server outputs to console
- Use Docker for consistent database environment

## 🎯 Validation Rules

- `name`: Required, 1-255 characters
- `dob`: Required, format: `YYYY-MM-DD` (e.g., `1990-05-10`)

## ❓ Common Questions

**Q: How is age calculated?**
A: Age is calculated dynamically based on the current date and the stored date of birth.

**Q: Can I use MySQL instead of PostgreSQL?**
A: Yes, but you'll need to modify the migration files and update the database driver.

**Q: How do I regenerate SQLC code?**
A: Run `sqlc generate` after modifying SQL queries in `db/queries/`.

**Q: Where are the logs stored?**
A: Logs are output to the console (stdout/stderr). You can redirect them to a file if needed.

---

For more details, see the complete [README.md](README.md)
