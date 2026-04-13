package audit

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// generateCorrelationID creates a unique correlation ID for tracking
func generateCorrelationID() string {
	return uuid.New().String()[:8]
}

// LogAuditEvent logs an audit event with correlation tracking
func (s *Service) LogAuditEvent(ctx context.Context, event AuditLog) error {
	if event.CorrelationID == "" {
		event.CorrelationID = generateCorrelationID()
	}
	
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	
	return s.repo.CreateAuditLog(&event)
}

// LogLogin logs user login events
func (s *Service) LogLogin(ctx context.Context, userID uint64, username, ipAddress, userAgent string) error {
	event := AuditLog{
		CorrelationID: generateCorrelationID(),
		UserID:       &userID,
		Username:      &username,
		EventType:     AuditEventLogin,
		Description:   fmt.Sprintf("User %s logged in from IP %s", username, ipAddress),
		Severity:      SeverityLow,
		IPAddress:     ipAddress,
		UserAgent:     &userAgent,
		Status:        "SUCCESS",
		Timestamp:     time.Now(),
	}
	
	return s.repo.CreateAuditLog(&event)
}

// LogLogout logs user logout events
func (s *Service) LogLogout(ctx context.Context, userID uint64, username, ipAddress, userAgent string) error {
	event := AuditLog{
		CorrelationID: generateCorrelationID(),
		UserID:       &userID,
		Username:      &username,
		EventType:     AuditEventLogout,
		Description:   fmt.Sprintf("User %s logged out from IP %s", username, ipAddress),
		Severity:      SeverityLow,
		IPAddress:     ipAddress,
		UserAgent:     &userAgent,
		Status:        "SUCCESS",
		Timestamp:     time.Now(),
	}
	
	return s.repo.CreateAuditLog(&event)
}

// LogDataAccess logs data access events
func (s *Service) LogDataAccess(ctx context.Context, userID uint64, username, entityType string, entityID uint64, entityName string, ipAddress string) error {
	event := AuditLog{
		CorrelationID: generateCorrelationID(),
		UserID:       &userID,
		Username:      &username,
		EventType:     AuditEventView,
		EntityID:      &entityID,
		EntityType:    &entityType,
		EntityName:    &entityName,
		Description:   fmt.Sprintf("User %s accessed %s: %s", username, entityType, entityName),
		Severity:      SeverityLow,
		IPAddress:     ipAddress,
		Status:        "SUCCESS",
		Timestamp:     time.Now(),
	}
	
	return s.repo.CreateAuditLog(&event)
}

// LogDataModification logs data modification events
func (s *Service) LogDataModification(ctx context.Context, userID uint64, username, entityType string, entityID uint64, entityName string, oldValues, newValues string, ipAddress string) error {
	event := AuditLog{
		CorrelationID: generateCorrelationID(),
		UserID:       &userID,
		Username:      &username,
		EventType:     AuditEventDataModification,
		EntityID:      &entityID,
		EntityType:    &entityType,
		EntityName:    &entityName,
		Description:   fmt.Sprintf("User %s modified %s: %s", username, entityType, entityName),
		OldValues:     &oldValues,
		NewValues:     &newValues,
		Severity:      SeverityMedium,
		IPAddress:     ipAddress,
		Status:        "SUCCESS",
		Timestamp:     time.Now(),
	}
	
	return s.repo.CreateAuditLog(&event)
}

// LogFileAccess logs file access/download events
func (s *Service) LogFileAccess(ctx context.Context, userID uint64, username, fileID uint64, fileName string, ipAddress string) error {
	event := AuditLog{
		CorrelationID: generateCorrelationID(),
		UserID:       &userID,
		Username:      &username,
		EventType:     AuditEventDownload,
		EntityID:      &fileID,
		EntityType:    stringPtr("file"),
		EntityName:    &fileName,
		Description:   fmt.Sprintf("User %s downloaded file: %s", username, fileName),
		Severity:      SeverityLow,
		IPAddress:     ipAddress,
		Status:        "SUCCESS",
		Timestamp:     time.Now(),
	}
	
	return s.repo.CreateAuditLog(&event)
}

// LogSecurityViolation logs security violation events
func (s *Service) LogSecurityViolation(ctx context.Context, userID uint64, username, violationType, description, ipAddress string) error {
	event := AuditLog{
		CorrelationID: generateCorrelationID(),
		UserID:       &userID,
		Username:      &username,
		EventType:     AuditEventSecurityViolation,
		Description:   fmt.Sprintf("Security violation by %s: %s - %s", username, violationType, description),
		Severity:      SeverityHigh,
		IPAddress:     ipAddress,
		Status:        "SUCCESS",
		Timestamp:     time.Now(),
	}
	
	return s.repo.CreateAuditLog(&event)
}

// LogAccessDenied logs access denied events
func (s *Service) LogAccessDenied(ctx context.Context, userID uint64, username, resource, reason, ipAddress string) error {
	event := AuditLog{
		CorrelationID: generateCorrelationID(),
		UserID:       &userID,
		Username:      &username,
		EventType:     AuditEventAccessDenied,
		Description:   fmt.Sprintf("Access denied for %s: %s", username, reason),
		Severity:      SeverityMedium,
		IPAddress:     ipAddress,
		Status:        "SUCCESS",
		Timestamp:     time.Now(),
	}
	
	return s.repo.CreateAuditLog(&event)
}

// GetAuditLogs retrieves audit logs with filtering
func (s *Service) GetAuditLogs(ctx context.Context, filter *AuditFilter) ([]*AuditLog, error) {
	return s.repo.GetAuditLogs(filter)
}

// GetAuditReport generates audit report
func (s *Service) GetAuditReport(ctx context.Context, institutionID uint64, startTime, endTime time.Time) (*AuditReport, error) {
	return s.repo.GetAuditReport(institutionID, startTime, endTime)
}

// Helper function
func stringPtr(s string) *string {
	return &s
}
