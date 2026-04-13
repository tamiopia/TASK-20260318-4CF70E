package cases

import (
	"time"
)

// CaseSequence manages unique case numbering
type CaseSequence struct {
	ID           uint64    `json:"id" db:"id"`
	InstitutionID uint64   `json:"institution_id" db:"institution_id"`
	SequenceType string    `json:"sequence_type" db:"sequence_type"`
	CurrentValue  uint64    `json:"current_value" db:"current_value"`
	Prefix        string    `json:"prefix" db:"prefix"`
	YearSuffix    bool      `json:"year_suffix" db:"year_suffix"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// Case represents a case in the system
type Case struct {
	ID                     uint64     `json:"id" db:"id"`
	InstitutionID          uint64     `json:"institution_id" db:"institution_id"`
	DepartmentID           *uint64    `json:"department_id" db:"department_id"`
	TeamID                 *uint64    `json:"team_id" db:"team_id"`
	CaseNumber             string     `json:"case_number" db:"case_number"`
	Title                  string     `json:"title" db:"title"`
	Description            string     `json:"description" db:"description"`
	CaseType               string     `json:"case_type" db:"case_type"`
	Priority               string     `json:"priority" db:"priority"` // low, medium, high, urgent
	Status                 string     `json:"status" db:"status"`     // draft, open, in_progress, under_review, closed, cancelled
	ClientID               *uint64    `json:"client_id" db:"client_id"`
	AssignedTo             *uint64    `json:"assigned_to" db:"assigned_to"`
	AssignedBy             *uint64    `json:"assigned_by" db:"assigned_by"`
	AssignedAt             *time.Time `json:"assigned_at" db:"assigned_at"`
	DueDate                *time.Time `json:"due_date" db:"due_date"`
	EstimatedCompletionDate *time.Time `json:"estimated_completion_date" db:"estimated_completion_date"`
	ActualCompletionDate   *time.Time `json:"actual_completion_date" db:"actual_completion_date"`
	Tags                   string     `json:"tags" db:"tags"`
	CustomFields           string     `json:"custom_fields" db:"custom_fields"` // JSON string
	CreatedAt              time.Time  `json:"created_at" db:"created_at"`
	CreatedBy              uint64     `json:"created_by" db:"created_by"`
	UpdatedAt              time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy              uint64     `json:"updated_by" db:"updated_by"`
	DeletedAt              *time.Time `json:"deleted_at" db:"deleted_at"`
}

// CaseAssignment tracks case assignments to users
type CaseAssignment struct {
	ID              uint64     `json:"id" db:"id"`
	CaseID          uint64     `json:"case_id" db:"case_id"`
	UserID          uint64     `json:"user_id" db:"user_id"`
	AssignedBy      uint64     `json:"assigned_by" db:"assigned_by"`
	AssignedAt      time.Time  `json:"assigned_at" db:"assigned_at"`
	UnassignedAt    *time.Time `json:"unassigned_at" db:"unassigned_at"`
	UnassignedBy    *uint64    `json:"unassigned_by" db:"unassigned_by"`
	AssignmentReason string    `json:"assignment_reason" db:"assignment_reason"`
	Notes           string     `json:"notes" db:"notes"`
}

// CaseStatusHistory tracks status changes
type CaseStatusHistory struct {
	ID         uint64    `json:"id" db:"id"`
	CaseID     uint64    `json:"case_id" db:"case_id"`
	OldStatus  *string   `json:"old_status" db:"old_status"`
	NewStatus  string    `json:"new_status" db:"new_status"`
	ChangedBy  uint64    `json:"changed_by" db:"changed_by"`
	ChangedAt  time.Time `json:"changed_at" db:"changed_at"`
	Reason     string    `json:"reason" db:"reason"`
}

// CaseProcessingRecord tracks processing steps
type CaseProcessingRecord struct {
	ID             uint64     `json:"id" db:"id"`
	CaseID         uint64     `json:"case_id" db:"case_id"`
	ProcessingType string     `json:"processing_type" db:"processing_type"`
	ProcessingStage string    `json:"processing_stage" db:"processing_stage"`
	Description    string     `json:"description" db:"description"`
	Status         string     `json:"status" db:"status"` // pending, in_progress, completed, failed, skipped
	StartedAt      *time.Time `json:"started_at" db:"started_at"`
	CompletedAt    *time.Time `json:"completed_at" db:"completed_at"`
	ProcessedBy    *uint64    `json:"processed_by" db:"processed_by"`
	ProcessingData string     `json:"processing_data" db:"processing_data"` // JSON string
	ErrorMessage   string     `json:"error_message" db:"error_message"`
	RetryCount     int        `json:"retry_count" db:"retry_count"`
	MaxRetries     int        `json:"max_retries" db:"max_retries"`
	NextRetryAt    *time.Time `json:"next_retry_at" db:"next_retry_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	CreatedBy      uint64     `json:"created_by" db:"created_by"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy      *uint64    `json:"updated_by" db:"updated_by"`
}

// CaseDuplicateGuard prevents duplicate submissions
type CaseDuplicateGuard struct {
	ID             uint64    `json:"id" db:"id"`
	InstitutionID  uint64    `json:"institution_id" db:"institution_id"`
	TitleHash      string    `json:"title_hash" db:"title_hash"`
	DescriptionHash *string `json:"description_hash" db:"description_hash"`
	ClientID       *uint64   `json:"client_id" db:"client_id"`
	CaseType       string    `json:"case_type" db:"case_type"`
	BlockedUntil   time.Time `json:"blocked_until" db:"blocked_until"`
	CaseID         *uint64   `json:"case_id" db:"case_id"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// CaseFee represents fees associated with cases
type CaseFee struct {
	ID              uint64    `json:"id" db:"id"`
	InstitutionID   uint64    `json:"institution_id" db:"institution_id"`
	DepartmentID    *uint64   `json:"department_id" db:"department_id"`
	TeamID          *uint64   `json:"team_id" db:"team_id"`
	CaseID          uint64    `json:"case_id" db:"case_id"`
	FeeType         string    `json:"fee_type" db:"fee_type"`
	FeeDescription  string    `json:"fee_description" db:"fee_description"`
	Amount          float64   `json:"amount" db:"amount"`
	Currency        string    `json:"currency" db:"currency"`
	FeeDate         time.Time `json:"fee_date" db:"fee_date"`
	Status          string    `json:"status" db:"status"` // pending, approved, paid, waived, cancelled
	ClientID        *uint64   `json:"client_id" db:"client_id"`
	SupplierID      *uint64   `json:"supplier_id" db:"supplier_id"`
	InvoiceNumber   string    `json:"invoice_number" db:"invoice_number"`
	PaymentReference string   `json:"payment_reference" db:"payment_reference"`
	Notes           string    `json:"notes" db:"notes"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	CreatedBy       uint64    `json:"created_by" db:"created_by"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
	UpdatedBy       uint64    `json:"updated_by" db:"updated_by"`
}

// CaseAttachment represents file attachments
type CaseAttachment struct {
	ID              uint64    `json:"id" db:"id"`
	CaseID          uint64    `json:"case_id" db:"case_id"`
	FileReferenceID uint64    `json:"file_reference_id" db:"file_reference_id"`
	AttachmentType  string    `json:"attachment_type" db:"attachment_type"`
	Description      string    `json:"description" db:"description"`
	UploadedBy      uint64    `json:"uploaded_by" db:"uploaded_by"`
	UploadDate      time.Time `json:"upload_date" db:"upload_date"`
	IsPublic        bool      `json:"is_public" db:"is_public"`
}

// CaseComment represents comments and notes
type CaseComment struct {
	ID              uint64     `json:"id" db:"id"`
	CaseID          uint64     `json:"case_id" db:"case_id"`
	UserID          uint64     `json:"user_id" db:"user_id"`
	CommentText     string     `json:"comment_text" db:"comment_text"`
	CommentType     string     `json:"comment_type" db:"comment_type"` // note, status_change, assignment_change, fee_update
	IsInternal      bool       `json:"is_internal" db:"is_internal"`
	ParentCommentID *uint64    `json:"parent_comment_id" db:"parent_comment_id"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// Request/Response DTOs

type CreateCaseRequest struct {
	Title                   string     `json:"title" binding:"required"`
	Description             string     `json:"description"`
	CaseType                string     `json:"case_type" binding:"required"`
	Priority                string     `json:"priority" binding:"oneof=low medium high urgent"`
	ClientID                *uint64    `json:"client_id"`
	DueDate                 *time.Time `json:"due_date"`
	EstimatedCompletionDate *time.Time `json:"estimated_completion_date"`
	Tags                    string     `json:"tags"`
	CustomFields            string     `json:"custom_fields"`
}

type UpdateCaseRequest struct {
	Title                   string     `json:"title"`
	Description             string     `json:"description"`
	CaseType                string     `json:"case_type"`
	Priority                string     `json:"priority" binding:"oneof=low medium high urgent"`
	ClientID                *uint64    `json:"client_id"`
	DueDate                 *time.Time `json:"due_date"`
	EstimatedCompletionDate *time.Time `json:"estimated_completion_date"`
	Tags                    string     `json:"tags"`
	CustomFields            string     `json:"custom_fields"`
}

type AssignCaseRequest struct {
	UserID          uint64  `json:"user_id" binding:"required"`
	AssignmentReason string `json:"assignment_reason"`
	Notes           string  `json:"notes"`
}

type ChangeCaseStatusRequest struct {
	NewStatus string `json:"new_status" binding:"required,oneof=draft open in_progress under_review closed cancelled"`
	Reason    string `json:"reason"`
}

type CreateProcessingRecordRequest struct {
	ProcessingType  string `json:"processing_type" binding:"required"`
	ProcessingStage string `json:"processing_stage" binding:"required"`
	Description     string `json:"description"`
	ProcessingData  string `json:"processing_data"`
}

type CreateCaseFeeRequest struct {
	FeeType         string    `json:"fee_type" binding:"required"`
	FeeDescription  string    `json:"fee_description" binding:"required"`
	Amount          float64   `json:"amount" binding:"required,min=0"`
	Currency        string    `json:"currency"`
	FeeDate         time.Time `json:"fee_date" binding:"required"`
	ClientID        *uint64   `json:"client_id"`
	SupplierID      *uint64   `json:"supplier_id"`
	InvoiceNumber   string    `json:"invoice_number"`
	PaymentReference string   `json:"payment_reference"`
	Notes           string    `json:"notes"`
}

type CreateCaseCommentRequest struct {
	CommentText     string  `json:"comment_text" binding:"required"`
	CommentType     string  `json:"comment_type" binding:"oneof=note status_change assignment_change fee_update"`
	IsInternal      bool    `json:"is_internal"`
	ParentCommentID *uint64 `json:"parent_comment_id"`
}

type CaseSearchRequest struct {
	Status           string    `json:"status"`
	CaseType         string    `json:"case_type"`
	Priority         string    `json:"priority"`
	ClientID         *uint64   `json:"client_id"`
	AssignedTo       *uint64   `json:"assigned_to"`
	CreatedAfter     *time.Time `json:"created_after"`
	CreatedBefore    *time.Time `json:"created_before"`
	DueAfter         *time.Time `json:"due_after"`
	DueBefore        *time.Time `json:"due_before"`
	Tags             string    `json:"tags"`
	SearchText       string    `json:"search_text"`
}

type CaseSearchResponse struct {
	Cases       []*Case        `json:"cases"`
	TotalCount  int64          `json:"total_count"`
	HasMore     bool           `json:"has_more"`
	NextOffset  int            `json:"next_offset"`
}

type CaseTimelineResponse struct {
	Case               *Case                  `json:"case"`
	StatusHistory      []*CaseStatusHistory   `json:"status_history"`
	Assignments        []*CaseAssignment      `json:"assignments"`
	ProcessingRecords  []*CaseProcessingRecord `json:"processing_records"`
	Comments           []*CaseComment         `json:"comments"`
	Fees               []*CaseFee             `json:"fees"`
	Attachments        []*CaseAttachment      `json:"attachments"`
}

type DuplicateCheckResponse struct {
	IsDuplicate    bool      `json:"is_duplicate"`
	BlockedUntil   *time.Time `json:"blocked_until"`
	SimilarCases   []*Case   `json:"similar_cases"`
}

// Case statistics and dashboard data
type CaseStats struct {
	TotalCases       int64 `json:"total_cases"`
	OpenCases        int64 `json:"open_cases"`
	ClosedCases      int64 `json:"closed_cases"`
	OverdueCases     int64 `json:"overdue_cases"`
	MyCases          int64 `json:"my_cases"`
	UnassignedCases  int64 `json:"unassigned_cases"`
	CasesThisWeek    int64 `json:"cases_this_week"`
	CasesThisMonth   int64 `json:"cases_this_month"`
}

type CaseTypeStats struct {
	CaseType  string `json:"case_type"`
	Count     int64  `json:"count"`
	Percentage float64 `json:"percentage"`
}

type PriorityStats struct {
	Priority   string `json:"priority"`
	Count      int64  `json:"count"`
	Percentage float64 `json:"percentage"`
}

type CaseDashboardResponse struct {
	Stats          *CaseStats        `json:"stats"`
	TypeStats      []*CaseTypeStats   `json:"type_stats"`
	PriorityStats  []*PriorityStats   `json:"priority_stats"`
	RecentCases    []*Case            `json:"recent_cases"`
	MyOverdueCases []*Case            `json:"my_overdue_cases"`
}
