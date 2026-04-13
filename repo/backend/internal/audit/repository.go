package audit

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateAuditLog creates a new audit log entry
func (r *Repository) CreateAuditLog(log *AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			correlation_id, user_id, username, institution_id, event_type, entity_id, entity_type,
			entity_name, description, severity, ip_address, user_agent, old_values, new_values,
			additional_data, status, error_message, duration, timestamp
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.Exec(query,
		log.CorrelationID,
		log.UserID,
		log.Username,
		log.InstitutionID,
		log.EventType,
		log.EntityID,
		log.EntityType,
		log.EntityName,
		log.Description,
		log.Severity,
		log.IPAddress,
		log.UserAgent,
		log.OldValues,
		log.NewValues,
		log.AdditionalData,
		log.Status,
		log.ErrorMessage,
		log.Duration,
		log.Timestamp,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}
	
	return nil
}

// GetAuditLogs retrieves audit logs with filtering and pagination
func (r *Repository) GetAuditLogs(filter *AuditFilter) ([]*AuditLog, error) {
	var logs []*AuditLog
	var conditions []string
	var args []interface{}
	
	// Build WHERE conditions
	if filter.UserID != nil {
		conditions = append(conditions, "user_id = ?")
		args = append(args, *filter.UserID)
	}
	if filter.Username != nil {
		conditions = append(conditions, "username LIKE ?")
		args = append(args, "%"+*filter.Username+"%")
	}
	if filter.InstitutionID != nil {
		conditions = append(conditions, "institution_id = ?")
		args = append(args, *filter.InstitutionID)
	}
	if filter.EventType != nil {
		conditions = append(conditions, "event_type = ?")
		args = append(args, *filter.EventType)
	}
	if filter.Severity != nil {
		conditions = append(conditions, "severity = ?")
		args = append(args, *filter.Severity)
	}
	if filter.EntityType != nil {
		conditions = append(conditions, "entity_type = ?")
		args = append(args, *filter.EntityType)
	}
	if filter.EntityID != nil {
		conditions = append(conditions, "entity_id = ?")
		args = append(args, *filter.EntityID)
	}
	if filter.IPAddress != nil {
		conditions = append(conditions, "ip_address = ?")
		args = append(args, *filter.IPAddress)
	}
	if filter.CorrelationID != nil {
		conditions = append(conditions, "correlation_id = ?")
		args = append(args, *filter.CorrelationID)
	}
	if filter.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *filter.Status)
	}
	if filter.StartTime != nil {
		conditions = append(conditions, "timestamp >= ?")
		args = append(args, *filter.StartTime)
	}
	if filter.EndTime != nil {
		conditions = append(conditions, "timestamp <= ?")
		args = append(args, *filter.EndTime)
	}
	
	// Build query
	query := `
		SELECT id, correlation_id, user_id, username, institution_id, event_type, entity_id, entity_type,
			   entity_name, description, severity, ip_address, user_agent, old_values, new_values,
			   additional_data, status, error_message, duration, timestamp, created_at
		FROM audit_logs
	`
	
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	
	query += " ORDER BY timestamp DESC"
	
	// Add pagination
	if filter.Limit != nil {
		query += " LIMIT ?"
		args = append(args, *filter.Limit)
	}
	if filter.Offset != nil {
		query += " OFFSET ?"
		args = append(args, *filter.Offset)
	}
	
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()
	
	for rows.Next() {
		var log AuditLog
		var oldValues, newValues, additionalData, userAgent, errorMessage *string
		var duration *int64
		var userID *uint64
		var entityID *uint64
		
		err := rows.Scan(
			&log.ID, &log.CorrelationID, &userID, &log.Username, &log.InstitutionID,
			&log.EventType, &entityID, &log.EntityType, &log.EntityName,
			&log.Description, &log.Severity, &log.IPAddress, &userAgent,
			&oldValues, &newValues, &additionalData, &log.Status,
			&errorMessage, &duration, &log.Timestamp, &log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}
		
		log.UserID = userID
		log.EntityID = entityID
		log.OldValues = oldValues
		log.NewValues = newValues
		log.AdditionalData = additionalData
		log.UserAgent = userAgent
		log.ErrorMessage = errorMessage
		log.Duration = duration
		
		logs = append(logs, &log)
	}
	
	return logs, nil
}

// GetAuditReport generates aggregated audit report
func (r *Repository) GetAuditReport(institutionID uint64, startTime, endTime time.Time) (*AuditReport, error) {
	query := `
		SELECT 
			COUNT(*) as total_events,
			event_type,
			severity
		FROM audit_logs 
		WHERE institution_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY event_type, severity
	`
	
	rows, err := r.db.Query(query, institutionID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to generate audit report: %w", err)
	}
	defer rows.Close()
	
	report := &AuditReport{
		EventsByType:     make(map[string]int64),
		EventsBySeverity: make(map[string]int64),
		TimeRange: TimeRange{
			StartTime: startTime,
			EndTime:   endTime,
		},
		GeneratedAt: time.Now(),
	}
	
	var totalEvents int64
	for rows.Next() {
		var eventType, severity string
		var count int64
		
		err := rows.Scan(&count, &eventType, &severity)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit report: %w", err)
		}
		
		totalEvents += count
		report.EventsByType[eventType] += count
		report.EventsBySeverity[severity] += count
	}
	
	report.TotalEvents = totalEvents
	
	// Get top users and entities
	topUsers, err := r.getTopUsers(institutionID, startTime, endTime, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get top users: %w", err)
	}
	report.TopUsers = topUsers
	
	topEntities, err := r.getTopEntities(institutionID, startTime, endTime, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get top entities: %w", err)
	}
	report.TopEntities = topEntities
	
	return report, nil
}

// getTopUsers retrieves top active users within time range
func (r *Repository) getTopUsers(institutionID uint64, startTime, endTime time.Time, limit int) ([]UserActivity, error) {
	query := `
		SELECT user_id, username, COUNT(*) as event_count, MAX(timestamp) as last_activity
		FROM audit_logs 
		WHERE institution_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY user_id, username 
		ORDER BY event_count DESC 
		LIMIT ?
	`
	
	rows, err := r.db.Query(query, institutionID, startTime, endTime, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top users: %w", err)
	}
	defer rows.Close()
	
	var activities []UserActivity
	for rows.Next() {
		var activity UserActivity
		err := rows.Scan(&activity.UserID, &activity.Username, &activity.EventCount, &activity.LastActivity)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user activity: %w", err)
		}
		activities = append(activities, activity)
	}
	
	return activities, nil
}

// getTopEntities retrieves top accessed entities within time range
func (r *Repository) getTopEntities(institutionID uint64, startTime, endTime time.Time, limit int) ([]EntityActivity, error) {
	query := `
		SELECT entity_type, entity_id, entity_name, COUNT(*) as event_count, MAX(timestamp) as last_access
		FROM audit_logs 
		WHERE institution_id = ? AND timestamp BETWEEN ? AND ? AND entity_type IS NOT NULL
		GROUP BY entity_type, entity_id, entity_name 
		ORDER BY event_count DESC 
		LIMIT ?
	`
	
	rows, err := r.db.Query(query, institutionID, startTime, endTime, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top entities: %w", err)
	}
	defer rows.Close()
	
	var activities []EntityActivity
	for rows.Next() {
		var activity EntityActivity
		err := rows.Scan(&activity.EntityType, &activity.EntityID, &activity.EntityName, &activity.EventCount, &activity.LastAccess)
		if err != nil {
			return nil, fmt.Errorf("failed to scan entity activity: %w", err)
		}
		activities = append(activities, activity)
	}
	
	return activities, nil
}
