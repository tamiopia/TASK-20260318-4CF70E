-- Create object_permissions table for object-level permissions
CREATE TABLE IF NOT EXISTS object_permissions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    resource_type ENUM('CLIENT', 'SUPPLIER', 'CASE', 'FILE', 'USER', 'INSTITUTION', 'DEPARTMENT', 'TEAM') NOT NULL,
    resource_id BIGINT UNSIGNED NOT NULL,
    permission ENUM('READ', 'WRITE', 'DELETE', 'SHARE', 'ADMIN') NOT NULL,
    access_level ENUM('NONE', 'READ', 'WRITE', 'DELETE', 'ADMIN', 'OWNER') NOT NULL DEFAULT 'READ',
    institution_id BIGINT UNSIGNED NOT NULL,
    granted_by BIGINT UNSIGNED NOT NULL,
    granted_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP(3) NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_resource (resource_type, resource_id),
    INDEX idx_institution_id (institution_id),
    INDEX idx_granted_by (granted_by),
    INDEX idx_expires_at (expires_at),
    INDEX idx_is_active (is_active),
    UNIQUE KEY unique_user_resource (user_id, resource_type, resource_id, permission)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create role_permissions table for role-based permissions
CREATE TABLE IF NOT EXISTS role_permissions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    role_id BIGINT UNSIGNED NOT NULL,
    resource_type ENUM('CLIENT', 'SUPPLIER', 'CASE', 'FILE', 'USER', 'INSTITUTION', 'DEPARTMENT', 'TEAM') NOT NULL,
    permission ENUM('READ', 'WRITE', 'DELETE', 'SHARE', 'ADMIN') NOT NULL,
    access_level ENUM('NONE', 'READ', 'WRITE', 'DELETE', 'ADMIN', 'OWNER') NOT NULL DEFAULT 'READ',
    institution_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_role_id (role_id),
    INDEX idx_resource_type (resource_type),
    INDEX idx_institution_id (institution_id),
    UNIQUE KEY unique_role_resource (role_id, resource_type, permission)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create access_requests table for access request management
CREATE TABLE IF NOT EXISTS access_requests (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    resource_type ENUM('CLIENT', 'SUPPLIER', 'CASE', 'FILE', 'USER', 'INSTITUTION', 'DEPARTMENT', 'TEAM') NOT NULL,
    resource_id BIGINT UNSIGNED NOT NULL,
    requested_level ENUM('NONE', 'READ', 'WRITE', 'DELETE', 'ADMIN', 'OWNER') NOT NULL,
    reason TEXT NOT NULL,
    status ENUM('PENDING', 'APPROVED', 'REJECTED') NOT NULL DEFAULT 'PENDING',
    requested_by BIGINT UNSIGNED NOT NULL,
    approved_by BIGINT UNSIGNED NULL,
    approved_at TIMESTAMP(3) NULL,
    expires_at TIMESTAMP(3) NULL,
    institution_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_resource (resource_type, resource_id),
    INDEX idx_status (status),
    INDEX idx_requested_by (requested_by),
    INDEX idx_approved_by (approved_by),
    INDEX idx_institution_id (institution_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create access_policies table for access control policies
CREATE TABLE IF NOT EXISTS access_policies (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    resource_type ENUM('CLIENT', 'SUPPLIER', 'CASE', 'FILE', 'USER', 'INSTITUTION', 'DEPARTMENT', 'TEAM') NOT NULL,
    rule TEXT NOT NULL COMMENT 'JSON expression for rule evaluation',
    effect ENUM('ALLOW', 'DENY') NOT NULL DEFAULT 'ALLOW',
    priority INT NOT NULL DEFAULT 100,
    institution_id BIGINT UNSIGNED NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    INDEX idx_resource_type (resource_type),
    INDEX idx_effect (effect),
    INDEX idx_priority (priority),
    INDEX idx_institution_id (institution_id),
    INDEX idx_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create access_logs table for access attempt logging
CREATE TABLE IF NOT EXISTS access_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    resource_type ENUM('CLIENT', 'SUPPLIER', 'CASE', 'FILE', 'USER', 'INSTITUTION', 'DEPARTMENT', 'TEAM') NOT NULL,
    resource_id BIGINT UNSIGNED NOT NULL,
    requested_level ENUM('NONE', 'READ', 'WRITE', 'DELETE', 'ADMIN', 'OWNER') NOT NULL,
    decision BOOLEAN NOT NULL,
    access_level ENUM('NONE', 'READ', 'WRITE', 'DELETE', 'ADMIN', 'OWNER') NOT NULL DEFAULT 'NONE',
    reason TEXT NOT NULL,
    ip_address VARCHAR(45),
    user_agent TEXT,
    duration BIGINT UNSIGNED COMMENT 'Evaluation time in milliseconds',
    institution_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_resource (resource_type, resource_id),
    INDEX idx_decision (decision),
    INDEX idx_created_at (created_at),
    INDEX idx_institution_id (institution_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
