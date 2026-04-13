@echo off
echo === Quick Start - Pharma Compliance Platform ===

REM Check if Docker Desktop is running
docker version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Docker Desktop is not running. Please start Docker Desktop first.
    echo.
    echo Steps to fix:
    echo 1. Start Docker Desktop from Start Menu
    echo 2. Wait for Docker to fully start
    echo 3. Run this script again
    pause
    exit /b 1
)

echo [SUCCESS] Docker is running!

REM Create environment file if needed
if not exist "deploy\.env" (
    echo [INFO] Creating environment file...
    copy "deploy\.env.example" "deploy\.env"
)

REM Create storage directories
echo [INFO] Creating storage directories...
if not exist "storage" mkdir storage
if not exist "storage\uploads" mkdir storage\uploads
if not exist "storage\temp" mkdir storage\temp
if not exist "storage\blobs" mkdir storage\blobs

REM Stop existing containers
echo [INFO] Stopping existing containers...
docker-compose -f deploy\docker-compose.dev.yml down 2>nul

REM Start MySQL first
echo [INFO] Starting MySQL...
docker-compose -f deploy\docker-compose.dev.yml up -d mysql

REM Wait for MySQL to be ready
echo [INFO] Waiting for MySQL to start...
timeout /t 15 /nobreak >nul

REM Start backend
echo [INFO] Starting backend...
docker-compose -f deploy\docker-compose.dev.yml up -d backend

REM Wait for backend to be ready
echo [INFO] Waiting for backend to start...
timeout /t 10 /nobreak >nul

REM Start frontend
echo [INFO] Starting frontend...
docker-compose -f deploy\docker-compose.dev.yml up -d frontend

REM Wait for everything to be ready
echo [INFO] Waiting for services to be ready...
timeout /t 10 /nobreak >nul

REM Check status
echo.
echo [INFO] Checking service status...
docker-compose -f deploy\docker-compose.dev.yml ps

echo.
echo === Platform Started Successfully! ===
echo.
echo Access URLs:
echo Frontend: http://localhost:5173
echo Backend API: http://localhost:8080
echo.
echo Default Login:
echo Username: admin
echo Password: admin1234
echo.
echo Useful Commands:
echo View logs: docker-compose -f deploy\docker-compose.dev.yml logs -f [service-name]
echo Stop all: docker-compose -f deploy\docker-compose.dev.yml down
echo Restart: docker-compose -f deploy\docker-compose.dev.yml restart
echo.
echo [SUCCESS] Quick start complete!

pause
