package compliance

import (
	"time"
)

// Client represents a client entity in the compliance system
type Client struct {
	ID            uint64     `json:"id" db:"id"`
	InstitutionID uint64     `json:"institution_id" db:"institution_id"`
	DepartmentID  *uint64    `json:"department_id" db:"department_id"`
	TeamID        *uint64    `json:"team_id" db:"team_id"`
	Name          string     `json:"name" db:"name"`
	Code          string     `json:"code" db:"code"`
	ContactPerson string     `json:"contact_person" db:"contact_person"`
	ContactPhone  string     `json:"contact_phone" db:"contact_phone"`
	ContactEmail  string     `json:"contact_email" db:"contact_email"`
	Address       string     `json:"address" db:"address"`
	Status        string     `json:"status" db:"status"` // active, inactive, suspended
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	CreatedBy     uint64     `json:"created_by" db:"created_by"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy     uint64     `json:"updated_by" db:"updated_by"`
	DeletedAt     *time.Time `json:"deleted_at" db:"deleted_at"`
}

// Supplier represents a supplier entity in the compliance system
type Supplier struct {
	ID            uint64     `json:"id" db:"id"`
	InstitutionID uint64     `json:"institution_id" db:"institution_id"`
	DepartmentID  *uint64    `json:"department_id" db:"department_id"`
	TeamID        *uint64    `json:"team_id" db:"team_id"`
	Name          string     `json:"name" db:"name"`
	Code          string     `json:"code" db:"code"`
	LicenseNumber string     `json:"license_number" db:"license_number"`
	ContactPerson string     `json:"contact_person" db:"contact_person"`
	ContactPhone  string     `json:"contact_phone" db:"contact_phone"`
	ContactEmail  string     `json:"contact_email" db:"contact_email"`
	Address       string     `json:"address" db:"address"`
	Status        string     `json:"status" db:"status"` // active, inactive, suspended
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	CreatedBy     uint64     `json:"created_by" db:"created_by"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy     uint64     `json:"updated_by" db:"updated_by"`
	DeletedAt     *time.Time `json:"deleted_at" db:"deleted_at"`
}

// QualificationProfile represents qualification information for clients/suppliers
type QualificationProfile struct {
	ID                 uint64     `json:"id" db:"id"`
	InstitutionID      uint64     `json:"institution_id" db:"institution_id"`
	DepartmentID       *uint64    `json:"department_id" db:"department_id"`
	TeamID             *uint64    `json:"team_id" db:"team_id"`
	EntityType         string     `json:"entity_type" db:"entity_type"` // client, supplier
	EntityID           uint64     `json:"entity_id" db:"entity_id"`
	QualificationType  string     `json:"qualification_type" db:"qualification_type"`
	QualificationNumber string    `json:"qualification_number" db:"qualification_number"`
	IssuedDate         *time.Time `json:"issued_date" db:"issued_date"`
	ExpiryDate         *time.Time `json:"expiry_date" db:"expiry_date"`
	IssuingAuthority   string     `json:"issuing_authority" db:"issuing_authority"`
	Status             string     `json:"status" db:"status"` // valid, expired, suspended, pending
	Notes              string     `json:"notes" db:"notes"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	CreatedBy          uint64     `json:"created_by" db:"created_by"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy          uint64     `json:"updated_by" db:"updated_by"`
}

// QualificationDocument represents documents attached to qualification profiles
type QualificationDocument struct {
	ID                     uint64    `json:"id" db:"id"`
	QualificationProfileID uint64    `json:"qualification_profile_id" db:"qualification_profile_id"`
	FileReferenceID        uint64    `json:"file_reference_id" db:"file_reference_id"`
	DocumentType           string    `json:"document_type" db:"document_type"`
	Description            string    `json:"description" db:"description"`
	UploadDate             time.Time `json:"upload_date" db:"upload_date"`
	UploadedBy             uint64    `json:"uploaded_by" db:"uploaded_by"`
}

// QualificationExpiryEvent tracks expiry-related events
type QualificationExpiryEvent struct {
	ID                     uint64     `json:"id" db:"id"`
	QualificationProfileID uint64     `json:"qualification_profile_id" db:"qualification_profile_id"`
	EventType              string     `json:"event_type" db:"event_type"` // expiring_soon, expired, deactivated
	EventDate              time.Time  `json:"event_date" db:"event_date"`
	ProcessedAt            *time.Time `json:"processed_at" db:"processed_at"`
	ProcessedBy            *uint64    `json:"processed_by" db:"processed_by"`
	NotificationSent       bool       `json:"notification_sent" db:"notification_sent"`
	CreatedAt              time.Time  `json:"created_at" db:"created_at"`
}

// MedicationRestriction represents medication-specific restrictions
type MedicationRestriction struct {
	ID                uint64    `json:"id" db:"id"`
	InstitutionID     uint64    `json:"institution_id" db:"institution_id"`
	DepartmentID      *uint64   `json:"department_id" db:"department_id"`
	TeamID            *uint64   `json:"team_id" db:"team_id"`
	MedicationName    string    `json:"medication_name" db:"medication_name"`
	MedicationCode    string    `json:"medication_code" db:"medication_code"`
	RestrictionType   string    `json:"restriction_type" db:"restriction_type"` // prescription_required, controlled_substance, restricted_quantity, age_restricted, license_required
	MaxQuantity       *int      `json:"max_quantity" db:"max_quantity"`
	MaxDaysSupply     *int      `json:"max_days_supply" db:"max_days_supply"`
	MinAge            *int      `json:"min_age" db:"min_age"`
	RequiredLicenses  string    `json:"required_licenses" db:"required_licenses"`
	Description       string    `json:"description" db:"description"`
	Status            string    `json:"status" db:"status"` // active, inactive
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	CreatedBy         uint64    `json:"created_by" db:"created_by"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
	UpdatedBy         uint64    `json:"updated_by" db:"updated_by"`
}

// PrescriptionRecord represents prescription information
type PrescriptionRecord struct {
	ID                 uint64     `json:"id" db:"id"`
	InstitutionID      uint64     `json:"institution_id" db:"institution_id"`
	DepartmentID       *uint64    `json:"department_id" db:"department_id"`
	TeamID             *uint64    `json:"team_id" db:"team_id"`
	CaseID             *uint64    `json:"case_id" db:"case_id"`
	ClientID           uint64     `json:"client_id" db:"client_id"`
	SupplierID         uint64     `json:"supplier_id" db:"supplier_id"`
	MedicationName     string     `json:"medication_name" db:"medication_name"`
	MedicationCode     string     `json:"medication_code" db:"medication_code"`
	Quantity           int        `json:"quantity" db:"quantity"`
	DaysSupply         *int       `json:"days_supply" db:"days_supply"`
	PrescriptionDate   time.Time  `json:"prescription_date" db:"prescription_date"`
	PrescriberName     string     `json:"prescriber_name" db:"prescriber_name"`
	PrescriberLicense  string     `json:"prescriber_license" db:"prescriber_license"`
	ValidationRequired bool       `json:"validation_required" db:"validation_required"`
	ValidationStatus   *string    `json:"validation_status" db:"validation_status"` // pending, approved, rejected
	ValidatedAt        *time.Time `json:"validated_at" db:"validated_at"`
	ValidatedBy        *uint64    `json:"validated_by" db:"validated_by"`
	ValidationNotes    string     `json:"validation_notes" db:"validation_notes"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	CreatedBy          uint64     `json:"created_by" db:"created_by"`
}

// PurchaseLedger represents purchase transactions
type PurchaseLedger struct {
	ID                 uint64     `json:"id" db:"id"`
	InstitutionID      uint64     `json:"institution_id" db:"institution_id"`
	DepartmentID       *uint64    `json:"department_id" db:"department_id"`
	TeamID             *uint64    `json:"team_id" db:"team_id"`
	CaseID             *uint64    `json:"case_id" db:"case_id"`
	ClientID           uint64     `json:"client_id" db:"client_id"`
	SupplierID         uint64     `json:"supplier_id" db:"supplier_id"`
	MedicationName     string     `json:"medication_name" db:"medication_name"`
	Quantity           int        `json:"quantity" db:"quantity"`
	UnitPrice          *float64   `json:"unit_price" db:"unit_price"`
	TotalAmount        *float64   `json:"total_amount" db:"total_amount"`
	PurchaseDate       time.Time  `json:"purchase_date" db:"purchase_date"`
	PrescriptionRecordID *uint64  `json:"prescription_record_id" db:"prescription_record_id"`
	Status             string     `json:"status" db:"status"` // pending, completed, cancelled, returned
	ReferenceNumber    string     `json:"reference_number" db:"reference_number"`
	Notes              string     `json:"notes" db:"notes"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	CreatedBy          uint64     `json:"created_by" db:"created_by"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy          uint64     `json:"updated_by" db:"updated_by"`
}

// ValidationLookback tracks the 7-day validation rule
type ValidationLookback struct {
	ID                 uint64    `json:"id" db:"id"`
	InstitutionID      uint64    `json:"institution_id" db:"institution_id"`
	ClientID           uint64    `json:"client_id" db:"client_id"`
	MedicationName     string    `json:"medication_name" db:"medication_name"`
	ValidationDate     time.Time `json:"validation_date" db:"validation_date"`
	PrescriptionRecordID uint64  `json:"prescription_record_id" db:"prescription_record_id"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

// Request/Response DTOs

type CreateClientRequest struct {
	Name          string `json:"name" binding:"required"`
	Code          string `json:"code" binding:"required"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
	ContactEmail  string `json:"contact_email"`
	Address       string `json:"address"`
}

type CreateSupplierRequest struct {
	Name          string `json:"name" binding:"required"`
	Code          string `json:"code" binding:"required"`
	LicenseNumber string `json:"license_number"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
	ContactEmail  string `json:"contact_email"`
	Address       string `json:"address"`
}

type CreateQualificationProfileRequest struct {
	EntityType          string     `json:"entity_type" binding:"required,oneof=client supplier"`
	EntityID            uint64     `json:"entity_id" binding:"required"`
	QualificationType   string     `json:"qualification_type" binding:"required"`
	QualificationNumber string     `json:"qualification_number"`
	IssuedDate          *time.Time `json:"issued_date"`
	ExpiryDate          *time.Time `json:"expiry_date"`
	IssuingAuthority    string     `json:"issuing_authority"`
	Notes               string     `json:"notes"`
}

type CreatePrescriptionRequest struct {
	CaseID            *uint64   `json:"case_id"`
	ClientID          uint64    `json:"client_id" binding:"required"`
	SupplierID        uint64    `json:"supplier_id" binding:"required"`
	MedicationName    string    `json:"medication_name" binding:"required"`
	MedicationCode    string    `json:"medication_code"`
	Quantity          int       `json:"quantity" binding:"required,min=1"`
	DaysSupply        *int      `json:"days_supply"`
	PrescriptionDate  time.Time `json:"prescription_date" binding:"required"`
	PrescriberName    string    `json:"prescriber_name"`
	PrescriberLicense string    `json:"prescriber_license"`
}

type CreatePurchaseLedgerRequest struct {
	CaseID               *uint64  `json:"case_id"`
	ClientID             uint64   `json:"client_id" binding:"required"`
	SupplierID           uint64   `json:"supplier_id" binding:"required"`
	MedicationName       string   `json:"medication_name" binding:"required"`
	Quantity             int      `json:"quantity" binding:"required,min=1"`
	UnitPrice            *float64 `json:"unit_price"`
	TotalAmount          *float64 `json:"total_amount"`
	PurchaseDate         time.Time `json:"purchase_date" binding:"required"`
	PrescriptionRecordID *uint64  `json:"prescription_record_id"`
	ReferenceNumber      string   `json:"reference_number"`
	Notes                string   `json:"notes"`
}

type ValidationRequest struct {
	Status        string `json:"status" binding:"required,oneof=approved rejected"`
	ValidationNotes string `json:"validation_notes"`
}

type ExpiryDashboardResponse struct {
	ExpiringSoon []QualificationProfile `json:"expiring_soon"`
	Expired      []QualificationProfile `json:"expired"`
	Deactivated  []QualificationProfile `json:"deactivated"`
}

type RestrictionCheckRequest struct {
	MedicationName string `json:"medication_name" binding:"required"`
	MedicationCode string `json:"medication_code"`
	Quantity       int    `json:"quantity" binding:"required,min=1"`
	DaysSupply     *int   `json:"days_supply"`
	ClientAge      *int   `json:"client_age"`
}

type RestrictionCheckResponse struct {
	Allowed           bool     `json:"allowed"`
	RestrictionType   string   `json:"restriction_type,omitempty"`
	Reason            string   `json:"reason,omitempty"`
	MaxQuantity       *int     `json:"max_quantity,omitempty"`
	MaxDaysSupply     *int     `json:"max_days_supply,omitempty"`
	RequiredLicenses  []string `json:"required_licenses,omitempty"`
}
