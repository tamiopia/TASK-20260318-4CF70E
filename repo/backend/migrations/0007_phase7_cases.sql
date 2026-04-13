-- Phase 7: Case Handling
-- Case Sequences for unique numbering

CREATE TABLE case_sequences (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    sequence_type VARCHAR(50) NOT NULL DEFAULT 'case',
    current_value BIGINT UNSIGNED NOT NULL DEFAULT 0,
    prefix VARCHAR(20) NOT NULL DEFAULT 'CASE',
    year_suffix BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY uq_sequences_type_institution (sequence_type, institution_id),
    INDEX idx_sequences_institution (institution_id)
);

-- Cases
CREATE TABLE cases (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    case_number VARCHAR(50) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    case_type VARCHAR(100) NOT NULL,
    priority ENUM('low', 'medium', 'high', 'urgent') DEFAULT 'medium',
    status ENUM('draft', 'open', 'in_progress', 'under_review', 'closed', 'cancelled') DEFAULT 'draft',
    client_id BIGINT UNSIGNED,
    assigned_to BIGINT UNSIGNED,
    assigned_by BIGINT UNSIGNED,
    assigned_at TIMESTAMP NULL,
    due_date TIMESTAMP NULL,
    estimated_completion_date TIMESTAMP NULL,
    actual_completion_date TIMESTAMP NULL,
    tags TEXT,
    custom_fields JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL,
    deleted_at TIMESTAMP NULL,
    
    FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE SET NULL,
    FOREIGN KEY (assigned_to) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (assigned_by) REFERENCES users(id) ON DELETE SET NULL,
    UNIQUE KEY uq_cases_number (institution_id, case_number),
    INDEX idx_cases_institution (institution_id),
    INDEX idx_cases_status (status),
    INDEX idx_cases_type (case_type),
    INDEX idx_cases_priority (priority),
    INDEX idx_cases_assigned (assigned_to),
    INDEX idx_cases_client (client_id),
    INDEX idx_cases_deleted (deleted_at)
);

-- Case Assignments
CREATE TABLE case_assignments (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    case_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    assigned_by BIGINT UNSIGNED NOT NULL,
    assigned_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    unassigned_at TIMESTAMP NULL,
    unassigned_by BIGINT UNSIGNED NULL,
    assignment_reason VARCHAR(255),
    notes TEXT,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (assigned_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (unassigned_by) REFERENCES users(id) ON DELETE SET NULL,
    INDEX idx_assignment_case (case_id),
    INDEX idx_assignment_user (user_id),
    INDEX idx_assignment_active (unassigned_at)
);

-- Case Status History
CREATE TABLE case_status_history (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    case_id BIGINT UNSIGNED NOT NULL,
    old_status VARCHAR(50),
    new_status VARCHAR(50) NOT NULL,
    changed_by BIGINT UNSIGNED NOT NULL,
    changed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    reason TEXT,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE CASCADE,
    FOREIGN KEY (changed_by) REFERENCES users(id) ON DELETE SET NULL,
    INDEX idx_status_case (case_id),
    INDEX idx_status_changed (changed_at)
);

-- Case Processing Records
CREATE TABLE case_processing_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    case_id BIGINT UNSIGNED NOT NULL,
    processing_type VARCHAR(100) NOT NULL,
    processing_stage VARCHAR(100) NOT NULL,
    description TEXT,
    status ENUM('pending', 'in_progress', 'completed', 'failed', 'skipped') DEFAULT 'pending',
    started_at TIMESTAMP NULL,
    completed_at TIMESTAMP NULL,
    processed_by BIGINT UNSIGNED NULL,
    processing_data JSON,
    error_message TEXT,
    retry_count INT DEFAULT 0,
    max_retries INT DEFAULT 3,
    next_retry_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NULL,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE CASCADE,
    FOREIGN KEY (processed_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL,
    INDEX idx_processing_case (case_id),
    INDEX idx_processing_status (status),
    INDEX idx_processing_type (processing_type),
    INDEX idx_processing_stage (processing_stage),
    INDEX idx_processing_retry (next_retry_at)
);

-- Case Duplicate Guard (5-minute blocking)
CREATE TABLE case_duplicate_guard (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    title_hash VARCHAR(64) NOT NULL,
    description_hash VARCHAR(64),
    client_id BIGINT UNSIGNED,
    case_type VARCHAR(100),
    blocked_until TIMESTAMP NOT NULL,
    case_id BIGINT UNSIGNED NULL, -- NULL if no case was created, points to the case if one was created
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE CASCADE,
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE SET NULL,
    INDEX idx_duplicate_hash (title_hash),
    INDEX idx_duplicate_institution (institution_id),
    INDEX idx_duplicate_client (client_id),
    INDEX idx_duplicate_blocked (blocked_until),
    INDEX idx_duplicate_case (case_id)
);

-- Case Fees
CREATE TABLE case_fees (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    case_id BIGINT UNSIGNED NOT NULL,
    fee_type VARCHAR(100) NOT NULL,
    fee_description VARCHAR(255) NOT NULL,
    amount DECIMAL(12,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    fee_date DATE NOT NULL,
    status ENUM('pending', 'approved', 'paid', 'waived', 'cancelled') DEFAULT 'pending',
    client_id BIGINT UNSIGNED,
    supplier_id BIGINT UNSIGNED,
    invoice_number VARCHAR(100),
    payment_reference VARCHAR(100),
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE CASCADE,
    FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE SET NULL,
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id) ON DELETE SET NULL,
    INDEX idx_fees_case (case_id),
    INDEX idx_fees_institution (institution_id),
    INDEX idx_fees_status (status),
    INDEX idx_fees_date (fee_date),
    INDEX idx_fees_client (client_id)
);

-- Case Attachments (link to file system)
CREATE TABLE case_attachments (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    case_id BIGINT UNSIGNED NOT NULL,
    file_reference_id BIGINT UNSIGNED NOT NULL,
    attachment_type VARCHAR(100) NOT NULL,
    description TEXT,
    uploaded_by BIGINT UNSIGNED NOT NULL,
    upload_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_public BOOLEAN DEFAULT FALSE,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE CASCADE,
    FOREIGN KEY (file_reference_id) REFERENCES file_references(id) ON DELETE CASCADE,
    FOREIGN KEY (uploaded_by) REFERENCES users(id) ON DELETE SET NULL,
    INDEX idx_attachment_case (case_id),
    INDEX idx_attachment_file (file_reference_id),
    INDEX idx_attachment_type (attachment_type)
);

-- Case Comments/Notes
CREATE TABLE case_comments (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    case_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    comment_text TEXT NOT NULL,
    comment_type ENUM('note', 'status_change', 'assignment_change', 'fee_update') DEFAULT 'note',
    is_internal BOOLEAN DEFAULT TRUE,
    parent_comment_id BIGINT UNSIGNED NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_comment_id) REFERENCES case_comments(id) ON DELETE CASCADE,
    INDEX idx_comment_case (case_id),
    INDEX idx_comment_user (user_id),
    INDEX idx_comment_parent (parent_comment_id),
    INDEX idx_comment_type (comment_type),
    INDEX idx_comment_created (created_at)
);

-- Case Timeline View (materialized view for performance)
CREATE VIEW case_timeline AS
SELECT 
    c.id as case_id,
    c.case_number,
    c.title,
    c.status,
    c.created_at as case_created,
    c.assigned_at,
    c.due_date,
    c.actual_completion_date,
    cs.new_status as latest_status,
    cs.changed_at as status_changed_at,
    cs.changed_by as status_changed_by,
    ca.user_id as assigned_user_id,
    ca.assigned_at as assignment_date,
    ca.unassigned_at as unassignment_date,
    cp.processing_type,
    cp.processing_stage,
    cp.status as processing_status,
    cp.started_at as processing_started,
    cp.completed_at as processing_completed,
    cc.comment_text,
    cc.created_at as comment_date,
    cc.user_id as comment_user_id,
    cf.fee_type,
    cf.amount,
    cf.status as fee_status,
    cf.fee_date
FROM cases c
LEFT JOIN case_status_history cs ON c.id = cs.id
LEFT JOIN case_assignments ca ON c.id = ca.case_id AND ca.unassigned_at IS NULL
LEFT JOIN case_processing_records cp ON c.id = cp.case_id
LEFT JOIN case_comments cc ON c.id = cc.case_id
LEFT JOIN case_fees cf ON c.id = cf.case_id
WHERE c.deleted_at IS NULL
ORDER BY c.created_at DESC, cs.changed_at DESC, ca.assigned_at DESC, cp.started_at DESC, cc.created_at DESC;
