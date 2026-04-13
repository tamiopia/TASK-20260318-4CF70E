package cases

import (
	"errors"
	"fmt"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Case Management
func (s *Service) CreateCase(req *CreateCaseRequest, institutionID, userID uint64) (*Case, error) {
	// Check for duplicate submissions
	duplicateCheck, err := s.repo.CheckDuplicate(req.Title, req.Description, req.ClientID, req.CaseType, institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to check for duplicates: %w", err)
	}
	
	if duplicateCheck.IsDuplicate && duplicateCheck.BlockedUntil != nil && duplicateCheck.BlockedUntil.After(time.Now()) {
		return nil, fmt.Errorf("duplicate submission blocked until %s", duplicateCheck.BlockedUntil.Format(time.RFC3339))
	}
	
	// Generate case number
	caseNumber, err := s.repo.GetNextCaseNumber(institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate case number: %w", err)
	}
	
	case_ := &Case{
		InstitutionID:          institutionID,
		CaseNumber:             caseNumber,
		Title:                  req.Title,
		Description:            req.Description,
		CaseType:               req.CaseType,
		Priority:               req.Priority,
		Status:                 "draft",
		ClientID:               req.ClientID,
		DueDate:                req.DueDate,
		EstimatedCompletionDate: req.EstimatedCompletionDate,
		Tags:                   req.Tags,
		CustomFields:           req.CustomFields,
		CreatedBy:              userID,
		UpdatedBy:              userID,
	}
	
	if err := s.repo.CreateCase(case_); err != nil {
		return nil, fmt.Errorf("failed to create case: %w", err)
	}
	
	// Create duplicate guard record (5-minute block)
	guard := &CaseDuplicateGuard{
		InstitutionID: institutionID,
		TitleHash:     req.Title,
		ClientID:      req.ClientID,
		CaseType:      req.CaseType,
		BlockedUntil:  time.Now().Add(5 * time.Minute),
		CaseID:        &case_.ID,
	}
	
	if err := s.repo.CreateDuplicateGuard(guard); err != nil {
		// Log error but don't fail the case creation
		fmt.Printf("Warning: failed to create duplicate guard: %v\n", err)
	}
	
	return case_, nil
}

func (s *Service) GetCase(id uint64, institutionID uint64) (*Case, error) {
	return s.repo.GetCase(id, institutionID)
}

func (s *Service) UpdateCase(id uint64, req *UpdateCaseRequest, institutionID, userID uint64) (*Case, error) {
	case_, err := s.repo.GetCase(id, institutionID)
	if err != nil {
		return nil, fmt.Errorf("case not found: %w", err)
	}
	
	// Update fields if provided
	if req.Title != "" {
		case_.Title = req.Title
	}
	if req.Description != "" {
		case_.Description = req.Description
	}
	if req.CaseType != "" {
		case_.CaseType = req.CaseType
	}
	if req.Priority != "" {
		case_.Priority = req.Priority
	}
	if req.ClientID != nil {
		case_.ClientID = req.ClientID
	}
	if req.DueDate != nil {
		case_.DueDate = req.DueDate
	}
	if req.EstimatedCompletionDate != nil {
		case_.EstimatedCompletionDate = req.EstimatedCompletionDate
	}
	if req.Tags != "" {
		case_.Tags = req.Tags
	}
	if req.CustomFields != "" {
		case_.CustomFields = req.CustomFields
	}
	
	case_.UpdatedBy = userID
	
	if err := s.repo.UpdateCase(case_); err != nil {
		return nil, fmt.Errorf("failed to update case: %w", err)
	}
	
	return case_, nil
}

func (s *Service) SearchCases(req *CaseSearchRequest, institutionID uint64, limit, offset int) (*CaseSearchResponse, error) {
	cases, totalCount, err := s.repo.SearchCases(req, institutionID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search cases: %w", err)
	}
	
	hasMore := int64(offset+limit) < totalCount
	nextOffset := offset + limit
	
	return &CaseSearchResponse{
		Cases:      cases,
		TotalCount: totalCount,
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}, nil
}

func (s *Service) DeleteCase(id uint64, institutionID, userID uint64) error {
	case_, err := s.repo.GetCase(id, institutionID)
	if err != nil {
		return fmt.Errorf("case not found: %w", err)
	}
	
	// Soft delete
	now := time.Now()
	case_.DeletedAt = &now
	case_.UpdatedBy = userID
	
	return s.repo.UpdateCase(case_)
}

// Assignment Management
func (s *Service) AssignCase(caseID uint64, req *AssignCaseRequest, institutionID, userID uint64) error {
	case_, err := s.repo.GetCase(caseID, institutionID)
	if err != nil {
		return fmt.Errorf("case not found: %w", err)
	}
	
	// Unassign current user if assigned
	if case_.AssignedTo != nil {
		if err := s.repo.UnassignCase(caseID, *case_.AssignedTo, userID); err != nil {
			return fmt.Errorf("failed to unassign current user: %w", err)
		}
	}
	
	// Create new assignment
	now := time.Now()
	assignment := &CaseAssignment{
		CaseID:           caseID,
		UserID:           req.UserID,
		AssignedBy:       userID,
		AssignedAt:       now,
		AssignmentReason: req.AssignmentReason,
		Notes:            req.Notes,
	}
	
	if err := s.repo.CreateAssignment(assignment); err != nil {
		return fmt.Errorf("failed to create assignment: %w", err)
	}
	
	// Update case
	case_.AssignedTo = &req.UserID
	case_.AssignedBy = &userID
	case_.AssignedAt = &now
	case_.UpdatedBy = userID
	
	return s.repo.UpdateCase(case_)
}

func (s *Service) UnassignCase(caseID uint64, institutionID, userID uint64) error {
	case_, err := s.repo.GetCase(caseID, institutionID)
	if err != nil {
		return fmt.Errorf("case not found: %w", err)
	}
	
	if case_.AssignedTo == nil {
		return errors.New("case is not assigned")
	}
	
	// Unassign
	if err := s.repo.UnassignCase(caseID, *case_.AssignedTo, userID); err != nil {
		return fmt.Errorf("failed to unassign case: %w", err)
	}
	
	// Update case
	case_.AssignedTo = nil
	case_.AssignedBy = nil
	case_.AssignedAt = nil
	case_.UpdatedBy = userID
	
	return s.repo.UpdateCase(case_)
}

// Status Management
func (s *Service) ChangeCaseStatus(caseID uint64, req *ChangeCaseStatusRequest, institutionID, userID uint64) error {
	case_, err := s.repo.GetCase(caseID, institutionID)
	if err != nil {
		return fmt.Errorf("case not found: %w", err)
	}
	
	// Validate status transitions
	if !s.isValidStatusTransition(case_.Status, req.NewStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", case_.Status, req.NewStatus)
	}
	
	// Create status history
	history := &CaseStatusHistory{
		CaseID:    caseID,
		OldStatus: &case_.Status,
		NewStatus: req.NewStatus,
		ChangedBy: userID,
		Reason:    req.Reason,
	}
	
	if err := s.repo.CreateStatusHistory(history); err != nil {
		return fmt.Errorf("failed to create status history: %w", err)
	}
	
	// Update case
	oldStatus := case_.Status
	case_.Status = req.NewStatus
	case_.UpdatedBy = userID
	
	// Set completion date if closing
	if req.NewStatus == "closed" && case_.ActualCompletionDate == nil {
		now := time.Now()
		case_.ActualCompletionDate = &now
	}
	
	if err := s.repo.UpdateCase(case_); err != nil {
		return fmt.Errorf("failed to update case status: %w", err)
	}
	
	// Create automatic comment for status change
	comment := &CaseComment{
		CaseID:      caseID,
		UserID:      userID,
		CommentText: fmt.Sprintf("Status changed from %s to %s", oldStatus, req.NewStatus),
		CommentType: "status_change",
		IsInternal:  true,
	}
	
	if err := s.repo.CreateCaseComment(comment); err != nil {
		fmt.Printf("Warning: failed to create status change comment: %v\n", err)
	}
	
	return nil
}

func (s *Service) isValidStatusTransition(from, to string) bool {
	validTransitions := map[string][]string{
		"draft":        {"open", "cancelled"},
		"open":         {"in_progress", "under_review", "closed", "cancelled"},
		"in_progress":  {"under_review", "closed", "cancelled"},
		"under_review": {"in_progress", "closed", "cancelled"},
		""closed"":     {}, // Terminal state
		"cancelled":    {}, // Terminal state
	}
	
	allowed, exists := validTransitions[from]
	if !exists {
		return false
	}
	
	for _, status := range allowed {
		if status == to {
			return true
		}
	}
	
	return false
}

// Processing Records
func (s *Service) CreateProcessingRecord(caseID uint64, req *CreateProcessingRecordRequest, institutionID, userID uint64) (*CaseProcessingRecord, error) {
	// Verify case exists
	_, err := s.repo.GetCase(caseID, institutionID)
	if err != nil {
		return nil, fmt.Errorf("case not found: %w", err)
	}
	
	record := &CaseProcessingRecord{
		CaseID:          caseID,
		ProcessingType:  req.ProcessingType,
		ProcessingStage: req.ProcessingStage,
		Description:     req.Description,
		Status:          "pending",
		ProcessingData:  req.ProcessingData,
		MaxRetries:      3,
		CreatedBy:       userID,
	}
	
	if err := s.repo.CreateProcessingRecord(record); err != nil {
		return nil, fmt.Errorf("failed to create processing record: %w", err)
	}
	
	return record, nil
}

func (s *Service) StartProcessingRecord(recordID uint64, userID uint64) error {
	// This would be called by background jobs
	// Implementation depends on job system
	return nil
}

func (s *Service) CompleteProcessingRecord(recordID uint64, success bool, errorMessage string, userID uint64) error {
	// This would be called by background jobs
	// Implementation depends on job system
	return nil
}

// Fee Management
func (s *Service) CreateCaseFee(caseID uint64, req *CreateCaseFeeRequest, institutionID, userID uint64) (*CaseFee, error) {
	// Verify case exists
	_, err := s.repo.GetCase(caseID, institutionID)
	if err != nil {
		return nil, fmt.Errorf("case not found: %w", err)
	}
	
	if req.Currency == "" {
		req.Currency = "USD"
	}
	
	fee := &CaseFee{
		InstitutionID:   institutionID,
		CaseID:          caseID,
		FeeType:         req.FeeType,
		FeeDescription: req.FeeDescription,
		Amount:          req.Amount,
		Currency:        req.Currency,
		FeeDate:         req.FeeDate,
		Status:          "pending",
		ClientID:        req.ClientID,
		SupplierID:      req.SupplierID,
		InvoiceNumber:   req.InvoiceNumber,
		PaymentReference: req.PaymentReference,
		Notes:           req.Notes,
		CreatedBy:       userID,
		UpdatedBy:       userID,
	}
	
	if err := s.repo.CreateCaseFee(fee); err != nil {
		return nil, fmt.Errorf("failed to create case fee: %w", err)
	}
	
	return fee, nil
}

// Comment Management
func (s *Service) CreateCaseComment(caseID uint64, req *CreateCaseCommentRequest, institutionID, userID uint64) (*CaseComment, error) {
	// Verify case exists
	_, err := s.repo.GetCase(caseID, institutionID)
	if err != nil {
		return nil, fmt.Errorf("case not found: %w", err)
	}
	
	comment := &CaseComment{
		CaseID:      caseID,
		UserID:      userID,
		CommentText: req.CommentText,
		CommentType: req.CommentType,
		IsInternal:  req.IsInternal,
		ParentCommentID: req.ParentCommentID,
	}
	
	if err := s.repo.CreateCaseComment(comment); err != nil {
		return nil, fmt.Errorf("failed to create case comment: %w", err)
	}
	
	return comment, nil
}

// Timeline and Dashboard
func (s *Service) GetCaseTimeline(caseID uint64, institutionID uint64, includeInternal bool) (*CaseTimelineResponse, error) {
	// Get case details
	case_, err := s.repo.GetCase(caseID, institutionID)
	if err != nil {
		return nil, fmt.Errorf("case not found: %w", err)
	}
	
	// Get related data
	statusHistory, err := s.repo.GetCaseStatusHistory(caseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get status history: %w", err)
	}
	
	assignments, err := s.repo.GetCaseAssignments(caseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get assignments: %w", err)
	}
	
	processingRecords, err := s.repo.GetCaseProcessingRecords(caseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get processing records: %w", err)
	}
	
	comments, err := s.repo.GetCaseComments(caseID, includeInternal)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	
	fees, err := s.repo.GetCaseFees(caseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get fees: %w", err)
	}
	
	return &CaseTimelineResponse{
		Case:              case_,
		StatusHistory:     statusHistory,
		Assignments:       assignments,
		ProcessingRecords: processingRecords,
		Comments:          comments,
		Fees:              fees,
		Attachments:       []*CaseAttachment{}, // Will be implemented in Phase 8
	}, nil
}

func (s *Service) GetCaseDashboard(institutionID, userID uint64) (*CaseDashboardResponse, error) {
	// Get basic stats
	stats, err := s.repo.GetCaseStats(institutionID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get case stats: %w", err)
	}
	
	// Get recent cases
	recentCasesReq := &CaseSearchRequest{
		CreatedBefore: &time.Time{},
	}
	now := time.Now()
	recentCasesReq.CreatedBefore = &now
	
	recentCases, _, err := s.repo.SearchCases(recentCasesReq, institutionID, 10, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent cases: %w", err)
	}
	
	// Get my overdue cases
	overdueReq := &CaseSearchRequest{
		AssignedTo: &userID,
		DueBefore:  &now,
	}
	
	overdueCases, _, err := s.repo.SearchCases(overdueReq, institutionID, 5, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue cases: %w", err)
	}
	
	return &CaseDashboardResponse{
		Stats:          stats,
		TypeStats:      []*CaseTypeStats{},   // Will be populated based on requirements
		PriorityStats:  []*PriorityStats{},  // Will be populated based on requirements
		RecentCases:    recentCases,
		MyOverdueCases: overdueCases,
	}, nil
}

// Duplicate Check
func (s *Service) CheckDuplicate(title, description string, clientID *uint64, caseType string, institutionID uint64) (*DuplicateCheckResponse, error) {
	return s.repo.CheckDuplicate(title, description, clientID, caseType, institutionID)
}
