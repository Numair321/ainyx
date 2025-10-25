# Troubleshooting Guide

Common issues and their solutions when running the User Age API.

## 🔧 Installation Issues

### Go Not Installed

**Error:**
```
'go' is not recognized as the name of a cmdlet, function, script file, or operable program
```

**Solution:**
1. Download Go from https://golang.org/dl/
2. Install for your platform
3. Verify installation:
   ```bash
   go version
   ```
4. Restart your terminal/PowerShell

---

### PostgreSQL Not Installed

**Error:**
```
Failed to connect to database
```

**Solution:**

**Option 1 - Install PostgreSQL:**
1. Download from https://www.postgresql.org/download/
2. Install and note your password
3. Create database:
   ```bash
   createdb userdb
   ```

**Option 2 - Use Docker:**
```bash
docker-compose up -d
```

---

### Dependencies Download Failed

**Error:**
```
go: module not found
```

**Solution:**
```bash
# Clear module cache
go clean -modcache

# Re-download dependencies
go mod download

# Verify go.mod
go mod tidy
```

---

## 🗄️ Database Issues

### Connection Refused

**Error:**
```
dial tcp [::1]:5432: connect: connection refused
```

**Causes:**
- PostgreSQL is not running
- Wrong host/port in .env
- Firewall blocking connection

**Solution:**

1. **Check if PostgreSQL is running:**
   ```bash
   # Windows
   Get-Service postgresql*
   
   # Linux/Mac
   pg_isready
   ```

2. **Start PostgreSQL:**
   ```bash
   # Windows
   Start-Service postgresql-x64-15
   
   # Linux
   sudo systemctl start postgresql
   
   # Mac
   brew services start postgresql
   
   # Docker
   docker-compose up -d
   ```

3. **Verify .env settings:**
   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_password
   ```

---

### Authentication Failed

**Error:**
```
pq: password authentication failed for user "postgres"
```

**Solution:**
1. Update `.env` with correct password:
   ```env
   DB_PASSWORD=your_actual_password
   ```

2. Test connection:
   ```bash
   psql -U postgres -d userdb
   ```

---

### Database Does Not Exist

**Error:**
```
pq: database "userdb" does not exist
```

**Solution:**
```bash
# Create database
createdb userdb

# Or using psql
psql -U postgres
CREATE DATABASE userdb;
\q
```

---

### Migration Already Applied

**Error:**
```
ERROR: relation "users" already exists
```

**Solution:**
This is not an error if the table exists. To reset:

```bash
# Rollback migration
psql -U postgres -d userdb -f db/migrations/001_create_users_table.down.sql

# Reapply migration
psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql
```

---

### Permission Denied

**Error:**
```
ERROR: permission denied for database userdb
```

**Solution:**
```sql
-- Connect as postgres superuser
psql -U postgres

-- Grant permissions
GRANT ALL PRIVILEGES ON DATABASE userdb TO your_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO your_user;
\q
```

---

## 🌐 Server Issues

### Port Already in Use

**Error:**
```
bind: address already in use
```

**Solution:**

**Option 1 - Change port:**
Edit `.env`:
```env
SERVER_PORT=3001
```

**Option 2 - Kill process using the port:**

```bash
# Windows
netstat -ano | findstr :3000
taskkill /PID <PID> /F

# Linux/Mac
lsof -i :3000
kill -9 <PID>
```

---

### Server Starts but Can't Connect

**Error:**
```
Connection refused
```

**Check:**
1. Server is running:
   ```bash
   curl http://localhost:3000/health
   ```

2. Correct port in .env matches your requests

3. Firewall allows connection:
   ```bash
   # Windows - Add firewall rule
   New-NetFirewallRule -DisplayName "User Age API" -Direction Inbound -Protocol TCP -LocalPort 3000 -Action Allow
   ```

---

### Server Crashes on Startup

**Check logs for specific error:**

Common causes:
- Database not accessible
- Invalid configuration
- Missing environment variables

**Solution:**
```bash
# Run with debug logging
LOG_LEVEL=debug go run cmd/server/main.go
```

---

## 📝 API Request Issues

### 400 Bad Request - Validation Error

**Error Response:**
```json
{
  "error": "Validation failed",
  "details": {
    "Name": "required"
  }
}
```

**Solution:**
Ensure all required fields are provided with correct types:
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

---

### 400 Bad Request - Invalid Date

**Error Response:**
```json
{
  "error": "Validation failed",
  "details": {
    "Dob": "datetime"
  }
}
```

**Solution:**
Use correct date format: `YYYY-MM-DD`
```json
{
  "name": "Alice",
  "dob": "1990-05-10"  // Not: "05-10-1990" or "1990/05/10"
}
```

---

### 404 Not Found

**Error:**
```json
{
  "error": "User not found"
}
```

**Causes:**
- User ID doesn't exist
- User was deleted
- Wrong endpoint

**Solution:**
1. List all users to verify IDs:
   ```bash
   curl http://localhost:3000/users
   ```

2. Check endpoint spelling:
   - ✅ `/users/1`
   - ❌ `/user/1`
   - ❌ `/api/users/1`

---

### 500 Internal Server Error

**Check server logs for details.**

Common causes:
- Database connection lost
- SQL query error
- Application bug

**Solution:**
1. Check server logs
2. Verify database is running
3. Test database connection:
   ```bash
   psql -U postgres -d userdb -c "SELECT 1;"
   ```

---

## 🧪 Development Issues

### SQLC Generate Fails

**Error:**
```
sqlc: command not found
```

**Solution:**
Install SQLC:
```bash
# Windows (using scoop)
scoop install sqlc

# Mac
brew install sqlc

# Linux
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Verify
sqlc version
```

---

### Code Changes Not Reflected

**Solution:**
1. Stop the server (Ctrl+C)
2. Rebuild:
   ```bash
   go build -o bin/server.exe cmd/server/main.go
   ```
3. Run again:
   ```bash
   .\bin\server.exe
   ```

Or use `go run` for automatic rebuilding:
```bash
go run cmd/server/main.go
```

---

### Import Path Errors

**Error:**
```
cannot find package "github.com/user/user-age-api/..."
```

**Solution:**
Update module name in `go.mod` to match your import paths, or use the provided name:
```go
module github.com/user/user-age-api
```

---

## 🐳 Docker Issues

### Docker Compose Fails

**Error:**
```
Cannot connect to the Docker daemon
```

**Solution:**
1. Start Docker Desktop (Windows/Mac)
2. Verify Docker is running:
   ```bash
   docker --version
   docker ps
   ```

---

### PostgreSQL Container Won't Start

**Check logs:**
```bash
docker-compose logs postgres
```

**Common fixes:**
```bash
# Remove old volumes
docker-compose down -v

# Restart
docker-compose up -d

# Check status
docker-compose ps
```

---

## 📊 Performance Issues

### Slow Response Times

**Possible causes:**
- Database query inefficiency
- Network latency
- Resource constraints

**Solutions:**

1. **Check database indexes:**
   ```sql
   \d users
   -- Ensure index on id exists
   ```

2. **Monitor connections:**
   ```sql
   SELECT count(*) FROM pg_stat_activity;
   ```

3. **Enable query logging:**
   ```env
   LOG_LEVEL=debug
   ```

---

### High Memory Usage

**Check:**
```bash
# Windows
Get-Process | Where-Object {$_.Name -like "*server*"}

# Linux/Mac
ps aux | grep server
```

**Solutions:**
- Restart server periodically
- Check for connection leaks
- Profile with pprof:
  ```go
  import _ "net/http/pprof"
  ```

---

## 🔍 Testing Issues

### cURL Not Working

**Windows PowerShell alternative:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/users
```

**Or install cURL:**
```bash
# Windows
choco install curl

# Verify
curl --version
```

---

### Postman Import Fails

**Solution:**
1. Ensure `postman_collection.json` is valid JSON
2. Use "Import" → "File" → Select `postman_collection.json`
3. Update base_url variable if needed

---

## 🛠️ Configuration Issues

### Environment Variables Not Loading

**Check:**
```bash
# Verify .env exists
ls .env

# Check contents
cat .env  # Linux/Mac
type .env # Windows
```

**Solution:**
1. Ensure `.env` file exists (copy from `.env.example`)
2. Restart server after changes
3. Verify loading in code:
   ```go
   fmt.Printf("DB_HOST: %s\n", os.Getenv("DB_HOST"))
   ```

---

### Logging Not Working

**Check log level:**
```env
LOG_LEVEL=debug  # Change to debug for verbose logs
ENV=development  # Development mode has colored logs
```

**Verify:**
```bash
# Start server and check output
go run cmd/server/main.go
```

---

## 📱 Platform-Specific Issues

### Windows Firewall Blocking

**Solution:**
```powershell
# Allow through firewall
New-NetFirewallRule -DisplayName "User Age API" `
  -Direction Inbound `
  -Protocol TCP `
  -LocalPort 3000 `
  -Action Allow
```

---

### Linux Permission Errors

**Error:**
```
permission denied
```

**Solution:**
```bash
# Make script executable
chmod +x bin/server

# Or run with go
go run cmd/server/main.go
```

---

### macOS Security Warnings

**Error:**
```
"server" cannot be opened because the developer cannot be verified
```

**Solution:**
```bash
# Allow execution
xattr -d com.apple.quarantine bin/server

# Or compile from source
go build -o bin/server cmd/server/main.go
```

---

## 📞 Getting Help

### Enable Debug Mode

```env
LOG_LEVEL=debug
ENV=development
```

### Check Server Logs

Look for:
- Connection errors
- SQL errors
- Validation errors
- Stack traces

### Verify System Requirements

```bash
# Check Go version
go version  # Should be 1.21+

# Check PostgreSQL
psql --version  # Should be 12+

# Check network
curl http://localhost:3000/health
```

---

## ✅ Health Check Checklist

Run through this checklist when troubleshooting:

- [ ] Go is installed and in PATH
- [ ] PostgreSQL is installed and running
- [ ] Database `userdb` exists
- [ ] Migrations have been applied
- [ ] `.env` file exists with correct values
- [ ] Dependencies downloaded (`go mod download`)
- [ ] Port 3000 is available
- [ ] No firewall blocking connection
- [ ] Server starts without errors
- [ ] Health endpoint returns 200 OK

---

## 🆘 Still Having Issues?

1. **Check the logs** - Most errors are explained in server output
2. **Verify environment** - Ensure all prerequisites are met
3. **Test connection** - Try the health endpoint first
4. **Start fresh** - Sometimes a clean restart helps:
   ```bash
   # Stop server
   # Stop database
   # Start database
   # Apply migrations
   # Start server
   ```

---

For more information, see:
- [README.md](README.md) - Complete documentation
- [QUICKSTART.md](QUICKSTART.md) - Setup guide
- [API_TESTING_GUIDE.md](API_TESTING_GUIDE.md) - API testing examples
