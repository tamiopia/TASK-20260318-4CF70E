@echo off
REM Docker Setup Script for Pharma Compliance Platform (Windows)
REM This script sets up the Docker environment and runs the complete platform

echo === Pharma Compliance Platform Docker Setup ===

REM Check if Docker is installed
docker --version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Docker is not installed. Please install Docker Desktop first.
    pause
    exit /b 1
)

docker-compose --version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Docker Compose is not installed. Please install Docker Compose first.
    pause
    exit /b 1
)

REM Check if we're in the right directory
if not exist "deploy\docker-compose.dev.yml" (
    echo [ERROR] Please run this script from the repo directory.
    pause
    exit /b 1
)

REM Create necessary directories
echo [INFO] Creating necessary directories...
if not exist "storage" mkdir storage
if not exist "storage\uploads" mkdir storage\uploads
if not exist "storage\temp" mkdir storage\temp
if not exist "storage\blobs" mkdir storage\blobs
if not exist "storage\logs" mkdir storage\logs
if not exist "storage\backups" mkdir storage\backups
if not exist "mysql_data" mkdir mysql_data

REM Copy environment file if it doesn't exist
if not exist "deploy\.env" (
    echo [INFO] Creating environment file from template...
    copy "deploy\.env.example" "deploy\.env"
    echo [WARNING] Please review and update the deploy\.env file with your configuration.
)

REM Check if frontend package.json exists
if not exist "frontend\package.json" (
    echo [ERROR] frontend\package.json not found. Please ensure the frontend is properly set up.
    pause
    exit /b 1
)

REM Check if backend go.mod exists
if not exist "backend\go.mod" (
    echo [ERROR] backend\go.mod not found. Please ensure the backend is properly set up.
    pause
    exit /b 1
)

echo [INFO] Building and starting Docker containers...

REM Stop any existing containers
echo [INFO] Stopping any existing containers...
docker-compose -f deploy\docker-compose.dev.yml down

REM Build and start containers
echo [INFO] Building and starting containers...
docker-compose -f deploy\docker-compose.dev.yml up --build -d

REM Wait for MySQL to be ready
echo [INFO] Waiting for MySQL to be ready...
timeout /t 10 /nobreak >nul

REM Check if all services are running
echo [INFO] Checking service status...
docker-compose -f deploy\docker-compose.dev.yml ps

echo.
echo === Platform is Ready! ===
echo.
echo Access URLs:
echo Frontend: http://localhost:5173
echo Backend API: http://localhost:8080
echo MySQL: localhost:3306
echo.
echo Default Admin Login:
echo Username: admin
echo Password: admin1234
echo.
echo Useful Commands:
echo View logs: docker-compose -f deploy\docker-compose.dev.yml logs -f [service]
echo Stop services: docker-compose -f deploy\docker-compose.dev.yml down
echo Restart services: docker-compose -f deploy\docker-compose.dev.yml restart
echo.
echo [SUCCESS] Setup complete! The platform is now running.

REM Show running containers
echo.
echo [INFO] Running containers:
docker-compose -f deploy\docker-compose.dev.yml ps

pause
