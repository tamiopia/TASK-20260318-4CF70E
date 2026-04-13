package tests

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yoni/pharma-compliance-platform/internal/cases"
)

func setupCasesTestDB(t *testing.T) *sql.DB {
	db := setupTestDB(t)
	
	// Run cases migrations
	migrations := []string{
		"0006_phase6_compliance.sql", // Cases depend on compliance tables
		"0007_phase7_cases.sql",
	}
	
	for _, migration := range migrations {
		migrationSQL := readMigrationFile(t, migration)
		_, err := db.Exec(migrationSQL)
		require.NoError(t, err)
	}
	
	return db
}

func TestCasesService_CreateCase(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	req := &cases.CreateCaseRequest{
		Title:        "Test Case",
		Description:  "This is a test case",
		CaseType:     "compliance",
		Priority:     "medium",
		DueDate:      timePtr(time.Now().AddDate(0, 0, 30)),
		Tags:         "test,sample",
		CustomFields: `{"field1": "value1"}`,
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, case_.ID)
	assert.NotEmpty(t, case_.CaseNumber)
	assert.Equal(t, req.Title, case_.Title)
	assert.Equal(t, req.Description, case_.Description)
	assert.Equal(t, req.CaseType, case_.CaseType)
	assert.Equal(t, req.Priority, case_.Priority)
	assert.Equal(t, "draft", case_.Status)
	assert.Equal(t, uint64(1), case_.InstitutionID)
	assert.Equal(t, uint64(1), case_.CreatedBy)
	assert.True(t, case_.CaseNumber != "")
}

func TestCasesService_GetCase(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case first
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	created, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Retrieve the case
	retrieved, err := service.GetCase(created.ID, 1)
	require.NoError(t, err)
	
	assert.Equal(t, created.ID, retrieved.ID)
	assert.Equal(t, created.CaseNumber, retrieved.CaseNumber)
	assert.Equal(t, created.Title, retrieved.Title)
	assert.Equal(t, created.CaseType, retrieved.CaseType)
}

func TestCasesService_UpdateCase(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case first
	req := &cases.CreateCaseRequest{
		Title:    "Original Title",
		CaseType: "compliance",
		Priority: "low",
	}
	
	created, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Update the case
	updateReq := &cases.UpdateCaseRequest{
		Title:    "Updated Title",
		Priority: "high",
		Tags:     "updated,important",
	}
	
	updated, err := service.UpdateCase(created.ID, updateReq, 1, 1)
	require.NoError(t, err)
	
	assert.Equal(t, "Updated Title", updated.Title)
	assert.Equal(t, "high", updated.Priority)
	assert.Equal(t, "updated,important", updated.Tags)
}

func TestCasesService_SearchCases(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create multiple cases
	for i := 0; i < 10; i++ {
		req := &cases.CreateCaseRequest{
			Title:    fmt.Sprintf("Test Case %d", i),
			CaseType: "compliance",
			Priority: "medium",
		}
		
		_, err := service.CreateCase(req, 1, 1)
		require.NoError(t, err)
	}
	
	// Search all cases
	searchReq := &cases.CaseSearchRequest{}
	response, err := service.SearchCases(searchReq, 1, 5, 0)
	require.NoError(t, err)
	assert.Len(t, response.Cases, 5)
	assert.Equal(t, int64(10), response.TotalCount)
	assert.True(t, response.HasMore)
	assert.Equal(t, 5, response.NextOffset)
	
	// Search with status filter
	searchReq.Status = "draft"
	response, err = service.SearchCases(searchReq, 1, 10, 0)
	require.NoError(t, err)
	assert.Len(t, response.Cases, 10)
	for _, case_ := range response.Cases {
		assert.Equal(t, "draft", case_.Status)
	}
}

func TestCasesService_AssignCase(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Assign the case
	assignReq := &cases.AssignCaseRequest{
		UserID:          2,
		AssignmentReason: "Test assignment",
		Notes:           "Assigned for testing",
	}
	
	err = service.AssignCase(case_.ID, assignReq, 1, 1)
	require.NoError(t, err)
	
	// Check assignment
	updatedCase, err := service.GetCase(case_.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, uint64(2), *updatedCase.AssignedTo)
	assert.Equal(t, uint64(1), *updatedCase.AssignedBy)
	assert.NotNil(t, updatedCase.AssignedAt)
}

func TestCasesService_UnassignCase(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create and assign a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	assignReq := &cases.AssignCaseRequest{UserID: 2}
	err = service.AssignCase(case_.ID, assignReq, 1, 1)
	require.NoError(t, err)
	
	// Unassign the case
	err = service.UnassignCase(case_.ID, 1, 1)
	require.NoError(t, err)
	
	// Check unassignment
	updatedCase, err := service.GetCase(case_.ID, 1)
	require.NoError(t, err)
	assert.Nil(t, updatedCase.AssignedTo)
	assert.Nil(t, updatedCase.AssignedBy)
	assert.Nil(t, updatedCase.AssignedAt)
}

func TestCasesService_ChangeCaseStatus(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	assert.Equal(t, "draft", case_.Status)
	
	// Change status to open
	statusReq := &cases.ChangeCaseStatusRequest{
		NewStatus: "open",
		Reason:    "Opening case for investigation",
	}
	
	err = service.ChangeCaseStatus(case_.ID, statusReq, 1, 1)
	require.NoError(t, err)
	
	// Check status change
	updatedCase, err := service.GetCase(case_.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, "open", updatedCase.Status)
	
	// Check status history
	history, err := service.GetCaseStatusHistory(case_.ID)
	require.NoError(t, err)
	assert.Len(t, history, 1)
	assert.Equal(t, "draft", *history[0].OldStatus)
	assert.Equal(t, "open", history[0].NewStatus)
	assert.Equal(t, uint64(1), history[0].ChangedBy)
	assert.Equal(t, "Opening case for investigation", history[0].Reason)
}

func TestCasesService_CreateProcessingRecord(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Create processing record
	procReq := &cases.CreateProcessingRecordRequest{
		ProcessingType:  "review",
		ProcessingStage: "initial",
		Description:     "Initial review process",
		ProcessingData:  `{"step": 1, "completed": false}`,
	}
	
	record, err := service.CreateProcessingRecord(case_.ID, procReq, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, record.ID)
	assert.Equal(t, case_.ID, record.CaseID)
	assert.Equal(t, procReq.ProcessingType, record.ProcessingType)
	assert.Equal(t, procReq.ProcessingStage, record.ProcessingStage)
	assert.Equal(t, "pending", record.Status)
	assert.Equal(t, 3, record.MaxRetries)
}

func TestCasesService_CreateCaseFee(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Create case fee
	feeReq := &cases.CreateCaseFeeRequest{
		FeeType:        "processing",
		FeeDescription: "Case processing fee",
		Amount:         250.00,
		Currency:       "USD",
		FeeDate:        time.Now(),
		InvoiceNumber:  "INV-001",
	}
	
	fee, err := service.CreateCaseFee(case_.ID, feeReq, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, fee.ID)
	assert.Equal(t, case_.ID, fee.CaseID)
	assert.Equal(t, feeReq.FeeType, fee.FeeType)
	assert.Equal(t, feeReq.FeeDescription, fee.FeeDescription)
	assert.Equal(t, feeReq.Amount, fee.Amount)
	assert.Equal(t, feeReq.Currency, fee.Currency)
	assert.Equal(t, "pending", fee.Status)
}

func TestCasesService_CreateCaseComment(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Create case comment
	commentReq := &cases.CreateCaseCommentRequest{
		CommentText: "This is a test comment",
		CommentType: "note",
		IsInternal:  false,
	}
	
	comment, err := service.CreateCaseComment(case_.ID, commentReq, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, comment.ID)
	assert.Equal(t, case_.ID, comment.CaseID)
	assert.Equal(t, commentReq.CommentText, comment.CommentText)
	assert.Equal(t, commentReq.CommentType, comment.CommentType)
	assert.Equal(t, commentReq.IsInternal, comment.IsInternal)
}

func TestCasesService_GetCaseTimeline(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Add some activity
	statusReq := &cases.ChangeCaseStatusRequest{
		NewStatus: "open",
		Reason:    "Opening case",
	}
	err = service.ChangeCaseStatus(case_.ID, statusReq, 1, 1)
	require.NoError(t, err)
	
	commentReq := &cases.CreateCaseCommentRequest{
		CommentText: "Test comment",
		CommentType: "note",
	}
	_, err = service.CreateCaseComment(case_.ID, commentReq, 1, 1)
	require.NoError(t, err)
	
	// Get timeline
	timeline, err := service.GetCaseTimeline(case_.ID, 1, true)
	require.NoError(t, err)
	assert.NotNil(t, timeline.Case)
	assert.Equal(t, case_.ID, timeline.Case.ID)
	assert.Len(t, timeline.StatusHistory, 1)
	assert.Len(t, timeline.Comments, 1)
}

func TestCasesService_CheckDuplicate(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Check for duplicate
	response, err := service.CheckDuplicate("Test Case", "", nil, "compliance", 1)
	require.NoError(t, err)
	assert.True(t, response.IsDuplicate)
	assert.NotNil(t, response.BlockedUntil)
	assert.Greater(t, len(response.SimilarCases), 0)
}

func TestCasesService_DeleteCase(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Delete the case
	err = service.DeleteCase(case_.ID, 1, 1)
	require.NoError(t, err)
	
	// Try to retrieve the case - should fail
	_, err = service.GetCase(case_.ID, 1)
	assert.Error(t, err)
}

func TestCasesService_GetCaseDashboard(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create some cases
	for i := 0; i < 5; i++ {
		req := &cases.CreateCaseRequest{
			Title:    fmt.Sprintf("Test Case %d", i),
			CaseType: "compliance",
			Priority: "medium",
		}
		
		case_, err := service.CreateCase(req, 1, 1)
		require.NoError(t, err)
		
		// Change status of some cases
		if i < 2 {
			statusReq := &cases.ChangeCaseStatusRequest{NewStatus: "open"}
			err = service.ChangeCaseStatus(case_.ID, statusReq, 1, 1)
			require.NoError(t, err)
		}
	}
	
	// Get dashboard
	dashboard, err := service.GetCaseDashboard(1, 1)
	require.NoError(t, err)
	assert.NotNil(t, dashboard.Stats)
	assert.Greater(t, dashboard.Stats.TotalCases, int64(0))
	assert.Greater(t, len(dashboard.RecentCases), 0)
}

func TestCasesService_InvalidStatusTransition(t *testing.T) {
	db := setupCasesTestDB(t)
	defer db.Close()
	
	repo := cases.NewRepository(db)
	service := cases.NewService(repo)
	
	// Create a case
	req := &cases.CreateCaseRequest{
		Title:    "Test Case",
		CaseType: "compliance",
		Priority: "medium",
	}
	
	case_, err := service.CreateCase(req, 1, 1)
	require.NoError(t, err)
	
	// Try invalid transition from draft to closed
	statusReq := &cases.ChangeCaseStatusRequest{
		NewStatus: "closed",
		Reason:    "Invalid transition",
	}
	
	err = service.ChangeCaseStatus(case_.ID, statusReq, 1, 1)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid status transition")
}

// Helper functions
func timePtr(t time.Time) *time.Time {
	return &t
}
