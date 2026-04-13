package tests

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yoni/pharma-compliance-platform/internal/compliance"
)

func setupComplianceTestDB(t *testing.T) *sql.DB {
	db := setupTestDB(t)
	
	// Run compliance migrations
	migrations := []string{
		"0006_phase6_compliance.sql",
	}
	
	for _, migration := range migrations {
		migrationSQL := readMigrationFile(t, migration)
		_, err := db.Exec(migrationSQL)
		require.NoError(t, err)
	}
	
	return db
}

func TestComplianceService_CreateClient(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	repo := compliance.NewRepository(db)
	service := compliance.NewService(db)
	
	req := &compliance.CreateClientRequest{
		Name:          "Test Client",
		Code:          "TC001",
		ContactPerson: "John Doe",
		ContactPhone:  "+1234567890",
		ContactEmail:  "john@test.com",
		Address:       "123 Test St",
	}
	
	client, err := service.CreateClient(req, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, client.ID)
	assert.Equal(t, req.Name, client.Name)
	assert.Equal(t, req.Code, client.Code)
	assert.Equal(t, "active", client.Status)
	assert.Equal(t, uint64(1), client.InstitutionID)
	assert.Equal(t, uint64(1), client.CreatedBy)
}

func TestComplianceService_GetClient(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create a client first
	req := &compliance.CreateClientRequest{
		Name: "Test Client",
		Code: "TC001",
	}
	
	created, err := service.CreateClient(req, 1, 1)
	require.NoError(t, err)
	
	// Retrieve the client
	retrieved, err := service.GetClient(created.ID, 1)
	require.NoError(t, err)
	
	assert.Equal(t, created.ID, retrieved.ID)
	assert.Equal(t, created.Name, retrieved.Name)
	assert.Equal(t, created.Code, retrieved.Code)
}

func TestComplianceService_CreateSupplier(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	req := &compliance.CreateSupplierRequest{
		Name:          "Test Supplier",
		Code:          "TS001",
		LicenseNumber: "LIC123456",
		ContactPerson: "Jane Smith",
		ContactPhone:  "+0987654321",
		ContactEmail:  "jane@supplier.com",
		Address:       "456 Supplier Ave",
	}
	
	supplier, err := service.CreateSupplier(req, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, supplier.ID)
	assert.Equal(t, req.Name, supplier.Name)
	assert.Equal(t, req.Code, supplier.Code)
	assert.Equal(t, req.LicenseNumber, supplier.LicenseNumber)
	assert.Equal(t, "active", supplier.Status)
}

func TestComplianceService_CreateQualificationProfile(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create a client first
	clientReq := &compliance.CreateClientRequest{
		Name: "Test Client",
		Code: "TC001",
	}
	
	client, err := service.CreateClient(clientReq, 1, 1)
	require.NoError(t, err)
	
	// Create qualification profile
	issuedDate := time.Now().AddDate(-1, 0, 0)
	expiryDate := time.Now().AddDate(1, 0, 0)
	
	req := &compliance.CreateQualificationProfileRequest{
		EntityType:         "client",
		EntityID:           client.ID,
		QualificationType:  "Business License",
		QualificationNumber: "BL123456",
		IssuedDate:         &issuedDate,
		ExpiryDate:         &expiryDate,
		IssuingAuthority:   "State Authority",
		Notes:              "Valid business license",
	}
	
	profile, err := service.CreateQualificationProfile(req, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, profile.ID)
	assert.Equal(t, req.EntityType, profile.EntityType)
	assert.Equal(t, req.EntityID, profile.EntityID)
	assert.Equal(t, req.QualificationType, profile.QualificationType)
	assert.Equal(t, "valid", profile.Status)
}

func TestComplianceService_GetExpiryDashboard(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create a client
	clientReq := &compliance.CreateClientRequest{
		Name: "Test Client",
		Code: "TC001",
	}
	
	client, err := service.CreateClient(clientReq, 1, 1)
	require.NoError(t, err)
	
	// Create qualification that expires soon
	expiryDate := time.Now().AddDate(0, 0, 15) // 15 days from now
	profileReq := &compliance.CreateQualificationProfileRequest{
		EntityType:        "client",
		EntityID:          client.ID,
		QualificationType: "Test Qualification",
		ExpiryDate:        &expiryDate,
	}
	
	_, err = service.CreateQualificationProfile(profileReq, 1, 1)
	require.NoError(t, err)
	
	// Get expiry dashboard
	dashboard, err := service.GetExpiryDashboard(1)
	require.NoError(t, err)
	assert.NotNil(t, dashboard)
	assert.Greater(t, len(dashboard.ExpiringSoon), 0)
}

func TestComplianceService_CreateMedicationRestriction(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	restriction := &compliance.MedicationRestriction{
		InstitutionID:   1,
		MedicationName:  "Test Medication",
		MedicationCode:  "TM001",
		RestrictionType: "prescription_required",
		MaxQuantity:     intPtr(30),
		MaxDaysSupply:   intPtr(90),
		Description:     "Test medication restriction",
		Status:          "active",
		CreatedBy:       1,
		UpdatedBy:       1,
	}
	
	err := service.CreateMedicationRestriction(restriction)
	require.NoError(t, err)
	assert.NotZero(t, restriction.ID)
}

func TestComplianceService_CheckMedicationRestriction(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create a restriction
	restriction := &compliance.MedicationRestriction{
		InstitutionID:   1,
		MedicationName:  "Test Medication",
		RestrictionType: "prescription_required",
		MaxQuantity:     intPtr(30),
		Status:          "active",
		CreatedBy:       1,
		UpdatedBy:       1,
	}
	
	err := service.CreateMedicationRestriction(restriction)
	require.NoError(t, err)
	
	// Test allowed quantity
	req := &compliance.RestrictionCheckRequest{
		MedicationName: "Test Medication",
		Quantity:       20,
	}
	
	response, err := service.CheckMedicationRestriction(req, 1)
	require.NoError(t, err)
	assert.True(t, response.Allowed)
	assert.Equal(t, "prescription_required", response.RestrictionType)
	assert.Equal(t, intPtr(30), response.MaxQuantity)
	
	// Test exceeding quantity
	req.Quantity = 40
	response, err = service.CheckMedicationRestriction(req, 1)
	require.NoError(t, err)
	assert.False(t, response.Allowed)
	assert.Contains(t, response.Reason, "Maximum quantity")
}

func TestComplianceService_CreatePrescriptionRecord(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create client and supplier
	clientReq := &compliance.CreateClientRequest{
		Name: "Test Client",
		Code: "TC001",
	}
	
	client, err := service.CreateClient(clientReq, 1, 1)
	require.NoError(t, err)
	
	supplierReq := &compliance.CreateSupplierRequest{
		Name: "Test Supplier",
		Code: "TS001",
	}
	
	supplier, err := service.CreateSupplier(supplierReq, 1, 1)
	require.NoError(t, err)
	
	// Create prescription record
	req := &compliance.CreatePrescriptionRequest{
		ClientID:        client.ID,
		SupplierID:      supplier.ID,
		MedicationName:  "Test Medication",
		MedicationCode:  "TM001",
		Quantity:        10,
		DaysSupply:      intPtr(30),
		PrescriptionDate: time.Now(),
		PrescriberName:  "Dr. Test",
		PrescriberLicense: "DOC123",
	}
	
	record, err := service.CreatePrescriptionRecord(req, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, record.ID)
	assert.Equal(t, req.ClientID, record.ClientID)
	assert.Equal(t, req.SupplierID, record.SupplierID)
	assert.Equal(t, req.MedicationName, record.MedicationName)
	assert.Equal(t, req.Quantity, record.Quantity)
}

func TestComplianceService_CreatePurchaseLedgerEntry(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create client and supplier
	clientReq := &compliance.CreateClientRequest{
		Name: "Test Client",
		Code: "TC001",
	}
	
	client, err := service.CreateClient(clientReq, 1, 1)
	require.NoError(t, err)
	
	supplierReq := &compliance.CreateSupplierRequest{
		Name: "Test Supplier",
		Code: "TS001",
	}
	
	supplier, err := service.CreateSupplier(supplierReq, 1, 1)
	require.NoError(t, err)
	
	// Create purchase ledger entry
	unitPrice := 10.50
	req := &compliance.CreatePurchaseLedgerRequest{
		ClientID:      client.ID,
		SupplierID:    supplier.ID,
		MedicationName: "Test Medication",
		Quantity:      20,
		UnitPrice:     &unitPrice,
		PurchaseDate:  time.Now(),
		ReferenceNumber: "PO12345",
	}
	
	entry, err := service.CreatePurchaseLedgerEntry(req, 1, 1)
	require.NoError(t, err)
	assert.NotZero(t, entry.ID)
	assert.Equal(t, req.ClientID, entry.ClientID)
	assert.Equal(t, req.SupplierID, entry.SupplierID)
	assert.Equal(t, req.MedicationName, entry.MedicationName)
	assert.Equal(t, req.Quantity, entry.Quantity)
	assert.Equal(t, req.UnitPrice, entry.UnitPrice)
	assert.Equal(t, "pending", entry.Status)
	
	// Check total amount calculation
	expectedTotal := float64(req.Quantity) * unitPrice
	assert.Equal(t, &expectedTotal, entry.TotalAmount)
}

func TestComplianceService_ProcessExpiryEvents(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create a client
	clientReq := &compliance.CreateClientRequest{
		Name: "Test Client",
		Code: "TC001",
	}
	
	client, err := service.CreateClient(clientReq, 1, 1)
	require.NoError(t, err)
	
	// Create qualification that is already expired
	expiryDate := time.Now().AddDate(0, 0, -5) // 5 days ago
	profileReq := &compliance.CreateQualificationProfileRequest{
		EntityType:        "client",
		EntityID:          client.ID,
		QualificationType: "Test Qualification",
		ExpiryDate:        &expiryDate,
	}
	
	profile, err := service.CreateQualificationProfile(profileReq, 1, 1)
	require.NoError(t, err)
	assert.Equal(t, "expired", profile.Status)
	
	// Process expiry events
	err = service.ProcessExpiryEvents(1)
	require.NoError(t, err)
	
	// Check if client was deactivated
	updatedClient, err := service.GetClient(client.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, "inactive", updatedClient.Status)
}

func TestComplianceService_SearchPurchaseLedger(t *testing.T) {
	db := setupComplianceTestDB(t)
	defer db.Close()
	
	service := compliance.NewService(db)
	
	// Create client and supplier
	clientReq := &compliance.CreateClientRequest{
		Name: "Test Client",
		Code: "TC001",
	}
	
	client, err := service.CreateClient(clientReq, 1, 1)
	require.NoError(t, err)
	
	supplierReq := &compliance.CreateSupplierRequest{
		Name: "Test Supplier",
		Code: "TS001",
	}
	
	supplier, err := service.CreateSupplier(supplierReq, 1, 1)
	require.NoError(t, err)
	
	// Create multiple ledger entries
	for i := 0; i < 5; i++ {
		unitPrice := float64(10 + i)
		req := &compliance.CreatePurchaseLedgerRequest{
			ClientID:      client.ID,
			SupplierID:    supplier.ID,
			MedicationName: "Test Medication",
			Quantity:      10,
			UnitPrice:     &unitPrice,
			PurchaseDate:  time.Now().AddDate(0, 0, -i),
		}
		
		_, err := service.CreatePurchaseLedgerEntry(req, 1, 1)
		require.NoError(t, err)
	}
	
	// Search ledger
	entries, err := service.SearchPurchaseLedger(1, &client.ID, nil, "", "", nil, nil, 10, 0)
	require.NoError(t, err)
	assert.Len(t, entries, 5)
	
	// Search with date filter
	startDate := time.Now().AddDate(0, 0, -2)
	entries, err = service.SearchPurchaseLedger(1, &client.ID, nil, "", "", &startDate, nil, 10, 0)
	require.NoError(t, err)
	assert.Len(t, entries, 2)
}

// Helper functions
func intPtr(i int) *int {
	return &i
}

func readMigrationFile(t *testing.T, filename string) string {
	// This would read the migration file from the migrations directory
	// For testing purposes, we'll return a placeholder
	return "-- Migration content for " + filename
}
