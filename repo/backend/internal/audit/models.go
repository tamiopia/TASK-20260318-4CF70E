package audit

import (
	"time"
)

// AuditEventType represents different types of audit events
type AuditEventType string

const (
	AuditEventLogin              AuditEventType = "LOGIN"
	AuditEventLogout             AuditEventType = "LOGOUT"
	AuditEventCreate             AuditEventType = "CREATE"
	AuditEventUpdate             AuditEventType = "UPDATE"
	AuditEventDelete             AuditEventType = "DELETE"
	AuditEventView               AuditEventType = "VIEW"
	AuditEventDownload           AuditEventType = "DOWNLOAD"
	AuditEventUpload             AuditEventType = "UPLOAD"
	AuditEventExport             AuditEventType = "EXPORT"
	AuditEventPrint              AuditEventType = "PRINT"
	AuditEventShare              AuditEventType = "SHARE"
	AuditEventAccessDenied       AuditEventType = "ACCESS_DENIED"
	AuditEventDataModification   AuditEventType = "DATA_MODIFICATION"
	AuditEventSecurityViolation   AuditEventType = "SECURITY_VIOLATION"
	AuditEventSystemChange       AuditEventType = "SYSTEM_CHANGE"
	AuditEventConfigurationChange AuditEventType = "CONFIGURATION_CHANGE"
)

// AuditSeverity represents the severity level of audit events
type AuditSeverity string

const (
	SeverityLow      AuditSeverity = "LOW"
	SeverityMedium   AuditSeverity = "MEDIUM"
	SeverityHigh     AuditSeverity = "HIGH"
	SeverityCritical AuditSeverity = "CRITICAL"
)

// AuditLog represents a comprehensive audit log entry
type AuditLog struct {
	ID              uint64        `json:"id" db:"id"`
	CorrelationID   string        `json:"correlation_id" db:"correlation_id"`
	UserID          *uint64       `json:"user_id" db:"user_id"`
	Username        *string        `json:"username" db:"username"`
	InstitutionID  uint64         `json:"institution_id" db:"institution_id"`
	EventType       AuditEventType  `json:"event_type" db:"event_type"`
	EntityID        *uint64       `json:"entity_id" db:"entity_id"`
	EntityType      *string        `json:"entity_type" db:"entity_type"`
	EntityName      *string        `json:"entity_name" db:"entity_name"`
	Description     string         `json:"description" db:"description"`
	Severity        AuditSeverity  `json:"severity" db:"severity"`
	IPAddress       string         `json:"ip_address" db:"ip_address"`
	UserAgent       *string        `json:"user_agent" db:"user_agent"`
	OldValues      *string        `json:"old_values" db:"old_values"`
	NewValues      *string        `json:"new_values" db:"new_values"`
	AdditionalData  *string        `json:"additional_data" db:"additional_data"`
	Status          string         `json:"status" db:"status"` // SUCCESS, FAILED, PARTIAL
	ErrorMessage    *string        `json:"error_message" db:"error_message"`
	Duration        *int64         `json:"duration" db:"duration"` // in milliseconds
	Timestamp       time.Time      `json:"timestamp" db:"timestamp"`
	CreatedAt       time.Time      `json:"created_at" db:"created_at"`
}

// AuditFilter represents filtering options for audit logs
type AuditFilter struct {
	UserID         *uint64        `json:"user_id"`
	Username       *string         `json:"username"`
	InstitutionID  *uint64        `json:"institution_id"`
	EventType      *AuditEventType  `json:"event_type"`
	Severity       *AuditSeverity  `json:"severity"`
	EntityType     *string         `json:"entity_type"`
	EntityID       *uint64        `json:"entity_id"`
	IPAddress      *string         `json:"ip_address"`
	StartTime      *time.Time      `json:"start_time"`
	EndTime        *time.Time      `json:"end_time"`
	CorrelationID  *string         `json:"correlation_id"`
	Status         *string         `json:"status"`
	Limit          *int            `json:"limit"`
	Offset         *int            `json:"offset"`
}

// AuditReport represents aggregated audit data for reporting
type AuditReport struct {
	TotalEvents      int64             `json:"total_events"`
	EventsByType     map[string]int64  `json:"events_by_type"`
	EventsBySeverity map[string]int64  `json:"events_by_severity"`
	TopUsers         []UserActivity     `json:"top_users"`
	TopEntities      []EntityActivity  `json:"top_entities"`
	TimeRange        TimeRange         `json:"time_range"`
	GeneratedAt      time.Time          `json:"generated_at"`
}

// UserActivity represents user activity summary
type UserActivity struct {
	UserID       uint64 `json:"user_id"`
	Username     string  `json:"username"`
	EventCount   int64   `json:"event_count"`
	LastActivity time.Time `json:"last_activity"`
}

// EntityActivity represents entity activity summary
type EntityActivity struct {
	EntityType   string  `json:"entity_type"`
	EntityID    uint64  `json:"entity_id"`
	EntityName  string  `json:"entity_name"`
	EventCount  int64   `json:"event_count"`
	LastAccess  time.Time `json:"last_access"`
}

// TimeRange represents a time period
type TimeRange struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}
