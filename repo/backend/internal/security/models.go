package security

import (
	"time"
)

// SecurityTestType represents different types of security tests
type SecurityTestType string

const (
	TestTypeAuthentication SecurityTestType = "AUTHENTICATION"
	TestTypeAuthorization  SecurityTestType = "AUTHORIZATION"
	TestTypeSession        SecurityTestType = "SESSION"
	TestTypeInput         SecurityTestType = "INPUT"
	TestTypeOutput        SecurityTestType = "OUTPUT"
	TestTypeXSS           SecurityTestType = "XSS"
	TestTypeCSRF          SecurityTestType = "CSRF"
	TestTypeSQLInjection  SecurityTestType = "SQL_INJECTION"
	TestTypeAccessControl  SecurityTestType = "ACCESS_CONTROL"
	TestTypeDataLeakage  SecurityTestType = "DATA_LEAKAGE"
	TestTypeEncryption    SecurityTestType = "ENCRYPTION"
	TestTypeRateLimit    SecurityTestType = "RATE_LIMITING"
	TestTypeDenialOfService SecurityTestType = "DENIAL_OF_SERVICE"
)

// SecurityTestStatus represents the status of security tests
type SecurityTestStatus string

const (
	TestStatusPending   SecurityTestStatus = "PENDING"
	TestStatusRunning   SecurityTestStatus = "RUNNING"
	TestStatusPassed    SecurityTestStatus = "PASSED"
	TestStatusFailed    SecurityTestStatus = "FAILED"
	TestStatusError     SecurityTestStatus = "ERROR"
	TestStatusSkipped   SecurityTestStatus = "SKIPPED"
)

// SecurityTest represents a security test definition
type SecurityTest struct {
	ID              uint64      `json:"id" db:"id"`
	Name            string      `json:"name" db:"name"`
	Type            SecurityTestType `json:"type" db:"type"`
	Description     string      `json:"description" db:"description"`
	Endpoint       string      `json:"endpoint" db:"endpoint"`
	Method         string      `json:"method" db:"method"`
	ExpectedResult string      `json:"expected_result" db:"expected_result"`
	Severity       string      `json:"severity" db:"severity"` // LOW, MEDIUM, HIGH, CRITICAL
	Category       string      `json:"category" db:"category"` // FUNCTIONAL, SECURITY, COMPLIANCE
	Enabled        bool        `json:"enabled" db:"enabled"`
	Schedule       string      `json:"schedule" db:"schedule"` // MANUAL, DAILY, WEEKLY, MONTHLY
	LastRunAt      *time.Time  `json:"last_run_at" db:"last_run_at"`
	NextRunAt      *time.Time  `json:"next_run_at" db:"next_run_at"`
	CreatedAt       time.Time   `json:"created_at" db:"created_at"`
	CreatedBy       uint64      `json:"created_by" db:"created_by"`
}

// SecurityTestResult represents the result of a security test
type SecurityTestResult struct {
	ID              uint64      `json:"id" db:"id"`
	TestID          uint64      `json:"test_id" db:"test_id"`
	Status          SecurityTestStatus `json:"status" db:"status"`
	ActualResult    string      `json:"actual_result" db:"actual_result"`
	ExpectedResult  string      `json:"expected_result" db:"expected_result"`
	ErrorMessage    *string     `json:"error_message" db:"error_message"`
	ResponseTime    int64       `json:"response_time" db:"response_time"` // in milliseconds
	ExecutionTime   int64       `json:"execution_time" db:"execution_time"` // in milliseconds
	Vulnerabilities  []Vulnerability `json:"vulnerabilities" db:"vulnerabilities"`
	Score          int         `json:"score" db:"score"` // 0-100
	RiskLevel      string      `json:"risk_level" db:"risk_level"` // LOW, MEDIUM, HIGH, CRITICAL
	TestedBy       uint64      `json:"tested_by" db:"tested_by"`
	TestedAt       time.Time   `json:"tested_at" db:"tested_at"`
}

// Vulnerability represents a security vulnerability
type Vulnerability struct {
	ID          uint64 `json:"id" db:"id"`
	TestResultID uint64 `json:"test_result_id" db:"test_result_id"`
	Type        string `json:"type" db:"type"` // OWASP, CVE, CUSTOM
	Severity    string `json:"severity" db:"severity"` // LOW, MEDIUM, HIGH, CRITICAL
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
	URL         string `json:"url" db:"url"`
	CVSScore    *string `json:"cvss_score" db:"cvss_score"`
	CWEID       *string `json:"cwe_id" db:"cwe_id"`
	Remediation string `json:"remediation" db:"remediation"`
	AffectedFiles []string `json:"affected_files" db:"affected_files"`
	DiscoveredAt time.Time `json:"discovered_at" db:"discovered_at"`
}

// SecurityTestSuite represents a collection of related security tests
type SecurityTestSuite struct {
	ID          uint64      `json:"id" db:"id"`
	Name        string      `json:"name" db:"name"`
	Description string      `json:"description" db:"description"`
	Category    string      `json:"category" db:"category"`
	Tests       []SecurityTest `json:"tests" db:"tests"`
	Enabled     bool        `json:"enabled" db:"enabled"`
	Schedule    string      `json:"schedule" db:"schedule"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	CreatedBy   uint64      `json:"created_by" db:"created_by"`
}

// SecurityScan represents a comprehensive security scan
type SecurityScan struct {
	ID          uint64      `json:"id" db:"id"`
	SuiteID     uint64      `json:"suite_id" db:"suite_id"`
	Status      SecurityTestStatus `json:"status" db:"status"`
	StartedAt   time.Time   `json:"started_at" db:"started_at"`
	CompletedAt *time.Time `json:"completed_at" db:"completed_at"`
	TestCount   int        `json:"test_count" db:"test_count"`
	PassedCount int        `json:"passed_count" db:"passed_count"`
	FailedCount int        `json:"failed_count" db:"failed_count"`
	Score       int         `json:"score" db:"score"` // 0-100
	RiskLevel   string      `json:"risk_level" db:"risk_level"` // LOW, MEDIUM, HIGH, CRITICAL
	ScannedBy   uint64      `json:"scanned_by" db:"scanned_by"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
}

// SecurityTestFilter represents filtering options for security tests
type SecurityTestFilter struct {
	TestType    *SecurityTestType `json:"test_type"`
	Status      *SecurityTestStatus `json:"status"`
	Severity    *string           `json:"severity"`
	Category    *string           `json:"category"`
	Enabled     *bool             `json:"enabled"`
	Schedule    *string           `json:"schedule"`
	StartDate   *time.Time        `json:"start_date"`
	EndDate     *time.Time        `json:"end_date"`
	TestedBy    *uint64           `json:"tested_by"`
	Limit       *int              `json:"limit"`
	Offset      *int              `json:"offset"`
}
