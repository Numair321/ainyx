# User Age API - Quick Start Script for Windows

Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  User Age API - Setup and Start" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""

# Check if Go is installed
Write-Host "Checking Go installation..." -ForegroundColor Yellow
$goVersion = go version 2>$null
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Go is not installed or not in PATH" -ForegroundColor Red
    Write-Host "Please install Go from https://golang.org/dl/" -ForegroundColor Red
    exit 1
}
Write-Host "✓ Go is installed: $goVersion" -ForegroundColor Green
Write-Host ""

# Check if .env exists
Write-Host "Checking environment configuration..." -ForegroundColor Yellow
if (-not (Test-Path ".env")) {
    Write-Host "⚠ .env file not found. Copying from .env.example..." -ForegroundColor Yellow
    Copy-Item ".env.example" ".env"
    Write-Host "✓ Created .env file" -ForegroundColor Green
    Write-Host "⚠ Please update .env with your database credentials" -ForegroundColor Yellow
    Write-Host ""
} else {
    Write-Host "✓ .env file exists" -ForegroundColor Green
    Write-Host ""
}

# Download dependencies
Write-Host "Downloading Go dependencies..." -ForegroundColor Yellow
go mod download
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Failed to download dependencies" -ForegroundColor Red
    exit 1
}
Write-Host "✓ Dependencies downloaded" -ForegroundColor Green
Write-Host ""

# Build the application
Write-Host "Building the application..." -ForegroundColor Yellow
go build -o bin/server.exe cmd/server/main.go
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Build failed" -ForegroundColor Red
    exit 1
}
Write-Host "✓ Build successful" -ForegroundColor Green
Write-Host ""

# Display next steps
Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  Setup Complete!" -ForegroundColor Green
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "  1. Ensure PostgreSQL is running" -ForegroundColor White
Write-Host "  2. Create database: createdb userdb" -ForegroundColor White
Write-Host "  3. Run migrations:" -ForegroundColor White
Write-Host "     psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql" -ForegroundColor Gray
Write-Host "  4. Update .env with your database credentials" -ForegroundColor White
Write-Host "  5. Start the server:" -ForegroundColor White
Write-Host "     .\bin\server.exe" -ForegroundColor Gray
Write-Host "     OR" -ForegroundColor Gray
Write-Host "     go run cmd/server/main.go" -ForegroundColor Gray
Write-Host ""
Write-Host "Alternative: Use Docker for PostgreSQL:" -ForegroundColor Yellow
Write-Host "  docker-compose up -d" -ForegroundColor Gray
Write-Host ""
Write-Host "API will be available at: http://localhost:3000" -ForegroundColor Cyan
Write-Host "Health check: http://localhost:3000/health" -ForegroundColor Cyan
Write-Host ""
