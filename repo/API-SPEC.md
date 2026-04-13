# API Specification - Pharmaceutical Compliance Platform

## Overview
Production-ready REST API for pharmaceutical compliance and talent operations with enterprise-grade security, intelligent matching, and comprehensive regulatory enforcement.

## Authentication
All endpoints (except `/api/auth/login`) require JWT authentication via `Authorization: Bearer <token>` header.

## Core Business Logic APIs

### Compliance Management (`/api/compliance/*`)
#### Clients
- `GET /api/compliance/clients` - List clients with pagination
- `POST /api/compliance/clients` - Create new client
- `GET /api/compliance/clients/:id` - Get client details
- `PUT /api/compliance/clients/:id` - Update client
- `DELETE /api/compliance/clients/:id` - Delete client

#### Suppliers
- `GET /api/compliance/suppliers` - List suppliers with pagination
- `POST /api/compliance/suppliers` - Create new supplier
- `GET /api/compliance/suppliers/:id` - Get supplier details
- `PUT /api/compliance/suppliers/:id` - Update supplier
- `DELETE /api/compliance/suppliers/:id` - Delete supplier

#### Qualifications
- `GET /api/compliance/qualifications` - List qualifications with expiry tracking
- `POST /api/compliance/qualifications` - Create qualification
- `GET /api/compliance/qualifications/:id` - Get qualification details
- `PUT /api/compliance/qualifications/:id` - Update qualification
- `DELETE /api/compliance/qualifications/:id` - Delete qualification

#### Medications
- `GET /api/compliance/medications` - List medications with restrictions
- `POST /api/compliance/medications` - Create medication
- `GET /api/compliance/medications/:id` - Get medication details
- `PUT /api/compliance/medications/:id` - Update medication

#### Prescriptions
- `GET /api/compliance/prescriptions` - List prescriptions
- `POST /api/compliance/prescriptions` - Create prescription
- `GET /api/compliance/prescriptions/:id` - Get prescription details
- `PUT /api/compliance/prescriptions/:id` - Update prescription

### Case Handling (`/api/cases/*`)
- `GET /api/cases` - List cases with pagination and filters
- `POST /api/cases` - Create new case (with duplicate blocking)
- `GET /api/cases/:id` - Get case details
- `PUT /api/cases/:id` - Update case
- `DELETE /api/cases/:id` - Delete case
- `POST /api/cases/:id/assign` - Assign case to user
- `PUT /api/cases/:id/status` - Update case status
- `GET /api/cases/:id/timeline` - Get case timeline
- `GET /api/cases/dashboard` - Get case statistics

### File Services (`/api/files/*`)
- `GET /api/files` - Browse files with pagination and search
- `POST /api/files/upload` - Upload file (chunked, resumable)
- `GET /api/files/:id` - Get file metadata
- `GET /api/files/:id/download` - Download file
- `DELETE /api/files/:id` - Delete file
- `GET /api/files/quarantine` - List quarantined files
- `POST /api/files/:id/release` - Release file from quarantine
- `GET /api/files/statistics` - Get file statistics

### Authentication (`/api/auth/*`)
- `POST /api/auth/login` - User login
- `POST /api/auth/logout` - User logout
- `GET /api/auth/me` - Get current user info
- `PUT /api/auth/password` - Change password

## Security & Compliance APIs

### Audit Logging (`/api/audit/*`)
- `GET /api/audit/logs` - Get audit logs with filtering
- `GET /api/audit/reports` - Generate audit reports
- `GET /api/audit/users/:id/activity` - Get user activity
- `GET /api/audit/entities/:id/history` - Get entity history
- `GET /api/audit/export` - Export audit logs (CSV)
- `GET /api/audit/search` - Search audit logs

### Data Encryption (`/api/encryption/*`)
- `POST /api/encryption/keys` - Create new encryption key
- `GET /api/encryption/keys` - List encryption keys
- `GET /api/encryption/keys/:id` - Get key details
- `PUT /api/encryption/keys/:id` - Update key
- `POST /api/encryption/keys/:id/rotate` - Rotate encryption key
- `POST /api/encryption/keys/:id/revoke` - Revoke encryption key
- `GET /api/encryption/keys/active` - Get active key
- `POST /api/encryption/encrypt` - Encrypt sensitive data
- `POST /api/encryption/decrypt` - Decrypt sensitive data
- `GET /api/encryption/operations` - Get encryption audit log
- `GET /api/encryption/config` - Get encryption configuration

### Object-Level Authorization (`/api/authz/*`)
- `POST /api/authz/permissions` - Grant object permission
- `GET /api/authz/permissions` - List user permissions
- `GET /api/authz/permissions/:id` - Get permission details
- `DELETE /api/authz/permissions/:id` - Revoke permission
- `POST /api/authz/requests` - Request access
- `GET /api/authz/requests` - List access requests
- `PUT /api/authz/requests/:id` - Update access request
- `GET /api/authz/policies` - List access policies
- `POST /api/authz/policies` - Create access policy
- `GET /api/authz/logs` - Get access logs

### Security Testing (`/api/security/*`)
- `GET /api/security/tests` - List security tests
- `POST /api/security/tests` - Create security test
- `GET /api/security/tests/:id` - Get test details
- `PUT /api/security/tests/:id` - Update security test
- `POST /api/security/tests/:id/run` - Execute security test
- `GET /api/security/suites` - List test suites
- `POST /api/security/suites` - Create test suite
- `POST /api/security/suites/:id/run` - Execute test suite
- `GET /api/security/results` - Get test results
- `GET /api/security/scan` - Run comprehensive security scan
- `GET /api/security/config` - Get security configuration

## Intelligence & Validation APIs

### Intelligent Matching (`/api/matching/*`)
- `GET /api/matching/positions/:id/matches` - Get matches for position
- `GET /api/matching/candidates/:id/matches` - Get matches for candidate
- `POST /api/matching/positions/:id/match` - Match position to candidates
- `POST /api/matching/candidates/:id/match` - Match candidate to positions
- `GET /api/matching/matches/:id` - Get match details
- `PUT /api/matching/matches/:id/status` - Update match status
- `POST /api/matching/matches/:id/shortlist` - Shortlist match
- `POST /api/matching/matches/:id/reject` - Reject match
- `GET /api/matching/analytics` - Get matching analytics
- `GET /api/matching/config` - Get matching configuration

### Medication Validation (`/api/validation/*`)
- `POST /api/validation/purchase` - Validate medication purchase
- `GET /api/validation/purchase/:id` - Get purchase validation
- `GET /api/validation/client/:id/report` - Get client validation report
- `GET /api/validation/rules` - List validation rules
- `POST /api/validation/rules` - Create validation rule
- `PUT /api/validation/rules/:id` - Update validation rule
- `GET /api/validation/violations` - Get validation violations
- `GET /api/validation/config` - Get validation configuration
- `PUT /api/validation/config` - Update validation configuration

## Data Models

### Client
```json
{
  "id": 1,
  "name": "Pharma Corp",
  "email": "contact@pharma.com",
  "phone": "+1234567890",
  "address": "123 Medical St, City, State",
  "contact_person": "John Doe",
  "contact_phone": "+1234567890",
  "contact_email": "john@pharma.com",
  "status": "ACTIVE",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Case
```json
{
  "id": 1,
  "case_number": "CASE-2024-001",
  "title": "Compliance Review",
  "description": "Annual compliance review",
  "client_id": 1,
  "status": "OPEN",
  "priority": "HIGH",
  "assigned_to": 1,
  "due_date": "2024-01-31T00:00:00Z",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Match Score
```json
{
  "overall_score": 85.5,
  "skill_score": 90.0,
  "experience_score": 80.0,
  "qualification_score": 85.0,
  "location_score": 75.0,
  "salary_score": 80.0,
  "culture_score": 85.0,
  "availability_score": 90.0,
  "confidence": 0.85
}
```

### Validation Result
```json
{
  "id": 1,
  "status": "PASSED",
  "message": "All validation checks passed",
  "details": {
    "rule_name": "Medication Purchase Validation",
    "rule_type": "MEDICATION_PURCHASE",
    "confidence": 1.0,
    "warnings": [],
    "recommendations": []
  },
  "validated_at": "2024-01-01T00:00:00Z"
}
```

## Error Responses

All endpoints return consistent error format:
```json
{
  "error": "Error description",
  "errors": ["Detailed error messages"],
  "code": "ERROR_CODE",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Pagination

List endpoints support pagination:
```json
{
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 50,
    "total": 150,
    "pages": 3
  }
}
```

## Security Features

- **JWT Authentication**: 8-hour session TTL
- **Object-Level Authorization**: Fine-grained permissions per resource
- **Input Validation**: Comprehensive validation with sanitization
- **Audit Logging**: Complete activity tracking
- **Data Encryption**: AES-256-GCM for sensitive data
- **Rate Limiting**: API endpoint protection

## Compliance Features

- **7-Day Purchase Validation**: Prevents duplicate medication purchases
- **Prescription Requirements**: Enforces prescription validation
- **Qualification Tracking**: Expiry monitoring and auto-deactivation
- **Audit Trail**: Complete regulatory compliance logging

## Intelligence Features

- **Multi-Factor Matching**: Skills, experience, qualifications, location, salary, culture
- **Scoring Algorithm**: 0-100 confidence scores with explainable factors
- **Smart Recommendations**: AI-powered candidate recommendations
- **Analytics Dashboard**: Comprehensive matching statistics

## Testing

### Security Test Coverage
- Authentication bypass attempts
- Authorization escalation tests
- SQL injection protection
- XSS prevention
- CSRF protection
- Input validation bypass
- Data isolation verification

### Business Logic Test Coverage
- Intelligent matching accuracy
- Medication validation enforcement
- Qualification expiry handling
- Case duplicate prevention
- File security validation

## Rate Limits

- **Authentication**: 5 requests per minute
- **File Upload**: 10 requests per minute
- **General API**: 100 requests per minute
- **Security Tests**: 20 requests per minute

## Data Types

- **IDs**: Unsigned 64-bit integers
- **Timestamps**: ISO 8601 format (UTC)
- **Currency**: Decimal with 2 places
- **File Sizes**: Bytes
- **Scores**: Float (0-100)
- **Status**: Enum values (ACTIVE, INACTIVE, PENDING, etc.)

## Multi-Tenant Support

All resources are scoped by `institution_id` for data isolation:
- Automatic tenant filtering
- Cross-tenant access prevention
- Tenant-specific audit logs
- Institution-based user management
