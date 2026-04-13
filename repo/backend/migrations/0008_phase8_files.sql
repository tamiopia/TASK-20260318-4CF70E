-- Phase 8: File Services and Attachment Archive
-- Enhanced File System with SHA256 deduplication

-- File Blobs (content-addressable storage)
CREATE TABLE file_blobs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    sha256_hash VARCHAR(64) NOT NULL UNIQUE,
    file_size BIGINT UNSIGNED NOT NULL,
    mime_type VARCHAR(255) NOT NULL,
    original_filename VARCHAR(255),
    storage_path VARCHAR(1024) NOT NULL,
    upload_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    uploaded_by BIGINT UNSIGNED NOT NULL,
    is_encrypted BOOLEAN DEFAULT FALSE,
    encryption_key_id VARCHAR(100),
    virus_scan_status ENUM('pending', 'clean', 'infected', 'error') DEFAULT 'pending',
    virus_scan_date TIMESTAMP NULL,
    quarantine BOOLEAN DEFAULT FALSE,
    access_count BIGINT UNSIGNED DEFAULT 0,
    last_accessed TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_blobs_hash (sha256_hash),
    INDEX idx_blobs_upload_date (upload_date),
    INDEX idx_blobs_virus_status (virus_scan_status),
    INDEX idx_blobs_quarantine (quarantine)
);

-- File References (links blobs to entities)
CREATE TABLE file_references (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    blob_id BIGINT UNSIGNED NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id BIGINT UNSIGNED NOT NULL,
    reference_type VARCHAR(100) NOT NULL,
    reference_name VARCHAR(255),
    description TEXT,
    is_public BOOLEAN DEFAULT FALSE,
    download_count BIGINT UNSIGNED DEFAULT 0,
    last_downloaded TIMESTAMP NULL,
    expires_at TIMESTAMP NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (blob_id) REFERENCES file_blobs(id) ON DELETE CASCADE,
    INDEX idx_references_entity (entity_type, entity_id),
    INDEX idx_references_type (reference_type),
    INDEX idx_references_blob (blob_id),
    INDEX idx_references_public (is_public),
    INDEX idx_references_expires (expires_at)
);

-- Upload Sessions (chunked upload support)
CREATE TABLE upload_sessions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_token VARCHAR(128) NOT NULL UNIQUE,
    institution_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    file_size BIGINT UNSIGNED NOT NULL,
    mime_type VARCHAR(255) NOT NULL,
    chunk_size INT UNSIGNED DEFAULT 1048576, -- 1MB default
    total_chunks INT UNSIGNED NOT NULL,
    uploaded_chunks INT UNSIGNED DEFAULT 0,
    sha256_hash VARCHAR(64),
    status ENUM('initiated', 'uploading', 'completed', 'failed', 'expired') DEFAULT 'initiated',
    error_message TEXT,
    blob_id BIGINT UNSIGNED NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    
    FOREIGN KEY (blob_id) REFERENCES file_blobs(id) ON DELETE SET NULL,
    INDEX idx_sessions_token (session_token),
    INDEX idx_sessions_user (user_id),
    INDEX idx_sessions_status (status),
    INDEX idx_sessions_expires (expires_at)
);

-- Upload Chunks
CREATE TABLE upload_chunks (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id BIGINT UNSIGNED NOT NULL,
    chunk_number INT UNSIGNED NOT NULL,
    chunk_hash VARCHAR(64) NOT NULL,
    chunk_size INT UNSIGNED NOT NULL,
    temp_path VARCHAR(1024) NOT NULL,
    uploaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (session_id) REFERENCES upload_sessions(id) ON DELETE CASCADE,
    UNIQUE KEY uq_chunks_session_chunk (session_id, chunk_number),
    INDEX idx_chunks_session (session_id),
    INDEX idx_chunks_hash (chunk_hash)
);

-- Attachment Indexes (enhanced from previous phases)
CREATE TABLE attachment_indexes (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    file_reference_id BIGINT UNSIGNED NOT NULL,
    attachment_type VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id BIGINT UNSIGNED NOT NULL,
    display_name VARCHAR(255),
    description TEXT,
    tags TEXT,
    metadata JSON,
    is_primary BOOLEAN DEFAULT FALSE,
    sort_order INT DEFAULT 0,
    created_by BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    FOREIGN KEY (file_reference_id) REFERENCES file_references(id) ON DELETE CASCADE,
    INDEX idx_attachments_entity (entity_type, entity_id),
    INDEX idx_attachments_type (attachment_type),
    INDEX idx_attachments_file (file_reference_id),
    INDEX idx_attachments_primary (is_primary),
    INDEX idx_attachments_sort (sort_order)
);

-- File Access Logs
CREATE TABLE file_access_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    blob_id BIGINT UNSIGNED NOT NULL,
    reference_id BIGINT UNSIGNED,
    user_id BIGINT UNSIGNED NOT NULL,
    action ENUM('upload', 'download', 'view', 'delete') NOT NULL,
    ip_address VARCHAR(45),
    user_agent TEXT,
    access_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (blob_id) REFERENCES file_blobs(id) ON DELETE CASCADE,
    FOREIGN KEY (reference_id) REFERENCES file_references(id) ON DELETE SET NULL,
    INDEX idx_access_blob (blob_id),
    INDEX idx_access_user (user_id),
    INDEX idx_access_date (access_date),
    INDEX idx_access_action (action)
);

-- File Whitelist (allowed file types and extensions)
CREATE TABLE file_whitelist (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NULL,
    extension VARCHAR(10) NOT NULL,
    mime_type VARCHAR(255) NOT NULL,
    category VARCHAR(50) NOT NULL,
    max_size BIGINT UNSIGNED NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY uq_whitelist_ext_mime (institution_id, extension, mime_type),
    INDEX idx_whitelist_institution (institution_id),
    INDEX idx_whitelist_extension (extension),
    INDEX idx_whitelist_mime (mime_type),
    INDEX idx_whitelist_category (category),
    INDEX idx_whitelist_active (is_active)
);

-- File Quarantine
CREATE TABLE file_quarantine (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    blob_id BIGINT UNSIGNED NOT NULL,
    quarantine_reason VARCHAR(255) NOT NULL,
    quarantine_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    quarantined_by BIGINT UNSIGNED NOT NULL,
    release_date TIMESTAMP NULL,
    released_by BIGINT UNSIGNED NULL,
    notes TEXT,
    
    FOREIGN KEY (blob_id) REFERENCES file_blobs(id) ON DELETE CASCADE,
    INDEX idx_quarantine_blob (blob_id),
    INDEX idx_quarantine_date (quarantine_date)
);

-- Insert default file whitelist entries
INSERT INTO file_whitelist (extension, mime_type, category, max_size, description) VALUES
-- Documents
('pdf', 'application/pdf', 'document', 52428800, 'PDF documents'),
('doc', 'application/msword', 'document', 20971520, 'Microsoft Word 97-2003'),
('docx', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document', 'document', 20971520, 'Microsoft Word documents'),
('txt', 'text/plain', 'document', 1048576, 'Plain text files'),
('rtf', 'application/rtf', 'document', 10485760, 'Rich text format'),

-- Spreadsheets
('xls', 'application/vnd.ms-excel', 'spreadsheet', 20971520, 'Microsoft Excel 97-2003'),
('xlsx', 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet', 'spreadsheet', 20971520, 'Microsoft Excel spreadsheets'),
('csv', 'text/csv', 'spreadsheet', 10485760, 'Comma-separated values'),

-- Presentations
('ppt', 'application/vnd.ms-powerpoint', 'presentation', 20971520, 'Microsoft PowerPoint 97-2003'),
('pptx', 'application/vnd.openxmlformats-officedocument.presentationml.presentation', 'presentation', 20971520, 'Microsoft PowerPoint presentations'),

-- Images
('jpg', 'image/jpeg', 'image', 10485760, 'JPEG images'),
('jpeg', 'image/jpeg', 'image', 10485760, 'JPEG images'),
('png', 'image/png', 'image', 10485760, 'PNG images'),
('gif', 'image/gif', 'image', 5242880, 'GIF images'),
('bmp', 'image/bmp', 'image', 10485760, 'Bitmap images'),

-- Archives
('zip', 'application/zip', 'archive', 52428800, 'ZIP archives'),
('rar', 'application/x-rar-compressed', 'archive', 52428800, 'RAR archives'),
('7z', 'application/x-7z-compressed', 'archive', 52428800, '7-Zip archives'),

-- Other
('xml', 'application/xml', 'document', 10485760, 'XML files'),
('json', 'application/json', 'document', 10485760, 'JSON files');

-- Create views for common queries
CREATE VIEW file_summary AS
SELECT 
    fb.id,
    fb.sha256_hash,
    fb.file_size,
    fb.mime_type,
    fb.original_filename,
    fb.upload_date,
    fb.uploaded_by,
    fb.virus_scan_status,
    fb.quarantine,
    COUNT(fr.id) as reference_count,
    SUM(fr.download_count) as total_downloads,
    MAX(fr.last_downloaded) as last_downloaded
FROM file_blobs fb
LEFT JOIN file_references fr ON fb.id = fr.blob_id
GROUP BY fb.id, fb.sha256_hash, fb.file_size, fb.mime_type, fb.original_filename, 
         fb.upload_date, fb.uploaded_by, fb.virus_scan_status, fb.quarantine;

CREATE VIEW entity_attachments AS
SELECT 
    ai.entity_type,
    ai.entity_id,
    ai.attachment_type,
    fr.id as reference_id,
    fb.id as blob_id,
    fb.original_filename,
    fb.file_size,
    fb.mime_type,
    ai.display_name,
    ai.description,
    ai.is_primary,
    ai.sort_order,
    ai.created_at
FROM attachment_indexes ai
JOIN file_references fr ON ai.file_reference_id = fr.id
JOIN file_blobs fb ON fr.blob_id = fb.id
ORDER BY ai.entity_type, ai.entity_id, ai.sort_order;
