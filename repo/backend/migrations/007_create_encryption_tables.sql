-- Create encryption_keys table for key management
CREATE TABLE IF NOT EXISTS encryption_keys (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    key_id VARCHAR(64) NOT NULL UNIQUE,
    algorithm ENUM('AES-256-GCM', 'ChaCha20-Poly1305') NOT NULL DEFAULT 'AES-256-GCM',
    key_version INT UNSIGNED NOT NULL DEFAULT 1,
    status ENUM('ACTIVE', 'INACTIVE', 'REVOKED') NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP(3) NULL,
    usage_count BIGINT UNSIGNED NOT NULL DEFAULT 0,
    last_used_at TIMESTAMP(3) NULL,
    institution_id BIGINT UNSIGNED NOT NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    INDEX idx_key_id (key_id),
    INDEX idx_institution_id (institution_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create encrypted_data table for storing encrypted sensitive information
CREATE TABLE IF NOT EXISTS encrypted_data (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    data_type ENUM('PII', 'PHI', 'FINANCIAL', 'CONTACT', 'MEDICAL', 'PRESCRIPTION', 'DOCUMENT') NOT NULL,
    entity_id BIGINT UNSIGNED,
    entity_type VARCHAR(100),
    encrypted_value TEXT NOT NULL,
    iv VARCHAR(64),
    key_id BIGINT UNSIGNED NOT NULL,
    algorithm ENUM('AES-256-GCM', 'ChaCha20-Poly1305') NOT NULL,
    checksum VARCHAR(64) NOT NULL COMMENT 'SHA256 of unencrypted data',
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    expires_at TIMESTAMP(3) NULL,
    institution_id BIGINT UNSIGNED NOT NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    INDEX idx_data_type (data_type),
    INDEX idx_entity (entity_type, entity_id),
    INDEX idx_key_id (key_id),
    INDEX idx_created_at (created_at),
    INDEX idx_expires_at (expires_at),
    INDEX idx_institution_id (institution_id),
    FOREIGN KEY (key_id) REFERENCES encryption_keys(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create encryption_operations table for audit trail
CREATE TABLE IF NOT EXISTS encryption_operations (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    operation_type ENUM('ENCRYPT', 'DECRYPT', 'REKEY') NOT NULL,
    key_id BIGINT UNSIGNED NOT NULL,
    data_type ENUM('PII', 'PHI', 'FINANCIAL', 'CONTACT', 'MEDICAL', 'PRESCRIPTION', 'DOCUMENT') NOT NULL,
    entity_id BIGINT UNSIGNED,
    entity_type VARCHAR(100),
    status ENUM('SUCCESS', 'FAILED', 'PARTIAL') NOT NULL DEFAULT 'SUCCESS',
    error_message TEXT,
    duration BIGINT UNSIGNED COMMENT 'Duration in milliseconds',
    processed_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    institution_id BIGINT UNSIGNED NOT NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    INDEX idx_operation_type (operation_type),
    INDEX idx_key_id (key_id),
    INDEX idx_data_type (data_type),
    INDEX idx_entity (entity_type, entity_id),
    INDEX idx_processed_at (processed_at),
    INDEX idx_institution_id (institution_id),
    FOREIGN KEY (key_id) REFERENCES encryption_keys(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
