package security

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type testRepository struct {
	db *sql.DB
}

func NewTestRepository(db *sql.DB) TestRepository {
	return testRepository{db: db}
}

// RunTest executes a security test and records the result
func (r *testRepository) RunTest(ctx context.Context, test *SecurityTest) (*SecurityTestResult, error) {
	query := `
		INSERT INTO security_test_results (
			test_id, status, actual_result, expected_result, error_message,
			response_time, execution_time, vulnerabilities, core, risk_level,
			tested_by, tested_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.ExecContext(ctx, query,
		test.ID, test.Status, test.ActualResult, test.ExpectedResult,
		test.ErrorMessage, test.ResponseTime, test.ExecutionTime,
		test.Vulnerabilities, test.Core, test.RiskLevel,
		1, // System user
		time.Now(),
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to store test result: %w", err)
	}
	
	result := &SecurityTestResult{
		ID:          generateTestResultID(),
		TestID:      test.ID,
		Status:       test.Status,
		ActualResult: test.ActualResult,
		ExpectedResult: test.ExpectedResult,
		ErrorMessage: test.ErrorMessage,
		ResponseTime: test.ResponseTime,
		ExecutionTime: test.ExecutionTime,
		Vulnerabilities: test.Vulnerabilities,
		Core:          test.Core,
		RiskLevel:    test.RiskLevel,
		TestedBy:     1,
		TestedAt:     time.Now(),
	}
	
	return result, nil
}

// CreateTestSuite creates a new test suite
func (r *testRepository) CreateTestSuite(ctx context.Context, suite *SecurityTestSuite) error {
	query := `
		INSERT INTO security_test_suites (
			name, description, category, tests, enabled, schedule,
			created_at, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.ExecContext(ctx, query,
		suite.Name, suite.Description, suite.Category,
		len(suite.Tests), suite.Enabled, suite.Schedule,
		time.Now(), 1,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create test suite: %w", err)
	}
	
	return nil
}

// GetTestsForSuite retrieves tests for a suite
func (r *testRepository) GetTestsForSuite(ctx context.Context, suiteID uint64) ([]*SecurityTest, error) {
	query := `
		SELECT id, name, type, description, endpoint, method, expected_result,
			   severity, category, enabled, schedule
		FROM security_tests 
		WHERE suite_id = ?
		ORDER BY name
	`
	
	rows, err := r.db.QueryContext(ctx, query, suiteID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tests: %w", err)
	}
	defer rows.Close()
	
	var tests []*SecurityTest
	for rows.Next() {
		var test SecurityTest
		err := rows.Scan(
			&test.ID, &test.Name, &test.Type, &test.Description,
			&test.Endpoint, &test.Method, &test.ExpectedResult,
			&test.Severity, &test.Category, &test.Enabled, &test.Schedule,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan test: %w", err)
		}
		
		tests = append(tests, &test)
	}
	
	return tests, nil
}

// GetTestResults retrieves security test results
func (r *testRepository) GetTestResults(ctx context.Context, filter *SecurityTestFilter) ([]*SecurityTestResult, error) {
	var conditions []string
	var args []interface{}
	
	// Build WHERE conditions
	if filter.TestType != nil {
		conditions = append(conditions, "test_type = ?")
		args = append(args, *filter.TestType)
	}
	if filter.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *filter.Status)
	}
	if filter.Severity != nil {
		conditions = append(conditions, "severity = ?")
		args = append(args, *filter.Severity)
	}
	if filter.Category != nil {
		conditions = append(conditions, "category = ?")
		args = append(args, *filter.Category)
	}
	if filter.Enabled != nil {
		conditions = append(conditions, "enabled = ?")
		args = append(args, *filter.Enabled)
	}
	if filter.TestedBy != nil {
		conditions = append(conditions, "tested_by = ?")
		args = append(args, *filter.TestedBy)
	}
	if filter.StartDate != nil {
		conditions = append(conditions, "tested_at >= ?")
		args = append(args, *filter.StartDate)
	}
	if filter.EndDate != nil {
		conditions = append(conditions, "tested_at <= ?")
		args = append(args, *filter.EndDate)
	}
	if filter.Limit != nil {
		conditions = append(conditions, "LIMIT ?")
		args = append(args, *filter.Limit)
	}
	if filter.Offset != nil {
		conditions = append(conditions, "OFFSET ?")
		args = append(args, *filter.Offset)
	}
	
	// Build query
	query := `
		SELECT tr.id, tr.test_id, tr.status, tr.actual_result, tr.expected_result,
			   tr.error_message, tr.response_time, tr.execution_time, tr.vulnerabilities,
			   tr.core, tr.risk_level, tr.tested_by, tr.tested_at,
			   t.name, t.type, t.description, t.endpoint, t.method, t.expected_result,
			   t.severity, t.category, t.enabled, t.schedule
		FROM security_test_results tr
		JOIN security_tests t ON tr.test_id = t.id
	`
	
	if len(conditions) > 0 {
		query += " WHERE " + fmt.Sprintf(strings.Join(conditions, " AND "))
	}
	
	query += " ORDER BY tr.tested_at DESC"
	
	// Add pagination
	if filter.Limit != nil {
		query += " LIMIT ?"
		args = append(args, *filter.Limit)
	}
	if filter.Offset != nil {
		query += " OFFSET ?"
		args = append(args, *filter.Offset)
	}
	
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get test results: %w", err)
	}
	defer rows.Close()
	
	var results []*SecurityTestResult
	for rows.Next() {
		var result SecurityTestResult
		var testName, testType, testDescription, endpoint, method, expectedResult, severity, category, enabled, schedule string
		var testID uint64
		var testedBy uint64
		var testedAt time.Time
		
		err := rows.Scan(
			&result.ID, &testID, &testName, &testType, &testDescription,
			&endpoint, &method, &expectedResult, &severity, &category, &enabled, &schedule,
			&testedBy, &testedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan test result: %w", err)
		}
		
		results = append(results, &result)
	}
	
	return results, nil
}

// Helper function
func generateTestResultID() uint64 {
	return uint64(time.Now().Unix())
}
