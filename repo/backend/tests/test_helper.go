package tests

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *sql.DB {
	// Get database connection details from environment or use defaults
	dbHost := getEnv("TEST_DB_HOST", "localhost")
	dbPort := getEnv("TEST_DB_PORT", "3306")
	dbUser := getEnv("TEST_DB_USER", "root")
	dbPassword := getEnv("TEST_DB_PASSWORD", "")
	dbName := getEnv("TEST_DB_NAME", "pharma_compliance_test")
	
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local", dbUser, dbPassword, dbHost, dbPort, dbName)
	
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("Failed to open database connection: %v", err)
	}
	
	// Test the connection
	if err := db.Ping(); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}
	
	// Clean up any existing test data
	cleanupTestDB(t, db)
	
	return db
}

// cleanupTestDB cleans up test data
func cleanupTestDB(t *testing.T, db *sql.DB) {
	tables := []string{
		"file_access_logs",
		"file_quarantine",
		"attachment_indexes",
		"file_references",
		"file_blobs",
		"upload_chunks",
		"upload_sessions",
		"file_whitelist",
		"case_comments",
		"case_fees",
		"case_processing_records",
		"case_status_history",
		"case_assignments",
		"case_duplicate_guard",
		"cases",
		"case_sequences",
		"validation_lookback",
		"purchase_ledger",
		"prescription_records",
		"medication_restrictions",
		"qualification_expiry_events",
		"qualification_documents",
		"qualification_profiles",
		"suppliers",
		"clients",
	}
	
	for _, table := range tables {
		_, err := db.Exec(fmt.Sprintf("DELETE FROM %s", table))
		if err != nil {
			// Table might not exist, which is fine for testing
			log.Printf("Warning: Failed to clean table %s: %v", table, err)
		}
	}
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// readMigrationFile reads a migration file (placeholder implementation)
func readMigrationFile(t *testing.T, filename string) string {
	// In a real implementation, this would read the actual migration file
	// For testing purposes, we'll return a placeholder that would be replaced
	// with the actual migration content
	t.Logf("Reading migration file: %s", filename)
	return "-- Migration content for " + filename
}

// createTestUser creates a test user in the database
func createTestUser(t *testing.T, db *sql.DB, id uint64, institutionID uint64, email string) {
	query := `
		INSERT INTO users (id, institution_id, email, password_hash, first_name, last_name, status, created_at, created_by)
		VALUES (?, ?, ?, ?, ?, ?, 'active', NOW(), ?)
	`
	
	_, err := db.Exec(query, id, institutionID, email, "hashed_password", "Test", "User", id)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
}

// createTestInstitution creates a test institution in the database
func createTestInstitution(t *testing.T, db *sql.DB, id uint64, name string) {
	query := `
		INSERT INTO institutions (id, name, code, status, created_at, created_by)
		VALUES (?, ?, ?, 'active', NOW(), ?)
	`
	
	_, err := db.Exec(query, id, name, fmt.Sprintf("INST%03d", id), id)
	if err != nil {
		t.Fatalf("Failed to create test institution: %v", err)
	}
}

// createTestDepartment creates a test department in the database
func createTestDepartment(t *testing.T, db *sql.DB, id uint64, institutionID uint64, name string) {
	query := `
		INSERT INTO departments (id, institution_id, name, code, status, created_at, created_by)
		VALUES (?, ?, ?, ?, 'active', NOW(), ?)
	`
	
	_, err := db.Exec(query, id, institutionID, name, fmt.Sprintf("DEPT%03d", id), id)
	if err != nil {
		t.Fatalf("Failed to create test department: %v", err)
	}
}

// createTestTeam creates a test team in the database
func createTestTeam(t *testing.T, db *sql.DB, id uint64, institutionID uint64, departmentID uint64, name string) {
	query := `
		INSERT INTO teams (id, institution_id, department_id, name, code, status, created_at, created_by)
		VALUES (?, ?, ?, ?, ?, 'active', NOW(), ?)
	`
	
	_, err := db.Exec(query, id, institutionID, departmentID, name, fmt.Sprintf("TEAM%03d", id), id)
	if err != nil {
		t.Fatalf("Failed to create test team: %v", err)
	}
}

// setupTestData creates common test data
func setupTestData(t *testing.T, db *sql.DB) {
	// Create test institution
	createTestInstitution(t, db, 1, "Test Institution")
	
	// Create test department
	createTestDepartment(t, db, 1, 1, "Test Department")
	
	// Create test team
	createTestTeam(t, db, 1, 1, 1, "Test Team")
	
	// Create test users
	createTestUser(t, db, 1, 1, "admin@test.com")
	createTestUser(t, db, 2, 1, "user@test.com")
	createTestUser(t, db, 3, 1, "manager@test.com")
}

// assertNoError is a helper to assert no error and fail the test if there is one
func assertNoError(t *testing.T, err error) {
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
}

// assertError is a helper to assert that an error occurred
func assertError(t *testing.T, err error) {
	if err == nil {
		t.Fatal("Expected error but got none")
	}
}

// assertEqual is a helper to assert equality
func assertEqual[T comparable](t *testing.T, expected, actual T) {
	if expected != actual {
		t.Fatalf("Expected %v but got %v", expected, actual)
	}
}

// assertNotZero is a helper to assert a value is not zero
func assertNotZero[T comparable](t *testing.T, value T) {
	var zero T
	if value == zero {
		t.Fatal("Expected non-zero value")
	}
}

// assertNotNil is a helper to assert a pointer is not nil
func assertNotNil[T any](t *testing.T, value *T) {
	if value == nil {
		t.Fatal("Expected non-nil pointer")
	}
}

// assertNil is a helper to assert a pointer is nil
func assertNil[T any](t *testing.T, value *T) {
	if value != nil {
		t.Fatalf("Expected nil pointer but got %v", *value)
	}
}
