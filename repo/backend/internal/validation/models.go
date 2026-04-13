package validation

import (
	"time"
)

// ValidationType represents different types of validations
type ValidationType string

const (
	ValidationTypeMedicationPurchase ValidationType = "MEDICATION_PURCHASE"
	ValidationTypePrescription       ValidationType = "PRESCRIPTION"
	ValidationTypeQualification      ValidationType = "QUALIFICATION"
	ValidationTypeLicense           ValidationType = "LICENSE"
	ValidationTypeCompliance        ValidationType = "COMPLIANCE"
)

// ValidationStatus represents validation status
type ValidationStatus string

const (
	ValidationStatusPending   ValidationStatus = "PENDING"
	ValidationStatusPassed    ValidationStatus = "PASSED"
	ValidationStatusFailed    ValidationStatus = "FAILED"
	ValidationStatusWarning   ValidationStatus = "WARNING"
	ValidationStatusSkipped   ValidationStatus = "SKIPPED"
)

// ValidationRule represents a validation rule
type ValidationRule struct {
	ID            uint64      `json:"id" db:"id"`
	Name           string      `json:"name" db:"name"`
	Type           ValidationType `json:"type" db:"type"`
	Description    string      `json:"description" db:"description"`
	RuleExpression string      `json:"rule_expression" db:"rule_expression"`
	Severity       string      `json:"severity" db:"severity"` // LOW, MEDIUM, HIGH, CRITICAL
	IsActive       bool        `json:"is_active" db:"is_active"`
	CreatedAt      time.Time   `json:"created_at" db:"created_at"`
	CreatedBy      uint64      `json:"created_by" db:"created_by"`
}

// ValidationResult represents the result of a validation
type ValidationResult struct {
	ID            uint64           `json:"id" db:"id"`
	RuleID        uint64           `json:"rule_id" db:"rule_id"`
	EntityID      uint64           `json:"entity_id" db:"entity_id"`
	EntityType    string           `json:"entity_type" db:"entity_type"`
	Status        ValidationStatus  `json:"status" db:"status"`
	Message       string           `json:"message" db:"message"`
	Details       ValidationDetails `json:"details" db:"details"`
	ValidatedAt   time.Time        `json:"validated_at" db:"validated_at"`
	ValidatedBy   uint64           `json:"validated_by" db:"validated_by"`
	InstitutionID uint64           `json:"institution_id" db:"institution_id"`
}

// ValidationDetails contains detailed validation information
type ValidationDetails struct {
	RuleName        string                 `json:"rule_name"`
	RuleType        ValidationType         `json:"rule_type"`
	InputData       map[string]interface{} `json:"input_data"`
	ExpectedResult  interface{}            `json:"expected_result"`
	ActualResult    interface{}            `json:"actual_result"`
	Confidence      float64                `json:"confidence"` // 0-1
	Warnings       []string               `json:"warnings"`
	Recommendations []string               `json:"recommendations"`
}

// MedicationPurchase represents a medication purchase transaction
type MedicationPurchase struct {
	ID              uint64    `json:"id" db:"id"`
	ClientID        uint64    `json:"client_id" db:"client_id"`
	MedicationName  string    `json:"medication_name" db:"medication_name"`
	Quantity        int       `json:"quantity" db:"quantity"`
	UnitPrice       float64   `json:"unit_price" db:"unit_price"`
	TotalPrice      float64   `json:"total_price" db:"total_price"`
	PrescriptionID  *uint64   `json:"prescription_id" db:"prescription_id"`
	PurchaseDate    time.Time `json:"purchase_date" db:"purchase_date"`
	PharmacyID      uint64    `json:"pharmacy_id" db:"pharmacy_id"`
	PharmacistID    uint64    `json:"pharmacist_id" db:"pharmacist_id"`
	Status          string    `json:"status" db:"status"` // PENDING, APPROVED, REJECTED, COMPLETED
	Validated       bool      `json:"validated" db:"validated"`
	ValidationID    *uint64   `json:"validation_id" db:"validation_id"`
	InstitutionID   uint64    `json:"institution_id" db:"institution_id"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	CreatedBy       uint64    `json:"created_by" db:"created_by"`
}

// Prescription represents a prescription record
type Prescription struct {
	ID              uint64    `json:"id" db:"id"`
	ClientID        uint64    `json:"client_id" db:"client_id"`
	MedicationName  string    `json:"medication_name" db:"medication_name"`
	Dosage          string    `json:"dosage" db:"dosage"`
	Frequency       string    `json:"frequency" db:"frequency"`
	Duration        int       `json:"duration" db:"duration"` // in days
	Quantity        int       `json:"quantity" db:"quantity"`
	RefillsAllowed  int       `json:"refills_allowed" db:"refills_allowed"`
	RefillsUsed     int       `json:"refills_used" db:"refills_used"`
	PrescribedBy    uint64    `json:"prescribed_by" db:"prescribed_by"`
	PrescribedAt    time.Time `json:"prescribed_at" db:"prescribed_at"`
	ExpiresAt       time.Time `json:"expires_at" db:"expires_at"`
	Status          string    `json:"status" db:"status"` // ACTIVE, EXPIRED, CANCELLED
	InstitutionID   uint64    `json:"institution_id" db:"institution_id"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// PurchaseHistory represents client's purchase history
type PurchaseHistory struct {
	ClientID        uint64      `json:"client_id"`
	MedicationName  string      `json:"medication_name"`
	Purchases       []MedicationPurchase `json:"purchases"`
	TotalQuantity   int         `json:"total_quantity"`
	TotalAmount     float64     `json:"total_amount"`
	LastPurchase    time.Time   `json:"last_purchase"`
	PurchaseCount   int         `json:"purchase_count"`
	AverageDaysBetweenPurchases float64 `json:"average_days_between_purchases"`
}

// RestrictionViolation represents a violation of medication restrictions
type RestrictionViolation struct {
	ViolationType   string    `json:"violation_type"`
	MedicationName  string    `json:"medication_name"`
	RuleName        string    `json:"rule_name"`
	RuleDescription string    `json:"rule_description"`
	ViolatedAt      time.Time `json:"violated_at"`
	Severity        string    `json:"severity"`
	Action          string    `json:"action"` // BLOCKED, WARNING, LOGGED
	Details         string    `json:"details"`
}

// ValidationConfig represents validation configuration
type ValidationConfig struct {
	SevenDayPurchaseLimit    bool      `json:"seven_day_purchase_limit"`
	SevenDayQuantityLimit    int       `json:"seven_day_quantity_limit"`
	PrescriptionRequired     bool      `json:"prescription_required"`
	ControlledSubstanceCheck bool      `json:"controlled_substance_check"`
	DrugInteractionCheck     bool      `json:"drug_interaction_check"`
	AllergyCheck            bool      `json:"allergy_check"`
	AgeVerification         bool      `json:"age_verification"`
	LicenseValidation       bool      `json:"license_validation"`
	AutomaticBlocking       bool      `json:"automatic_blocking"`
	WarningThreshold        float64   `json:"warning_threshold"`
	BlockThreshold          float64   `json:"block_threshold"`
}
