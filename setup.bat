@echo off
REM Setup script for Go User API

echo.
echo ====================================
echo Go User API - Setup Script
echo ====================================
echo.

REM Check if Go is installed
where go >nul 2>nul
if errorlevel 1 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go 1.21+ from https://golang.org/dl/
    exit /b 1
)

echo [1/5] Go version check...
go version
echo OK!
echo.

echo [2/5] Downloading dependencies...
call go mod download
if errorlevel 1 (
    echo ERROR: Failed to download dependencies
    exit /b 1
)
echo OK!
echo.

echo [3/5] Running go mod tidy...
call go mod tidy
if errorlevel 1 (
    echo ERROR: Failed to tidy modules
    exit /b 1
)
echo OK!
echo.

echo [4/5] Checking .env file...
if not exist .env (
    echo Creating .env from .env.example...
    copy .env.example .env
    echo.
    echo IMPORTANT: Update .env with your PostgreSQL credentials!
    echo Edit the following file: .env
    echo.
) else (
    echo .env already exists
)
echo OK!
echo.

echo [5/5] Building application...
if not exist bin (
    mkdir bin
)
call go build -o bin/server.exe cmd/server/main.go
if errorlevel 1 (
    echo ERROR: Build failed
    exit /b 1
)
echo OK!
echo.

echo.
echo ====================================
echo Setup Complete!
echo ====================================
echo.
echo Next steps:
echo 1. Update .env with PostgreSQL credentials
echo 2. Ensure PostgreSQL is running
echo 3. Create the database: CREATE DATABASE users_db;
echo 4. Run the server: go run cmd/server/main.go
echo.
echo For more information, see README.md
echo.

pause
