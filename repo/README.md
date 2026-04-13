# Pharmaceutical Compliance & Talent Operations Platform

A production-ready compliance and talent management platform with enterprise-grade security, intelligent matching, and comprehensive regulatory enforcement.

## Quick Start - One Command

### Prerequisites
1. **Start Docker Desktop** - This is required first!
2. Clone this repository

### Single Command to Run Everything
```bash
# After starting Docker Desktop, run this single command:
.\run.bat
```

That's it! The platform will:
- Build and start MySQL database
- Build and start Go backend with migrations
- Build and start Vue.js frontend
- Seed initial data
- Run all services with health checks

### Access Platform
Once running, access at:
- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:8080
- **Database**: localhost:3306

**Default Login**: `admin` / `admin1234`

## Testing & Quality Assurance

### Complete Testing Suite
- Backend unit tests for all modules
- Frontend Playwright E2E tests
- Security testing with vulnerability assessment
- Test data and utilities

## Security & Compliance Enhancements

### Enterprise-Grade Security
- **Audit Logging**: Comprehensive audit trail with correlation IDs for regulatory compliance
- **Data Encryption**: AES-256-GCM encryption for all sensitive fields with key management
- **Object-Level Authorization**: Fine-grained access control (READ, WRITE, DELETE, ADMIN, OWNER)
- **Security Testing**: Automated vulnerability assessment with OWASP/CVE/CWE tracking
- **Input Validation**: Comprehensive validation middleware with SQL injection and XSS protection
- **Error Sanitization**: Secure error handling preventing information disclosure

### Business Logic Intelligence
- **Intelligent Candidate Matching**: Multi-factor scoring (skills, experience, qualifications, location, salary, culture)
- **7-Day Medication Validation**: Regulatory enforcement preventing duplicate purchases
- **Comprehensive Validation**: Prescription requirements, controlled substances, drug interactions
- **Smart Recommendations**: Explainable AI matching with confidence scores

## 🛠 Architecture

### Backend (Go 1.23)
- **Framework**: Gin web framework
- **Database**: MySQL 8.4 with UTF8MB4
- **Authentication**: JWT with 8-hour session TTL
- **File Storage**: Content-addressable with SHA256 deduplication
- **Multi-tenant**: Institution-based isolation

### Frontend (Vue.js 3)
- **UI Framework**: Vue 3 with Composition API
- **Build Tool**: Vite
- **Styling**: Modern CSS with responsive design
- **Testing**: Playwright for E2E tests

### Database (MySQL 8.4)
- **Character Set**: UTF8MB4 for full Unicode support
- **Migrations**: 8 migration files for all phases
- **Seed Data**: Initial institutions, departments, users, and file whitelist

## 📁 Project Structure

```
repo/
├── backend/                 # Go backend application
│   ├── cmd/              # CLI commands (migrate, seed, server)
│   ├── internal/           # Internal packages
│   │   ├── compliance/    # Phase 6: Compliance management
│   │   ├── cases/         # Phase 7: Case handling
│   │   ├── files/         # Phase 8: File services
│   │   └── ...           # Other modules (auth, db, etc.)
│   ├── migrations/         # Database migrations (8 files)
│   └── tests/            # Unit tests for all modules
├── frontend/              # Vue.js frontend
│   ├── src/              # Source code
│   │   └── modules/      # Feature modules
│   │       ├── compliance/ # Phase 6 UI
│   │       ├── cases/      # Phase 7 UI
│   │       └── files/      # Phase 8 UI
│   └── tests/e2e/        # Playwright tests
├── deploy/                # Docker configuration
├── scripts/               # Setup and utility scripts
├── storage/               # File storage (created by Docker)
└── run.bat               # Single command to start everything
```

## 🔧 Development

### Environment Configuration
Copy `deploy/.env.example` to `deploy/.env` and configure:

```env
APP_ENV=development
APP_PORT=8080
SESSION_TTL_HOURS=8

# Database
MYSQL_PORT=3306
MYSQL_DATABASE=pharma_platform
MYSQL_USER=platform_user
MYSQL_PASSWORD=platform_pass
MYSQL_ROOT_PASSWORD=root_pass_change_me

# Admin User
SEED_ADMIN_USERNAME=admin
SEED_ADMIN_PASSWORD=admin1234
SEED_ADMIN_NAME=System Administrator
```

### Individual Service Commands
```bash
# Start specific services
docker-compose up mysql      # Database only
docker-compose up backend     # Backend with live reload
docker-compose up frontend    # Frontend with hot reload

# View logs
docker-compose logs -f backend
docker-compose logs -f frontend
docker-compose logs -f mysql

# Stop services
docker-compose down
```

## 🧪 Testing

### Backend Unit Tests
```bash
docker exec pharma-platform-backend go test ./tests/...
```

### Frontend E2E Tests
```bash
cd frontend
npm run test:e2e
```

## 🔒 Security Features

- **Multi-tenant Isolation**: Institution-based data separation
- **Role-Based Access**: RBAC with granular permissions
- **JWT Authentication**: Secure session management
- **File Security**: Virus scanning and quarantine
- **Audit Trail**: Complete activity logging
- **Data Encryption**: Sensitive data protection

## Features Implemented

### Core Business Modules
- **Client Management**: Complete client profiles with contact information, status tracking, and relationship management
- **Supplier Management**: Supplier profiles with qualification tracking, license validation, and compliance monitoring
- **Qualification Tracking**: Document management with automatic expiry detection, renewal reminders, and compliance reporting
- **Case Management**: End-to-end case handling with unique numbering, duplicate prevention, assignment workflows, and comprehensive audit trails
- **File Management**: Secure file storage with SHA256 deduplication, virus scanning, quarantine management, and rich metadata indexing

### Enterprise Security
- **Comprehensive Audit Logging**: Complete activity tracking with correlation IDs, user activity monitoring, and regulatory compliance reporting
- **Data Encryption**: AES-256-GCM encryption for all sensitive fields with automatic key rotation, secure key management, and audit trails
- **Object-Level Authorization**: Fine-grained access control with resource-specific permissions (READ, WRITE, DELETE, ADMIN, OWNER)
- **Security Testing Framework**: Automated vulnerability assessment with OWASP/CVE/CWE tracking, penetration testing, and continuous security monitoring
- **Input Validation**: Comprehensive validation middleware with SQL injection protection, XSS prevention, and data sanitization
- **Error Sanitization**: Secure error handling preventing information disclosure while maintaining usability

### Intelligence & Automation
- **Intelligent Candidate Matching**: Multi-factor scoring algorithm analyzing skills, experience, qualifications, location, salary expectations, and cultural fit
- **7-Day Medication Validation**: Regulatory enforcement preventing duplicate purchases, prescription validation, controlled substance monitoring, and violation tracking
- **Smart Recommendations**: AI-powered candidate recommendations with confidence scores, explainable factors, and continuous learning
- **Automated Compliance**: Qualification expiry monitoring, automatic deactivation, compliance reporting, and regulatory enforcement

### Multi-Tenant Architecture
- **Institution-Based Isolation**: Complete data separation between organizations with tenant-specific configurations
- **Role-Based Access Control**: Granular permissions with role inheritance, department isolation, and scope enforcement
- **Audit Trail per Tenant**: Separate audit logs, compliance reporting, and data retention policies per institution
- **Tenant Configuration**: Customizable business rules, validation parameters, and security settings per organization

## Documentation

- **Deployment Guide**: `DEPLOYMENT.md`
- **API Documentation**: Built-in Swagger endpoints
- **Architecture**: Complete project documentation

---

**🎉 Ready to use! Just start Docker Desktop and run `.\run.bat`**

## Available Mock Operations (Phase 0-4 Checkpoints)
- **RBAC Matrix Testing:** Utilize the `System Administrator` account to browse into `/admin` and edit User role limits. Log out and switch to heavily scoped "Regional Specialists" isolated to specific Teams constraints.
- **Bulk Resume Upload:** Click into `Recruitment` and test the Chunked Dropzone Pipeline; it rips local PDF plaintexts natively into JSON Staging interfaces parsing heuristic data securely without external APIs.

## Testing

### Backend unit tests (Phase 1-5)
```bash
cd repo/backend
go test ./...
```

### Backend Phase 1-5 critical coverage gate (Docker)
```bash
docker run --rm \
  -v "c:\Users\yoni\Documents\eagle point\TASK-20260318-4CF70E\repo\backend:/app" \
  -w /app \
  golang:1.23 \
  sh ./scripts/coverage_gate_phase1_5.sh
```

### Frontend Playwright tests
```bash
cd repo/frontend
npm install
npx playwright install chromium
npm run test:e2e
```
