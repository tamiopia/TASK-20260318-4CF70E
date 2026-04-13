#!/bin/bash

# Docker Setup Script for Pharma Compliance Platform
# This script sets up the Docker environment and runs the complete platform

set -e

echo "=== Pharma Compliance Platform Docker Setup ==="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    print_error "Docker is not installed. Please install Docker first."
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    print_error "Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# Check if we're in the right directory
if [ ! -f "deploy/docker-compose.dev.yml" ]; then
    print_error "Please run this script from the repo directory."
    exit 1
fi

# Create necessary directories
print_status "Creating necessary directories..."
mkdir -p storage/uploads
mkdir -p storage/temp
mkdir -p storage/blobs
mkdir -p storage/logs
mkdir -p storage/backups
mkdir -p mysql_data

# Set proper permissions
chmod 755 storage
chmod 755 storage/uploads
chmod 755 storage/temp
chmod 755 storage/blobs
chmod 755 storage/logs
chmod 755 storage/backups

# Copy environment file if it doesn't exist
if [ ! -f "deploy/.env" ]; then
    print_status "Creating environment file from template..."
    cp deploy/.env.example deploy/.env
    print_warning "Please review and update the deploy/.env file with your configuration."
fi

# Check if frontend package.json exists
if [ ! -f "frontend/package.json" ]; then
    print_error "frontend/package.json not found. Please ensure the frontend is properly set up."
    exit 1
fi

# Check if backend go.mod exists
if [ ! -f "backend/go.mod" ]; then
    print_error "backend/go.mod not found. Please ensure the backend is properly set up."
    exit 1
fi

print_status "Building and starting Docker containers..."

# Stop any existing containers
print_status "Stopping any existing containers..."
docker-compose -f deploy/docker-compose.dev.yml down

# Build and start containers
print_status "Building and starting containers..."
docker-compose -f deploy/docker-compose.dev.yml up --build -d

# Wait for MySQL to be ready
print_status "Waiting for MySQL to be ready..."
sleep 10

# Check if MySQL is ready
print_status "Checking MySQL connection..."
for i in {1..30}; do
    if docker exec pharma-platform-mysql-dev mysqladmin ping -h localhost -u root -p${MYSQL_ROOT_PASSWORD:-root_pass_change_me} --silent; then
        print_success "MySQL is ready!"
        break
    fi
    if [ $i -eq 30 ]; then
        print_error "MySQL failed to start. Please check the logs."
        docker-compose -f deploy/docker-compose.dev.yml logs mysql
        exit 1
    fi
    echo "Waiting for MySQL... ($i/30)"
    sleep 2
done

# Run database migrations
print_status "Running database migrations..."
docker exec pharma-platform-backend-dev sh -c "cd /app && go run cmd/migrate/main.go up"

# Seed initial data
print_status "Seeding initial data..."
docker exec pharma-platform-backend-dev sh -c "cd /app && go run cmd/seed/main.go"

# Check if all services are running
print_status "Checking service status..."
docker-compose -f deploy/docker-compose.dev.yml ps

# Display access information
echo ""
print_success "=== Platform is Ready! ==="
echo ""
echo "Access URLs:"
echo "Frontend: http://localhost:5173"
echo "Backend API: http://localhost:8080"
echo "MySQL: localhost:3306"
echo ""
echo "Default Admin Login:"
echo "Username: admin"
echo "Password: admin1234"
echo ""
echo "Useful Commands:"
echo "View logs: docker-compose -f deploy/docker-compose.dev.yml logs -f [service]"
echo "Stop services: docker-compose -f deploy/docker-compose.dev.yml down"
echo "Restart services: docker-compose -f deploy/docker-compose.dev.yml restart"
echo ""
print_success "Setup complete! The platform is now running."

# Show running containers
echo ""
print_status "Running containers:"
docker-compose -f deploy/docker-compose.dev.yml ps
