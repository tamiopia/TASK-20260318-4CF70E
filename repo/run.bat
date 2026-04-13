@echo off
echo === Pharma Compliance Platform - One Command Start ===

REM Check if Docker is running
docker version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Docker is not running. Please start Docker Desktop first.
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
docker-compose down 2>nul

REM Build and start all services
echo [INFO] Building and starting platform...
docker-compose up --build -d

REM Wait for services to be ready
echo [INFO] Waiting for services to start...
timeout /t 30 /nobreak >nul

REM Check service status
echo.
echo [INFO] Checking service status...
docker-compose ps

echo.
echo === Platform Started Successfully! ===
echo.
echo Access URLs:
echo Frontend: http://localhost:5173
echo Backend API: http://localhost:8080
echo MySQL: localhost:3306
echo.
echo Default Login:
echo Username: admin
echo Password: admin1234
echo.
echo Useful Commands:
echo View logs: docker-compose logs -f [service-name]
echo Stop all: docker-compose down
echo Restart: docker-compose restart
echo.
echo [SUCCESS] Platform is now running!

pause
