CREATE TABLE `file_blobs` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `hash` varchar(64) NOT NULL,
    `size` bigint NOT NULL,
    `mime_type` varchar(100) NOT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_file_blobs_hash` (`hash`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `file_references` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `blob_id` bigint NOT NULL,
    `entity_type` varchar(50) NOT NULL,
    `entity_id` bigint NOT NULL,
    `file_name` varchar(255) NOT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `created_by` varchar(50) NOT NULL,
    PRIMARY KEY (`id`),
    KEY `idx_file_references_blob` (`blob_id`),
    KEY `idx_file_references_entity` (`entity_type`, `entity_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `upload_sessions` (
    `id` varchar(36) NOT NULL,
    `total_size` bigint NOT NULL,
    `total_chunks` int NOT NULL,
    `file_name` varchar(255) NOT NULL,
    `mime_type` varchar(100) NOT NULL,
    `status` varchar(20) NOT NULL DEFAULT 'pending',
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `created_by` varchar(50) NOT NULL,
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `upload_chunks` (
    `session_id` varchar(36) NOT NULL,
    `chunk_index` int NOT NULL,
    `chunk_size` int NOT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`session_id`, `chunk_index`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `resume_import_jobs` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `institution_id` bigint NOT NULL,
    `department_id` bigint DEFAULT NULL,
    `team_id` bigint DEFAULT NULL,
    `status` varchar(20) NOT NULL DEFAULT 'pending',
    `total_resumes` int NOT NULL DEFAULT 0,
    `parsed_count` int NOT NULL DEFAULT 0,
    `failed_count` int NOT NULL DEFAULT 0,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `created_by` varchar(50) NOT NULL,
    PRIMARY KEY (`id`),
    KEY `idx_resume_import_jobs_scope` (`institution_id`, `department_id`, `team_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `resume_import_items` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `job_id` bigint NOT NULL,
    `blob_id` bigint DEFAULT NULL,
    `file_name` varchar(255) NOT NULL,
    `status` varchar(20) NOT NULL DEFAULT 'pending',
    `parsed_data_json` text DEFAULT NULL,
    `error_message` text DEFAULT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_resume_import_items_job` (`job_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
