-- Create security_tests table for security test definitions
CREATE TABLE IF NOT EXISTS security_tests (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    type ENUM(
        'AUTHENTICATION', 'AUTHORIZATION', 'SESSION', 'INPUT', 'OUTPUT', 'XSS', 'CSRF',
        'SQL_INJECTION', 'ACCESS_CONTROL', 'DATA_LEAKAGE', 'ENCRYPTION',
        'RATE_LIMITING', 'DENIAL_OF_SERVICE'
    ) NOT NULL,
    description TEXT NOT NULL,
    endpoint VARCHAR(500),
    method VARCHAR(10),
    expected_result TEXT NOT NULL,
    severity ENUM('LOW', 'MEDIUM', 'HIGH', 'CRITICAL') NOT NULL DEFAULT 'MEDIUM',
    category ENUM('FUNCTIONAL', 'SECURITY', 'COMPLIANCE') NOT NULL DEFAULT 'SECURITY',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    schedule ENUM('MANUAL', 'DAILY', 'WEEKLY', 'MONTHLY') NOT NULL DEFAULT 'MANUAL',
    last_run_at TIMESTAMP(3) NULL,
    next_run_at TIMESTAMP(3) NULL,
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    INDEX idx_type (type),
    INDEX idx_enabled (enabled),
    INDEX idx_schedule (schedule),
    INDEX idx_last_run_at (last_run_at),
    INDEX idx_next_run_at (next_run_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create security_test_results table for test execution results
CREATE TABLE IF NOT EXISTS security_test_results (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    test_id BIGINT UNSIGNED NOT NULL,
    status ENUM('PENDING', 'RUNNING', 'PASSED', 'FAILED', 'ERROR', 'SKIPPED') NOT NULL DEFAULT 'PENDING',
    actual_result TEXT,
    expected_result TEXT NOT NULL,
    error_message TEXT,
    response_time BIGINT UNSIGNED COMMENT 'Response time in milliseconds',
    execution_time BIGINT UNSIGNED COMMENT 'Execution time in milliseconds',
    vulnerabilities JSON COMMENT 'Array of vulnerability objects',
    score INT UNSIGNED COMMENT 'Security score 0-100',
    risk_level ENUM('LOW', 'MEDIUM', 'HIGH', 'CRITICAL') NOT NULL DEFAULT 'LOW',
    tested_by BIGINT UNSIGNED NOT NULL,
    tested_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_test_id (test_id),
    INDEX idx_status (status),
    INDEX idx_risk_level (risk_level),
    INDEX idx_score (score),
    INDEX idx_tested_at (tested_at),
    FOREIGN KEY (test_id) REFERENCES security_tests(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create security_vulnerabilities table for discovered vulnerabilities
CREATE TABLE IF NOT EXISTS security_vulnerabilities (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    test_result_id BIGINT UNSIGNED NOT NULL,
    type ENUM('OWASP', 'CVE', 'CUSTOM') NOT NULL DEFAULT 'CUSTOM',
    severity ENUM('LOW', 'MEDIUM', 'HIGH', 'CRITICAL') NOT NULL DEFAULT 'MEDIUM',
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    url VARCHAR(1000),
    cvss_score VARCHAR(20) COMMENT 'CVSS score if available',
    cwe_id VARCHAR(20) COMMENT 'CWE identifier',
    remediation TEXT NOT NULL,
    affected_files JSON COMMENT 'Array of affected file paths',
    discovered_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_test_result_id (test_result_id),
    INDEX idx_type (type),
    INDEX idx_severity (severity),
    INDEX idx_cwe_id (cwe_id),
    FOREIGN KEY (test_result_id) REFERENCES security_test_results(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create security_test_suites table for test suite management
CREATE TABLE IF NOT EXISTS security_test_suites (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    category ENUM('FUNCTIONAL', 'SECURITY', 'COMPLIANCE') NOT NULL DEFAULT 'SECURITY',
    tests JSON COMMENT 'Array of test IDs',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    schedule ENUM('MANUAL', 'DAILY', 'WEEKLY', 'MONTHLY') NOT NULL DEFAULT 'MANUAL',
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    INDEX idx_category (category),
    INDEX idx_enabled (enabled),
    INDEX idx_schedule (schedule)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create security_scans table for comprehensive scan tracking
CREATE TABLE IF NOT EXISTS security_scans (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    suite_id BIGINT UNSIGNED NOT NULL,
    status ENUM('PENDING', 'RUNNING', 'PASSED', 'FAILED', 'ERROR') NOT NULL DEFAULT 'PENDING',
    started_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP(3) NULL,
    test_count INT UNSIGNED NOT NULL DEFAULT 0,
    passed_count INT UNSIGNED NOT NULL DEFAULT 0,
    failed_count INT UNSIGNED NOT NULL DEFAULT 0,
    score INT UNSIGNED COMMENT 'Overall security score 0-100',
    risk_level ENUM('LOW', 'MEDIUM', 'HIGH', 'CRITICAL') NOT NULL DEFAULT 'LOW',
    scanned_by BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_suite_id (suite_id),
    INDEX idx_status (status),
    INDEX idx_risk_level (risk_level),
    INDEX idx_score (score),
    INDEX idx_started_at (started_at),
    FOREIGN KEY (suite_id) REFERENCES security_test_suites(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
