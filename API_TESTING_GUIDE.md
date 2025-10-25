# API Testing Guide

Complete guide to test all API endpoints with examples.

## 🔍 Prerequisites

- Server running on `http://localhost:3000`
- PostgreSQL database set up with migrations applied

## 🏥 Health Check

### Check API Status

**cURL:**
```bash
curl http://localhost:3000/health
```

**PowerShell:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/health
```

**Expected Response:**
```json
{
  "status": "ok",
  "service": "user-age-api"
}
```

---

## 👤 User Endpoints

### 1. Create User

**cURL:**
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

**PowerShell:**
```powershell
$body = @{
    name = "Alice"
    dob = "1990-05-10"
} | ConvertTo-Json

Invoke-RestMethod -Uri http://localhost:3000/users `
  -Method Post `
  -ContentType "application/json" `
  -Body $body
```

**Expected Response:** `201 Created`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

**Error Cases:**

Missing name:
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"dob":"1990-05-10"}'
```

Response: `400 Bad Request`
```json
{
  "error": "Validation failed",
  "details": {
    "Name": "required"
  }
}
```

Invalid date format:
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","dob":"05-10-1990"}'
```

Response: `400 Bad Request`
```json
{
  "error": "Validation failed",
  "details": {
    "Dob": "datetime"
  }
}
```

---

### 2. Get User by ID

**cURL:**
```bash
curl http://localhost:3000/users/1
```

**PowerShell:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/users/1
```

**Expected Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

**Error Case - User Not Found:**
```bash
curl http://localhost:3000/users/999
```

Response: `404 Not Found`
```json
{
  "error": "User not found"
}
```

**Error Case - Invalid ID:**
```bash
curl http://localhost:3000/users/abc
```

Response: `400 Bad Request`
```json
{
  "error": "Invalid user ID"
}
```

---

### 3. List All Users

**cURL:**
```bash
curl http://localhost:3000/users
```

**PowerShell:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/users
```

**Expected Response:** `200 OK`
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

**Empty List Response:**
```json
[]
```

---

### 4. Update User

**cURL:**
```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'
```

**PowerShell:**
```powershell
$body = @{
    name = "Alice Updated"
    dob = "1991-03-15"
} | ConvertTo-Json

Invoke-RestMethod -Uri http://localhost:3000/users/1 `
  -Method Put `
  -ContentType "application/json" `
  -Body $body
```

**Expected Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15",
  "age": 34
}
```

**Error Case - User Not Found:**
```bash
curl -X PUT http://localhost:3000/users/999 \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","dob":"1990-01-01"}'
```

Response: `404 Not Found`
```json
{
  "error": "User not found"
}
```

---

### 5. Delete User

**cURL:**
```bash
curl -X DELETE http://localhost:3000/users/1
```

**PowerShell:**
```powershell
Invoke-RestMethod -Uri http://localhost:3000/users/1 -Method Delete
```

**Expected Response:** `204 No Content`
(No response body)

**Error Case - User Not Found:**
```bash
curl -X DELETE http://localhost:3000/users/999
```

Response: `404 Not Found`
```json
{
  "error": "User not found"
}
```

---

## 🧪 Complete Test Scenario

### Step-by-step Testing Flow

```bash
# 1. Check health
curl http://localhost:3000/health

# 2. Create first user
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'

# 3. Create second user
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","dob":"1985-03-15"}'

# 4. List all users
curl http://localhost:3000/users

# 5. Get specific user
curl http://localhost:3000/users/1

# 6. Update user
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Smith","dob":"1990-05-10"}'

# 7. Verify update
curl http://localhost:3000/users/1

# 8. Delete user
curl -X DELETE http://localhost:3000/users/2

# 9. Verify deletion
curl http://localhost:3000/users
```

---

## 📊 PowerShell Test Script

Save as `test-api.ps1`:

```powershell
# API Testing Script
$baseUrl = "http://localhost:3000"

Write-Host "=== User Age API Testing ===" -ForegroundColor Cyan

# 1. Health Check
Write-Host "`n1. Health Check" -ForegroundColor Yellow
Invoke-RestMethod -Uri "$baseUrl/health"

# 2. Create User
Write-Host "`n2. Creating User 'Alice'" -ForegroundColor Yellow
$user1 = @{
    name = "Alice"
    dob = "1990-05-10"
} | ConvertTo-Json

$createdUser = Invoke-RestMethod -Uri "$baseUrl/users" `
    -Method Post `
    -ContentType "application/json" `
    -Body $user1

Write-Host "Created: $($createdUser.name), Age: $($createdUser.age)" -ForegroundColor Green

# 3. Create Another User
Write-Host "`n3. Creating User 'Bob'" -ForegroundColor Yellow
$user2 = @{
    name = "Bob"
    dob = "1985-03-15"
} | ConvertTo-Json

Invoke-RestMethod -Uri "$baseUrl/users" `
    -Method Post `
    -ContentType "application/json" `
    -Body $user2

# 4. List All Users
Write-Host "`n4. Listing All Users" -ForegroundColor Yellow
$users = Invoke-RestMethod -Uri "$baseUrl/users"
$users | Format-Table -AutoSize

# 5. Get User by ID
Write-Host "`n5. Getting User ID 1" -ForegroundColor Yellow
$user = Invoke-RestMethod -Uri "$baseUrl/users/1"
$user | Format-List

# 6. Update User
Write-Host "`n6. Updating User ID 1" -ForegroundColor Yellow
$updateData = @{
    name = "Alice Updated"
    dob = "1991-03-15"
} | ConvertTo-Json

$updatedUser = Invoke-RestMethod -Uri "$baseUrl/users/1" `
    -Method Put `
    -ContentType "application/json" `
    -Body $updateData

Write-Host "Updated: $($updatedUser.name), New Age: $($updatedUser.age)" -ForegroundColor Green

# 7. Delete User
Write-Host "`n7. Deleting User ID 2" -ForegroundColor Yellow
Invoke-RestMethod -Uri "$baseUrl/users/2" -Method Delete
Write-Host "User deleted successfully" -ForegroundColor Green

# 8. Verify Deletion
Write-Host "`n8. Listing Remaining Users" -ForegroundColor Yellow
$remainingUsers = Invoke-RestMethod -Uri "$baseUrl/users"
$remainingUsers | Format-Table -AutoSize

Write-Host "`n=== Testing Complete ===" -ForegroundColor Cyan
```

Run with:
```powershell
.\test-api.ps1
```

---

## 🎯 Validation Test Cases

### Valid Inputs

```bash
# Valid name and DOB
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","dob":"1995-12-25"}'

# Minimum valid name (1 character)
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"A","dob":"2000-01-01"}'

# Maximum valid name (255 characters)
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"'$(printf 'A%.0s' {1..255})'","dob":"1990-01-01"}'
```

### Invalid Inputs

```bash
# Empty name
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"","dob":"1990-01-01"}'

# Missing DOB
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test"}'

# Invalid date format
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","dob":"1990/01/01"}'

# Future date
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","dob":"2030-01-01"}'
```

---

## 📈 Performance Testing

### Simple Load Test (Linux/Mac)

```bash
# Install hey: https://github.com/rakyll/hey
# Run 1000 requests with 10 concurrent connections
hey -n 1000 -c 10 http://localhost:3000/users
```

### Concurrent Requests (PowerShell)

```powershell
1..10 | ForEach-Object -Parallel {
    Invoke-RestMethod -Uri http://localhost:3000/users
}
```

---

## 🐛 Debugging Tips

### Check Server Logs
The server outputs detailed logs including:
- Request method, path, status, and duration
- Error details
- Database operations

### Common Issues

**Connection Refused:**
```
Ensure server is running: go run cmd/server/main.go
```

**404 on valid endpoint:**
```
Check URL and method are correct
Verify server is running on port 3000
```

**500 Internal Server Error:**
```
Check server logs for error details
Verify database connection
Ensure migrations are applied
```

---

## 📱 Mobile Testing

### Using HTTP Client Apps

**iOS/Android:**
- **Postman Mobile** - Import the collection
- **HTTP Request** - Manual testing
- **Rest Client** - Simple requests

---

## ✅ Test Checklist

- [ ] Health endpoint returns 200 OK
- [ ] Create user returns 201 with correct age
- [ ] Get user by ID returns correct data
- [ ] List users returns all users
- [ ] Update user modifies data correctly
- [ ] Delete user returns 204
- [ ] Invalid ID returns 400
- [ ] Non-existent user returns 404
- [ ] Missing required fields returns 400
- [ ] Invalid date format returns 400
- [ ] Age is calculated correctly
- [ ] Logs show request details

---

For automated testing, import the Postman collection: [`postman_collection.json`](postman_collection.json)
