package cases

import (
	"crypto/sha256"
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

// Case Sequence Management
func (r *Repository) GetNextCaseNumber(institutionID uint64) (string, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// Get or create sequence for this institution
	query := `
		SELECT id, current_value, prefix, year_suffix 
		FROM case_sequences 
		WHERE institution_id = ? AND sequence_type = 'case'
		FOR UPDATE
	`
	
	var seq CaseSequence
	err = tx.QueryRow(query, institutionID).Scan(&seq.ID, &seq.CurrentValue, &seq.Prefix, &seq.YearSuffix)
	if err != nil {
		if err == sql.ErrNoRows {
			// Create new sequence
			insertQuery := `
				INSERT INTO case_sequences (institution_id, sequence_type, prefix, year_suffix, current_value)
				VALUES (?, 'case', 'CASE', true, 1)
			`
			result, err := tx.Exec(insertQuery, institutionID)
			if err != nil {
				return "", fmt.Errorf("failed to create case sequence: %w", err)
			}
			
			id, err := result.LastInsertId()
			if err != nil {
				return "", err
			}
			
			seq.ID = uint64(id)
			seq.CurrentValue = 1
			seq.Prefix = "CASE"
			seq.YearSuffix = true
		} else {
			return "", fmt.Errorf("failed to get case sequence: %w", err)
		}
	}

	// Increment sequence
	newValue := seq.CurrentValue + 1
	updateQuery := `UPDATE case_sequences SET current_value = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err = tx.Exec(updateQuery, newValue, seq.ID)
	if err != nil {
		return "", fmt.Errorf("failed to update case sequence: %w", err)
	}

	// Generate case number
	caseNumber := seq.Prefix
	if seq.YearSuffix {
		caseNumber += fmt.Sprintf("-%d", time.Now().Year())
	}
	caseNumber += fmt.Sprintf("-%06d", seq.CurrentValue)

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return caseNumber, nil
}

// Case Operations
func (r *Repository) CreateCase(case_ *Case) error {
	query := `
		INSERT INTO cases (institution_id, department_id, team_id, case_number, title, description,
			case_type, priority, status, client_id, assigned_to, assigned_by, assigned_at,
			due_date, estimated_completion_date, tags, custom_fields, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, case_.InstitutionID, case_.DepartmentID, case_.TeamID,
		case_.CaseNumber, case_.Title, case_.Description, case_.CaseType, case_.Priority,
		case_.Status, case_.ClientID, case_.AssignedTo, case_.AssignedBy, case_.AssignedAt,
		case_.DueDate, case_.EstimatedCompletionDate, case_.Tags, case_.CustomFields,
		case_.CreatedBy, case_.UpdatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	case_.ID = uint64(id)
	return nil
}

func (r *Repository) GetCase(id uint64, institutionID uint64) (*Case, error) {
	query := `
		SELECT id, institution_id, department_id, team_id, case_number, title, description,
			case_type, priority, status, client_id, assigned_to, assigned_by, assigned_at,
			due_date, estimated_completion_date, actual_completion_date, tags, custom_fields,
			created_at, created_by, updated_at, updated_by, deleted_at
		FROM cases 
		WHERE id = ? AND institution_id = ? AND deleted_at IS NULL
	`
	
	case_ := &Case{}
	err := r.db.QueryRow(query, id, institutionID).Scan(
		&case_.ID, &case_.InstitutionID, &case_.DepartmentID, &case_.TeamID,
		&case_.CaseNumber, &case_.Title, &case_.Description, &case_.CaseType,
		&case_.Priority, &case_.Status, &case_.ClientID, &case_.AssignedTo,
		&case_.AssignedBy, &case_.AssignedAt, &case_.DueDate,
		&case_.EstimatedCompletionDate, &case_.ActualCompletionDate, &case_.Tags,
		&case_.CustomFields, &case_.CreatedAt, &case_.CreatedBy, &case_.UpdatedAt,
		&case_.UpdatedBy, &case_.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return case_, nil
}

func (r *Repository) UpdateCase(case_ *Case) error {
	query := `
		UPDATE cases SET 
			department_id = ?, team_id = ?, title = ?, description = ?, case_type = ?,
			priority = ?, status = ?, client_id = ?, assigned_to = ?, assigned_by = ?,
			assigned_at = ?, due_date = ?, estimated_completion_date = ?, tags = ?,
			custom_fields = ?, updated_at = CURRENT_TIMESTAMP, updated_by = ?
		WHERE id = ? AND institution_id = ?
	`
	
	_, err := r.db.Exec(query, case_.DepartmentID, case_.TeamID, case_.Title, case_.Description,
		case_.CaseType, case_.Priority, case_.Status, case_.ClientID, case_.AssignedTo,
		case_.AssignedBy, case_.AssignedAt, case_.DueDate, case_.EstimatedCompletionDate,
		case_.Tags, case_.CustomFields, case_.UpdatedBy, case_.ID, case_.InstitutionID)
	return err
}

func (r *Repository) SearchCases(req *CaseSearchRequest, institutionID uint64, limit, offset int) ([]*Case, int64, error) {
	whereConditions := []string{"institution_id = ?", "deleted_at IS NULL"}
	args := []interface{}{institutionID}
	
	if req.Status != "" {
		whereConditions = append(whereConditions, "status = ?")
		args = append(args, req.Status)
	}
	if req.CaseType != "" {
		whereConditions = append(whereConditions, "case_type = ?")
		args = append(args, req.CaseType)
	}
	if req.Priority != "" {
		whereConditions = append(whereConditions, "priority = ?")
		args = append(args, req.Priority)
	}
	if req.ClientID != nil {
		whereConditions = append(whereConditions, "client_id = ?")
		args = append(args, *req.ClientID)
	}
	if req.AssignedTo != nil {
		whereConditions = append(whereConditions, "assigned_to = ?")
		args = append(args, *req.AssignedTo)
	}
	if req.CreatedAfter != nil {
		whereConditions = append(whereConditions, "created_at >= ?")
		args = append(args, *req.CreatedAfter)
	}
	if req.CreatedBefore != nil {
		whereConditions = append(whereConditions, "created_at <= ?")
		args = append(args, *req.CreatedBefore)
	}
	if req.DueAfter != nil {
		whereConditions = append(whereConditions, "due_date >= ?")
		args = append(args, *req.DueAfter)
	}
	if req.DueBefore != nil {
		whereConditions = append(whereConditions, "due_date <= ?")
		args = append(args, *req.DueBefore)
	}
	if req.Tags != "" {
		whereConditions = append(whereConditions, "tags LIKE ?")
		args = append(args, "%"+req.Tags+"%")
	}
	if req.SearchText != "" {
		whereConditions = append(whereConditions, "(title LIKE ? OR description LIKE ?)")
		args = append(args, "%"+req.SearchText+"%", "%"+req.SearchText+"%")
	}
	
	whereClause := strings.Join(whereConditions, " AND ")
	
	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM cases WHERE %s", whereClause)
	var totalCount int64
	err := r.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}
	
	// Get cases
	query := fmt.Sprintf(`
		SELECT id, institution_id, department_id, team_id, case_number, title, description,
			case_type, priority, status, client_id, assigned_to, assigned_by, assigned_at,
			due_date, estimated_completion_date, actual_completion_date, tags, custom_fields,
			created_at, created_by, updated_at, updated_by, deleted_at
		FROM cases 
		WHERE %s 
		ORDER BY created_at DESC 
		LIMIT ? OFFSET ?
	`, whereClause)
	
	args = append(args, limit, offset)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var cases []*Case
	for rows.Next() {
		case_ := &Case{}
		err := rows.Scan(
			&case_.ID, &case_.InstitutionID, &case_.DepartmentID, &case_.TeamID,
			&case_.CaseNumber, &case_.Title, &case_.Description, &case_.CaseType,
			&case_.Priority, &case_.Status, &case_.ClientID, &case_.AssignedTo,
			&case_.AssignedBy, &case_.AssignedAt, &case_.DueDate,
			&case_.EstimatedCompletionDate, &case_.ActualCompletionDate, &case_.Tags,
			&case_.CustomFields, &case_.CreatedAt, &case_.CreatedBy, &case_.UpdatedAt,
			&case_.UpdatedBy, &case_.DeletedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		cases = append(cases, case_)
	}
	
	return cases, totalCount, nil
}

// Duplicate Guard
func (r *Repository) CheckDuplicate(title, description string, clientID *uint64, caseType string, institutionID uint64) (*DuplicateCheckResponse, error) {
	titleHash := fmt.Sprintf("%x", sha256.Sum256([]byte(title)))
	var descriptionHash *string
	if description != "" {
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(description)))
		descriptionHash = &hash
	}
	
	// Check existing duplicate guard records
	query := `
		SELECT id, blocked_until, case_id 
		FROM case_duplicate_guard 
		WHERE institution_id = ? AND title_hash = ? 
		AND (description_hash IS NULL OR description_hash = ?)
		AND blocked_until > NOW()
	`
	
	var guard CaseDuplicateGuard
	err := r.db.QueryRow(query, institutionID, titleHash, descriptionHash).Scan(&guard.ID, &guard.BlockedUntil, &guard.CaseID)
	if err == nil {
		// Found active duplicate guard
		return &DuplicateCheckResponse{
			IsDuplicate:  true,
			BlockedUntil: &guard.BlockedUntil,
		}, nil
	}
	
	// Check for similar cases (same title, client, and type within last 30 days)
	similarQuery := `
		SELECT id, case_number, title, description, case_type, status, created_at
		FROM cases 
		WHERE institution_id = ? AND title = ? AND client_id = ? AND case_type = ?
		AND created_at > DATE_SUB(NOW(), INTERVAL 30 DAY)
		AND deleted_at IS NULL
	`
	
	args := []interface{}{institutionID, title}
	if clientID != nil {
		similarQuery += " AND client_id = ?"
		args = append(args, *clientID)
	} else {
		similarQuery += " AND client_id IS NULL"
	}
	args = append(args, caseType)
	
	rows, err := r.db.Query(similarQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var similarCases []*Case
	for rows.Next() {
		case_ := &Case{}
		err := rows.Scan(
			&case_.ID, &case_.CaseNumber, &case_.Title, &case_.Description,
			&case_.CaseType, &case_.Status, &case_.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		similarCases = append(similarCases, case_)
	}
	
	return &DuplicateCheckResponse{
		IsDuplicate:  len(similarCases) > 0,
		SimilarCases: similarCases,
	}, nil
}

func (r *Repository) CreateDuplicateGuard(guard *CaseDuplicateGuard) error {
	query := `
		INSERT INTO case_duplicate_guard (institution_id, title_hash, description_hash,
			client_id, case_type, blocked_until, case_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.Exec(query, guard.InstitutionID, guard.TitleHash, guard.DescriptionHash,
		guard.ClientID, guard.CaseType, guard.BlockedUntil, guard.CaseID)
	return err
}

// Assignment Management
func (r *Repository) CreateAssignment(assignment *CaseAssignment) error {
	query := `
		INSERT INTO case_assignments (case_id, user_id, assigned_by, assigned_at,
			assignment_reason, notes)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, assignment.CaseID, assignment.UserID, assignment.AssignedBy,
		assignment.AssignedAt, assignment.AssignmentReason, assignment.Notes)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	assignment.ID = uint64(id)
	return nil
}

func (r *Repository) UnassignCase(caseID, userID uint64, unassignedBy uint64) error {
	query := `
		UPDATE case_assignments 
		SET unassigned_at = CURRENT_TIMESTAMP, unassigned_by = ?
		WHERE case_id = ? AND user_id = ? AND unassigned_at IS NULL
	`
	
	_, err := r.db.Exec(query, unassignedBy, caseID, userID)
	return err
}

func (r *Repository) GetCaseAssignments(caseID uint64) ([]*CaseAssignment, error) {
	query := `
		SELECT id, case_id, user_id, assigned_by, assigned_at, unassigned_at,
			unassigned_by, assignment_reason, notes
		FROM case_assignments 
		WHERE case_id = ? 
		ORDER BY assigned_at DESC
	`
	
	rows, err := r.db.Query(query, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var assignments []*CaseAssignment
	for rows.Next() {
		assignment := &CaseAssignment{}
		err := rows.Scan(
			&assignment.ID, &assignment.CaseID, &assignment.UserID, &assignment.AssignedBy,
			&assignment.AssignedAt, &assignment.UnassignedAt, &assignment.UnassignedBy,
			&assignment.AssignmentReason, &assignment.Notes,
		)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	
	return assignments, nil
}

// Status History
func (r *Repository) CreateStatusHistory(history *CaseStatusHistory) error {
	query := `
		INSERT INTO case_status_history (case_id, old_status, new_status, changed_by, reason)
		VALUES (?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, history.CaseID, history.OldStatus, history.NewStatus,
		history.ChangedBy, history.Reason)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	history.ID = uint64(id)
	return nil
}

func (r *Repository) GetCaseStatusHistory(caseID uint64) ([]*CaseStatusHistory, error) {
	query := `
		SELECT id, case_id, old_status, new_status, changed_by, changed_at, reason
		FROM case_status_history 
		WHERE case_id = ? 
		ORDER BY changed_at DESC
	`
	
	rows, err := r.db.Query(query, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var history []*CaseStatusHistory
	for rows.Next() {
		h := &CaseStatusHistory{}
		err := rows.Scan(
			&h.ID, &h.CaseID, &h.OldStatus, &h.NewStatus, &h.ChangedBy,
			&h.ChangedAt, &h.Reason,
		)
		if err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	
	return history, nil
}

// Processing Records
func (r *Repository) CreateProcessingRecord(record *CaseProcessingRecord) error {
	query := `
		INSERT INTO case_processing_records (case_id, processing_type, processing_stage,
			description, status, processing_data, max_retries, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, record.CaseID, record.ProcessingType, record.ProcessingStage,
		record.Description, record.Status, record.ProcessingData, record.MaxRetries, record.CreatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	record.ID = uint64(id)
	return nil
}

func (r *Repository) UpdateProcessingRecord(record *CaseProcessingRecord) error {
	query := `
		UPDATE case_processing_records SET 
			status = ?, started_at = ?, completed_at = ?, processed_by = ?,
			error_message = ?, retry_count = ?, next_retry_at = ?,
			updated_at = CURRENT_TIMESTAMP, updated_by = ?
		WHERE id = ?
	`
	
	_, err := r.db.Exec(query, record.Status, record.StartedAt, record.CompletedAt,
		record.ProcessedBy, record.ErrorMessage, record.RetryCount, record.NextRetryAt,
		record.UpdatedBy, record.ID)
	return err
}

func (r *Repository) GetCaseProcessingRecords(caseID uint64) ([]*CaseProcessingRecord, error) {
	query := `
		SELECT id, case_id, processing_type, processing_stage, description, status,
			started_at, completed_at, processed_by, processing_data, error_message,
			retry_count, max_retries, next_retry_at, created_at, created_by,
			updated_at, updated_by
		FROM case_processing_records 
		WHERE case_id = ? 
		ORDER BY created_at DESC
	`
	
	rows, err := r.db.Query(query, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var records []*CaseProcessingRecord
	for rows.Next() {
		record := &CaseProcessingRecord{}
		err := rows.Scan(
			&record.ID, &record.CaseID, &record.ProcessingType, &record.ProcessingStage,
			&record.Description, &record.Status, &record.StartedAt, &record.CompletedAt,
			&record.ProcessedBy, &record.ProcessingData, &record.ErrorMessage,
			&record.RetryCount, &record.MaxRetries, &record.NextRetryAt,
			&record.CreatedAt, &record.CreatedBy, &record.UpdatedAt, &record.UpdatedBy,
		)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	
	return records, nil
}

// Fees
func (r *Repository) CreateCaseFee(fee *CaseFee) error {
	query := `
		INSERT INTO case_fees (institution_id, department_id, team_id, case_id, fee_type,
			fee_description, amount, currency, fee_date, status, client_id, supplier_id,
			invoice_number, payment_reference, notes, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, fee.InstitutionID, fee.DepartmentID, fee.TeamID,
		fee.CaseID, fee.FeeType, fee.FeeDescription, fee.Amount, fee.Currency,
		fee.FeeDate, fee.Status, fee.ClientID, fee.SupplierID, fee.InvoiceNumber,
		fee.PaymentReference, fee.Notes, fee.CreatedBy, fee.UpdatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	fee.ID = uint64(id)
	return nil
}

func (r *Repository) GetCaseFees(caseID uint64) ([]*CaseFee, error) {
	query := `
		SELECT id, institution_id, department_id, team_id, case_id, fee_type,
			fee_description, amount, currency, fee_date, status, client_id, supplier_id,
			invoice_number, payment_reference, notes, created_at, created_by,
			updated_at, updated_by
		FROM case_fees 
		WHERE case_id = ? 
		ORDER BY fee_date DESC
	`
	
	rows, err := r.db.Query(query, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var fees []*CaseFee
	for rows.Next() {
		fee := &CaseFee{}
		err := rows.Scan(
			&fee.ID, &fee.InstitutionID, &fee.DepartmentID, &fee.TeamID,
			&fee.CaseID, &fee.FeeType, &fee.FeeDescription, &fee.Amount,
			&fee.Currency, &fee.FeeDate, &fee.Status, &fee.ClientID,
			&fee.SupplierID, &fee.InvoiceNumber, &fee.PaymentReference,
			&fee.Notes, &fee.CreatedAt, &fee.CreatedBy, &fee.UpdatedAt,
			&fee.UpdatedBy,
		)
		if err != nil {
			return nil, err
		}
		fees = append(fees, fee)
	}
	
	return fees, nil
}

// Comments
func (r *Repository) CreateCaseComment(comment *CaseComment) error {
	query := `
		INSERT INTO case_comments (case_id, user_id, comment_text, comment_type,
			is_internal, parent_comment_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, comment.CaseID, comment.UserID, comment.CommentText,
		comment.CommentType, comment.IsInternal, comment.ParentCommentID)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	comment.ID = uint64(id)
	return nil
}

func (r *Repository) GetCaseComments(caseID uint64, includeInternal bool) ([]*CaseComment, error) {
	query := `
		SELECT id, case_id, user_id, comment_text, comment_type, is_internal,
			parent_comment_id, created_at, updated_at
		FROM case_comments 
		WHERE case_id = ?
	`
	args := []interface{}{caseID}
	
	if !includeInternal {
		query += " AND is_internal = false"
	}
	
	query += " ORDER BY created_at ASC"
	
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var comments []*CaseComment
	for rows.Next() {
		comment := &CaseComment{}
		err := rows.Scan(
			&comment.ID, &comment.CaseID, &comment.UserID, &comment.CommentText,
			&comment.CommentType, &comment.IsInternal, &comment.ParentCommentID,
			&comment.CreatedAt, &comment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	
	return comments, nil
}

// Statistics
func (r *Repository) GetCaseStats(institutionID uint64, userID uint64) (*CaseStats, error) {
	stats := &CaseStats{}
	
	// Total cases
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND deleted_at IS NULL
	`, institutionID).Scan(&stats.TotalCases)
	if err != nil {
		return nil, err
	}
	
	// Open cases
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND status IN ('open', 'in_progress', 'under_review') AND deleted_at IS NULL
	`, institutionID).Scan(&stats.OpenCases)
	if err != nil {
		return nil, err
	}
	
	// Closed cases
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND status = 'closed' AND deleted_at IS NULL
	`, institutionID).Scan(&stats.ClosedCases)
	if err != nil {
		return nil, err
	}
	
	// Overdue cases
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND due_date < NOW() AND status NOT IN ('closed', 'cancelled') AND deleted_at IS NULL
	`, institutionID).Scan(&stats.OverdueCases)
	if err != nil {
		return nil, err
	}
	
	// My cases
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND assigned_to = ? AND deleted_at IS NULL
	`, institutionID, userID).Scan(&stats.MyCases)
	if err != nil {
		return nil, err
	}
	
	// Unassigned cases
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND assigned_to IS NULL AND status NOT IN ('closed', 'cancelled') AND deleted_at IS NULL
	`, institutionID).Scan(&stats.UnassignedCases)
	if err != nil {
		return nil, err
	}
	
	// Cases this week
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY) AND deleted_at IS NULL
	`, institutionID).Scan(&stats.CasesThisWeek)
	if err != nil {
		return nil, err
	}
	
	// Cases this month
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM cases 
		WHERE institution_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY) AND deleted_at IS NULL
	`, institutionID).Scan(&stats.CasesThisMonth)
	if err != nil {
		return nil, err
	}
	
	return stats, nil
}
