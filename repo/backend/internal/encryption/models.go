package encryption

import (
	"time"
)

// EncryptionAlgorithm represents supported encryption algorithms
type EncryptionAlgorithm string

const (
	AlgorithmAES256GCM EncryptionAlgorithm = "AES-256-GCM"
	AlgorithmChaCha20Poly1305 EncryptionAlgorithm = "ChaCha20-Poly1305"
)

// EncryptionKeyStatus represents the status of encryption keys
type EncryptionKeyStatus string

const (
	KeyStatusActive   EncryptionKeyStatus = "ACTIVE"
	KeyStatusInactive EncryptionKeyStatus = "INACTIVE"
	KeyStatusRevoked  EncryptionKeyStatus = "REVOKED"
	KeyStatusExpired  EncryptionKeyStatus = "EXPIRED"
)

// EncryptionKey represents an encryption key with metadata
type EncryptionKey struct {
	ID              uint64    `json:"id" db:"id"`
	KeyID           string     `json:"key_id" db:"key_id"`
	Algorithm       EncryptionAlgorithm `json:"algorithm" db:"algorithm"`
	KeyVersion      int        `json:"key_version" db:"key_version"`
	Status          EncryptionKeyStatus `json:"status" db:"status"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	ExpiresAt       *time.Time `json:"expires_at" db:"expires_at"`
	LastUsedAt      *time.Time `json:"last_used_at" db:"last_used_at"`
	UsageCount      uint64     `json:"usage_count" db:"usage_count"`
	InstitutionID   uint64     `json:"institution_id" db:"institution_id"`
	CreatedBy       uint64     `json:"created_by" db:"created_by"`
}

// EncryptedData represents encrypted data with metadata
type EncryptedData struct {
	ID              uint64    `json:"id" db:"id"`
	DataType        string     `json:"data_type" db:"data_type"` // PII, PHI, FINANCIAL, CONTACT, etc.
	EntityID        *uint64    `json:"entity_id" db:"entity_id"`
	EntityType      *string    `json:"entity_type" db:"entity_type"`
	EncryptedValue  string     `json:"encrypted_value" db:"encrypted_value"`
	IV              string     `json:"iv" db:"iv"`           // Initialization Vector
	KeyID           uint64     `json:"key_id" db:"key_id"`
	Algorithm       EncryptionAlgorithm `json:"algorithm" db:"algorithm"`
	Checksum        string     `json:"checksum" db:"checksum"` // SHA256 of unencrypted data
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
	ExpiresAt       *time.Time `json:"expires_at" db:"expires_at"`
	InstitutionID   uint64     `json:"institution_id" db:"institution_id"`
	CreatedBy       uint64     `json:"created_by" db:"created_by"`
}

// EncryptionOperation represents encryption/decryption operations
type EncryptionOperation struct {
	ID              uint64    `json:"id" db:"id"`
	OperationType    string     `json:"operation_type" db:"operation_type"` // ENCRYPT, DECRYPT, REKEY
	KeyID           uint64     `json:"key_id" db:"key_id"`
	DataType        string     `json:"data_type" db:"data_type"`
	EntityID        *uint64    `json:"entity_id" db:"entity_id"`
	EntityType      *string    `json:"entity_type" db:"entity_type"`
	Status          string     `json:"status" db:"status"` // SUCCESS, FAILED, PARTIAL
	ErrorMessage    *string    `json:"error_message" db:"error_message"`
	Duration        int64      `json:"duration" db:"duration"` // in milliseconds
	ProcessedAt     time.Time  `json:"processed_at" db:"processed_at"`
	InstitutionID   uint64     `json:"institution_id" db:"institution_id"`
	CreatedBy       uint64     `json:"created_by" db:"created_by"`
}

// DataType represents types of sensitive data
type DataType string

const (
	DataTypePII        DataType = "PII"         // Personally Identifiable Information
	DataTypePHI        DataType = "PHI"         // Protected Health Information
	DataTypeFinancial   DataType = "FINANCIAL"   // Financial Data
	DataTypeContact    DataType = "CONTACT"     // Contact Information
	DataTypeMedical    DataType = "MEDICAL"     // Medical Records
	DataTypePrescription DataType = "PRESCRIPTION" // Prescription Data
	DataTypeDocument   DataType = "DOCUMENT"    // Sensitive Documents
)

// EncryptionConfig represents encryption configuration
type EncryptionConfig struct {
	DefaultAlgorithm    EncryptionAlgorithm `json:"default_algorithm"`
	KeyRotationDays    int              `json:"key_rotation_days"`
	KeyRetentionDays   int              `json:"key_retention_days"`
	MinKeyLength      int              `json:"min_key_length"`
	RequireKeyApproval bool             `json:"require_key_approval"`
	AutoKeyRotation   bool             `json:"auto_key_rotation"`
}
