# Deployment Guide - Pharmaceutical Compliance Platform

## Overview

This guide covers deploying the complete Pharmaceutical Compliance & Talent Operations Platform using Docker. The platform includes:

- **Phase 6**: Compliance Management (clients, suppliers, qualifications, medications)
- **Phase 7**: Case Handling (unique numbering, assignment, processing records)  
- **Phase 8**: File Services (SHA256 deduplication, chunked uploads, quarantine)

## Prerequisites

### Required Software
- **Docker Desktop** (latest version) - Required for container orchestration
- **Git** - For cloning the repository
- **Modern browser** - Chrome/Firefox for accessing the web interface

### System Requirements
- **RAM**: Minimum 8GB (16GB recommended)
- **Storage**: Minimum 20GB free space
- **OS**: Windows 10/11, macOS, or Linux with Docker support

## Quick Start

### 1. Clone Repository
```bash
git clone <repository-url>
cd TASK-20260318-4CF70E/repo
```

### 2. Environment Configuration
```bash
# Copy environment template
cp deploy/.env.example deploy/.env

# Review and update configuration
notepad deploy/.env
```

**Key Environment Variables:**
```env
APP_ENV=development
APP_PORT=8080
SESSION_TTL_HOURS=8

# MySQL Configuration
MYSQL_PORT=3306
MYSQL_DATABASE=pharma_platform
MYSQL_USER=platform_user
MYSQL_PASSWORD=platform_pass
MYSQL_ROOT_PASSWORD=root_pass_change_me

# Admin User Setup
SEED_ADMIN_USERNAME=admin
SEED_ADMIN_PASSWORD=admin1234
SEED_ADMIN_NAME=System Administrator
```

### 3. Start Platform (Docker)

#### Option A: Development Setup (Recommended)
```bash
# Windows
.\scripts\setup-docker.bat

# Linux/macOS
chmod +x scripts/setup-docker.sh
./scripts/setup-docker.sh
```

#### Option B: Production Setup
```bash
cd deploy
docker-compose up --build -d
```

### 4. Access Platform

Once containers are running, access the platform at:

- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:8080
- **MySQL**: localhost:3306

### 5. Default Login
- **Username**: `admin`
- **Password**: `admin1234`

## Architecture Overview

### Container Services

#### Development Environment (`docker-compose.dev.yml`)
- **MySQL 8.4**: Database server with UTF8MB4 support
- **Backend**: Go 1.23 with live code mounting for development
- **Frontend**: Node.js 22 with hot reload for development

#### Production Environment (`docker-compose.yml`)
- **MySQL 8.4**: Database server
- **Backend**: Multi-stage build with embedded frontend
- **Storage volumes**: Persistent data storage

### Data Persistence
- **Database**: `mysql_data` volume for MySQL data
- **Files**: `../storage` directory for file uploads and blobs
- **Logs**: Application logs stored in `storage/logs`

## Features Implemented

### Compliance Management (Phase 6)
- ✅ Client and supplier profile management
- ✅ Qualification document tracking with expiry logic
- ✅ Auto-deactivation for expired qualifications
- ✅ Medication restriction enforcement
- ✅ Prescription record management
- ✅ Purchase ledger with 7-day validation

### Case Handling (Phase 7)
- ✅ Unique case numbering system
- ✅ Duplicate submission blocking (5-minute window)
- ✅ Assignment and status change tracking
- ✅ Processing records and fee management
- ✅ Complete timeline and activity logging
- ✅ Dashboard with statistics and overdue tracking

### File Services (Phase 8)
- ✅ Content-addressable storage with SHA256 deduplication
- ✅ Chunked resumable uploads with progress tracking
- ✅ File whitelist validation and quarantine management
- ✅ Attachment indexing with rich metadata
- ✅ Virus scanning integration
- ✅ Comprehensive statistics and admin tools

## Development Workflow

### Frontend Development
```bash
# Frontend runs on port 5173 with hot reload
cd frontend
npm run dev
```

### Backend Development
```bash
# Backend runs on port 8080 with live reload
cd backend
go run cmd/server/main.go
```

### Database Migrations
```bash
# Run migrations (handled automatically by Docker setup)
docker exec pharma-platform-backend-dev go run cmd/migrate/main.go up
```

### Database Seeding
```bash
# Seed initial data (handled automatically by Docker setup)
docker exec pharma-platform-backend-dev go run cmd/seed/main.go
```

## Testing

### Backend Unit Tests
```bash
# Run all backend tests
docker exec pharma-platform-backend-dev go test ./tests/...

# Run specific module tests
docker exec pharma-platform-backend-dev go test ./tests/compliance_test.go
docker exec pharma-platform-backend-dev go test ./tests/cases_test.go
docker exec pharma-platform-backend-dev go test ./tests/files_test.go
```

### Frontend E2E Tests
```bash
# Run Playwright tests
cd frontend
npm run test:e2e
```

## Monitoring and Logs

### View Logs
```bash
# All services
docker-compose -f deploy/docker-compose.dev.yml logs -f

# Specific service
docker-compose -f deploy/docker-compose.dev.yml logs -f backend
docker-compose -f deploy/docker-compose.dev.yml logs -f frontend
docker-compose -f deploy/docker-compose.dev.yml logs -f mysql
```

### Health Checks
```bash
# Check container status
docker-compose -f deploy/docker-compose.dev.yml ps

# Check backend health
curl http://localhost:8080/health

# Check frontend health
curl http://localhost:5173
```

## Troubleshooting

### Common Issues

#### Docker Connection Issues
```bash
# Restart Docker Desktop
# Check Docker is running
docker --version
docker-compose --version
```

#### Port Conflicts
```bash
# Check if ports are in use
netstat -ano | findstr :8080
netstat -ano | findstr :5173
netstat -ano | findstr :3306

# Change ports in .env file if conflicts exist
```

#### Database Connection Issues
```bash
# Reset MySQL data
docker-compose -f deploy/docker-compose.dev.yml down -v
docker-compose -f deploy/docker-compose.dev.yml up -d mysql

# Check MySQL logs
docker logs pharma-platform-mysql-dev
```

#### Frontend Build Issues
```bash
# Clear node_modules and reinstall
docker exec pharma-platform-frontend-dev rm -rf node_modules
docker-compose -f deploy/docker-compose.dev.yml restart frontend
```

### Performance Optimization

#### Database
```bash
# Optimize MySQL configuration
# Edit deploy/docker-compose.dev.yml MySQL command section
command:
  - --character-set-server=utf8mb4
  - --collation-server=utf8mb4_unicode_ci
  - --innodb-buffer-pool-size=256M
  - --max-connections=200
```

#### File Storage
```bash
# Monitor storage usage
du -sh storage/
df -h

# Clean up old files (implement retention policy)
find storage/uploads -type f -mtime +30 -delete
```

## Security Considerations

### Production Deployment
1. **Change Default Passwords**: Update all passwords in `.env`
2. **Network Security**: Use HTTPS and proper firewall rules
3. **Database Security**: Enable MySQL SSL and restrict access
4. **File Security**: Implement virus scanning and quarantine procedures
5. **Backup Strategy**: Regular database and file backups

### Environment Variables
- Never commit `.env` files to version control
- Use strong passwords and rotate regularly
- Enable MySQL SSL in production
- Configure proper CORS policies

## Backup and Recovery

### Database Backup
```bash
# Create backup
docker exec pharma-platform-mysql-dev mysqldump -u root -p pharma_platform > backup.sql

# Restore backup
docker exec -i pharma-platform-mysql-dev mysql -u root -p pharma_platform < backup.sql
```

### File Backup
```bash
# Backup storage directory
tar -czf storage-backup-$(date +%Y%m%d).tar.gz storage/

# Restore storage
tar -xzf storage-backup-YYYYMMDD.tar.gz
```

## Scaling and Load Balancing

### Horizontal Scaling
```bash
# Scale backend services
docker-compose -f deploy/docker-compose.yml up --scale backend=3
```

### Load Balancer Configuration
- Use nginx or cloud load balancer
- Configure health checks
- Implement session affinity if needed

## Support and Maintenance

### Regular Maintenance Tasks
1. **Database**: Optimize tables, update statistics
2. **Files**: Clean up temporary files, verify backups
3. **Logs**: Rotate and archive old logs
4. **Security**: Update dependencies, scan for vulnerabilities

### Monitoring Setup
- Application metrics: Implement health endpoints
- Database metrics: MySQL performance monitoring
- File system: Storage usage and performance
- Container monitoring: Docker stats and alerts

## API Documentation

### Backend Endpoints
- **Compliance**: `/api/compliance/*`
- **Cases**: `/api/cases/*`
- **Files**: `/api/files/*`
- **Auth**: `/api/auth/*`

### Authentication
- JWT-based authentication with 8-hour session TTL
- Role-based access control (RBAC)
- Multi-tenant isolation via institution_id

---

## Conclusion

This deployment guide provides a complete setup for the Pharmaceutical Compliance & Talent Operations Platform. The Docker-based deployment ensures consistency across environments and simplifies the setup process.

For additional support or questions, refer to the project documentation or create an issue in the repository.
