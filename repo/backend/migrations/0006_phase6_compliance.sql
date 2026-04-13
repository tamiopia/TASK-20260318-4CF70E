-- Phase 6: Compliance Management
-- Clients and Suppliers

CREATE TABLE clients (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    name VARCHAR(255) NOT NULL,
    code VARCHAR(100) NOT NULL,
    contact_person VARCHAR(255),
    contact_phone VARCHAR(50),
    contact_email VARCHAR(255),
    address TEXT,
    status ENUM('active', 'inactive', 'suspended') DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL,
    deleted_at TIMESTAMP NULL,
    
    UNIQUE KEY uq_clients_code (institution_id, code),
    INDEX idx_clients_institution (institution_id),
    INDEX idx_clients_status (status),
    INDEX idx_clients_deleted (deleted_at)
);

CREATE TABLE suppliers (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    name VARCHAR(255) NOT NULL,
    code VARCHAR(100) NOT NULL,
    license_number VARCHAR(100),
    contact_person VARCHAR(255),
    contact_phone VARCHAR(50),
    contact_email VARCHAR(255),
    address TEXT,
    status ENUM('active', 'inactive', 'suspended') DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL,
    deleted_at TIMESTAMP NULL,
    
    UNIQUE KEY uq_suppliers_code (institution_id, code),
    INDEX idx_suppliers_institution (institution_id),
    INDEX idx_suppliers_status (status),
    INDEX idx_suppliers_deleted (deleted_at)
);

-- Qualification Profiles
CREATE TABLE qualification_profiles (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    entity_type ENUM('client', 'supplier') NOT NULL,
    entity_id BIGINT UNSIGNED NOT NULL,
    qualification_type VARCHAR(100) NOT NULL,
    qualification_number VARCHAR(100),
    issued_date DATE,
    expiry_date DATE,
    issuing_authority VARCHAR(255),
    status ENUM('valid', 'expired', 'suspended', 'pending') DEFAULT 'valid',
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL,
    
    INDEX idx_qualification_entity (entity_type, entity_id),
    INDEX idx_qualification_expiry (expiry_date),
    INDEX idx_qualification_status (status),
    INDEX idx_qualification_type (qualification_type)
);

CREATE TABLE qualification_documents (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    qualification_profile_id BIGINT UNSIGNED NOT NULL,
    file_reference_id BIGINT UNSIGNED NOT NULL,
    document_type VARCHAR(100) NOT NULL,
    description TEXT,
    upload_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    uploaded_by BIGINT UNSIGNED NOT NULL,
    
    FOREIGN KEY (qualification_profile_id) REFERENCES qualification_profiles(id) ON DELETE CASCADE,
    INDEX idx_qualdoc_profile (qualification_profile_id),
    INDEX idx_qualdoc_file (file_reference_id)
);

CREATE TABLE qualification_expiry_events (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    qualification_profile_id BIGINT UNSIGNED NOT NULL,
    event_type ENUM('expiring_soon', 'expired', 'deactivated') NOT NULL,
    event_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP NULL,
    processed_by BIGINT UNSIGNED NULL,
    notification_sent BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (qualification_profile_id) REFERENCES qualification_profiles(id) ON DELETE CASCADE,
    INDEX idx_expiry_profile (qualification_profile_id),
    INDEX idx_expiry_processed (processed_at),
    INDEX idx_expiry_type (event_type)
);

-- Medication Restrictions
CREATE TABLE medication_restrictions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    medication_name VARCHAR(255) NOT NULL,
    medication_code VARCHAR(100),
    restriction_type ENUM('prescription_required', 'controlled_substance', 'restricted_quantity', 'age_restricted', 'license_required') NOT NULL,
    max_quantity INT,
    max_days_supply INT,
    min_age INT,
    required_licenses TEXT,
    description TEXT,
    status ENUM('active', 'inactive') DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL,
    
    INDEX idx_restriction_medication (medication_name),
    INDEX idx_restriction_type (restriction_type),
    INDEX idx_restriction_status (status)
);

-- Prescription Records
CREATE TABLE prescription_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    case_id BIGINT UNSIGNED,
    client_id BIGINT UNSIGNED NOT NULL,
    supplier_id BIGINT UNSIGNED NOT NULL,
    medication_name VARCHAR(255) NOT NULL,
    medication_code VARCHAR(100),
    quantity INT NOT NULL,
    days_supply INT,
    prescription_date DATE NOT NULL,
    prescriber_name VARCHAR(255),
    prescriber_license VARCHAR(100),
    validation_required BOOLEAN DEFAULT FALSE,
    validation_status ENUM('pending', 'approved', 'rejected') NULL,
    validated_at TIMESTAMP NULL,
    validated_by BIGINT UNSIGNED NULL,
    validation_notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE SET NULL,
    FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE RESTRICT,
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id) ON DELETE RESTRICT,
    INDEX idx_prescription_client (client_id),
    INDEX idx_prescription_supplier (supplier_id),
    INDEX idx_prescription_medication (medication_name),
    INDEX idx_prescription_date (prescription_date),
    INDEX idx_prescription_validation (validation_status)
);

-- Purchase Ledger
CREATE TABLE purchase_ledger (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    department_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED,
    case_id BIGINT UNSIGNED,
    client_id BIGINT UNSIGNED NOT NULL,
    supplier_id BIGINT UNSIGNED NOT NULL,
    medication_name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    unit_price DECIMAL(10,2),
    total_amount DECIMAL(12,2),
    purchase_date DATE NOT NULL,
    prescription_record_id BIGINT UNSIGNED,
    status ENUM('pending', 'completed', 'cancelled', 'returned') DEFAULT 'pending',
    reference_number VARCHAR(100),
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL,
    
    FOREIGN KEY (case_id) REFERENCES cases(id) ON DELETE SET NULL,
    FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE RESTRICT,
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id) ON DELETE RESTRICT,
    FOREIGN KEY (prescription_record_id) REFERENCES prescription_records(id) ON DELETE SET NULL,
    INDEX idx_ledger_client (client_id),
    INDEX idx_ledger_supplier (supplier_id),
    INDEX idx_ledger_date (purchase_date),
    INDEX idx_ledger_status (status),
    INDEX idx_ledger_prescription (prescription_record_id)
);

-- Validation Lookback Table (7-day rule enforcement)
CREATE TABLE validation_lookback (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    institution_id BIGINT UNSIGNED NOT NULL,
    client_id BIGINT UNSIGNED NOT NULL,
    medication_name VARCHAR(255) NOT NULL,
    validation_date DATE NOT NULL,
    prescription_record_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE CASCADE,
    FOREIGN KEY (prescription_record_id) REFERENCES prescription_records(id) ON DELETE CASCADE,
    UNIQUE KEY uq_lookback_client_med_date (client_id, medication_name, validation_date),
    INDEX idx_lookback_client (client_id),
    INDEX idx_lookback_medication (medication_name),
    INDEX idx_lookback_date (validation_date)
);
