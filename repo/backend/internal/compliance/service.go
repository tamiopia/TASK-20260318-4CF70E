package compliance

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(db *sql.DB) *Service {
	return &Service{repo: NewRepository(db)}
}

// Client Management
func (s *Service) CreateClient(req *CreateClientRequest, institutionID, userID uint64) (*Client, error) {
	client := &Client{
		InstitutionID: institutionID,
		Name:          req.Name,
		Code:          req.Code,
		ContactPerson: req.ContactPerson,
		ContactPhone:  req.ContactPhone,
		ContactEmail:  req.ContactEmail,
		Address:       req.Address,
		Status:        "active",
		CreatedBy:     userID,
		UpdatedBy:     userID,
	}
	
	if err := s.repo.CreateClient(client); err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}
	
	return client, nil
}

func (s *Service) GetClient(id uint64, institutionID uint64) (*Client, error) {
	return s.repo.GetClient(id, institutionID)
}

func (s *Service) ListClients(institutionID uint64, departmentID *uint64, teamID *uint64, status string, limit, offset int) ([]*Client, error) {
	return s.repo.ListClients(institutionID, departmentID, teamID, status, limit, offset)
}

func (s *Service) UpdateClient(id uint64, req *CreateClientRequest, institutionID, userID uint64) (*Client, error) {
	client, err := s.repo.GetClient(id, institutionID)
	if err != nil {
		return nil, fmt.Errorf("client not found: %w", err)
	}
	
	client.Name = req.Name
	client.Code = req.Code
	client.ContactPerson = req.ContactPerson
	client.ContactPhone = req.ContactPhone
	client.ContactEmail = req.ContactEmail
	client.Address = req.Address
	client.UpdatedBy = userID
	
	if err := s.repo.UpdateClient(client); err != nil {
		return nil, fmt.Errorf("failed to update client: %w", err)
	}
	
	return client, nil
}

func (s *Service) DeactivateClient(id uint64, institutionID, userID uint64) error {
	client, err := s.repo.GetClient(id, institutionID)
	if err != nil {
		return fmt.Errorf("client not found: %w", err)
	}
	
	client.Status = "inactive"
	client.UpdatedBy = userID
	
	return s.repo.UpdateClient(client)
}

// Supplier Management
func (s *Service) CreateSupplier(req *CreateSupplierRequest, institutionID, userID uint64) (*Supplier, error) {
	supplier := &Supplier{
		InstitutionID: institutionID,
		Name:          req.Name,
		Code:          req.Code,
		LicenseNumber: req.LicenseNumber,
		ContactPerson: req.ContactPerson,
		ContactPhone:  req.ContactPhone,
		ContactEmail:  req.ContactEmail,
		Address:       req.Address,
		Status:        "active",
		CreatedBy:     userID,
		UpdatedBy:     userID,
	}
	
	if err := s.repo.CreateSupplier(supplier); err != nil {
		return nil, fmt.Errorf("failed to create supplier: %w", err)
	}
	
	return supplier, nil
}

func (s *Service) GetSupplier(id uint64, institutionID uint64) (*Supplier, error) {
	return s.repo.GetSupplier(id, institutionID)
}

func (s *Service) ListSuppliers(institutionID uint64, departmentID *uint64, teamID *uint64, status string, limit, offset int) ([]*Supplier, error) {
	return s.repo.ListSuppliers(institutionID, departmentID, teamID, status, limit, offset)
}

// Qualification Management
func (s *Service) CreateQualificationProfile(req *CreateQualificationProfileRequest, institutionID, userID uint64) (*QualificationProfile, error) {
	profile := &QualificationProfile{
		InstitutionID:      institutionID,
		EntityType:         req.EntityType,
		EntityID:           req.EntityID,
		QualificationType:  req.QualificationType,
		QualificationNumber: req.QualificationNumber,
		IssuedDate:         req.IssuedDate,
		ExpiryDate:         req.ExpiryDate,
		IssuingAuthority:   req.IssuingAuthority,
		Status:             "valid",
		Notes:              req.Notes,
		CreatedBy:          userID,
		UpdatedBy:          userID,
	}
	
	// Set initial status based on expiry date
	if req.ExpiryDate != nil && req.ExpiryDate.Before(time.Now()) {
		profile.Status = "expired"
	}
	
	if err := s.repo.CreateQualificationProfile(profile); err != nil {
		return nil, fmt.Errorf("failed to create qualification profile: %w", err)
	}
	
	return profile, nil
}

func (s *Service) GetQualificationProfiles(entityType string, entityID uint64) ([]*QualificationProfile, error) {
	return s.repo.GetQualificationProfiles(entityType, entityID)
}

// Expiry Management
func (s *Service) GetExpiryDashboard(institutionID uint64) (*ExpiryDashboardResponse, error) {
	// Get expiring soon (within 30 days)
	expiringSoon, err := s.repo.GetExpiringQualifications(30)
	if err != nil {
		return nil, fmt.Errorf("failed to get expiring qualifications: %w", err)
	}
	
	// Filter by institution
	var institutionExpiringSoon []*QualificationProfile
	for _, profile := range expiringSoon {
		if profile.InstitutionID == institutionID {
			institutionExpiringSoon = append(institutionExpiringSoon, profile)
		}
	}
	
	// Get expired qualifications
	expired, err := s.repo.GetExpiringQualifications(0)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired qualifications: %w", err)
	}
	
	var institutionExpired []*QualificationProfile
	for _, profile := range expired {
		if profile.InstitutionID == institutionID && profile.ExpiryDate != nil && profile.ExpiryDate.Before(time.Now()) {
			institutionExpired = append(institutionExpired, profile)
		}
	}
	
	return &ExpiryDashboardResponse{
		ExpiringSoon: institutionExpiringSoon,
		Expired:      institutionExpired,
		Deactivated:  []*QualificationProfile{}, // Will be populated by auto-deactivation
	}, nil
}

func (s *Service) ProcessExpiryEvents(institutionID uint64) error {
	// Get qualifications expiring in the next 7 days
	expiringSoon, err := s.repo.GetExpiringQualifications(7)
	if err != nil {
		return fmt.Errorf("failed to get expiring qualifications: %w", err)
	}
	
	for _, profile := range expiringSoon {
		if profile.InstitutionID != institutionID {
			continue
		}
		
		// Create expiry event if not already exists
		event := &QualificationExpiryEvent{
			QualificationProfileID: profile.ID,
			EventType:              "expiring_soon",
			EventDate:              time.Now(),
		}
		
		// This would create events - implementation depends on requirements
		_ = event
	}
	
	// Process expired qualifications and deactivate entities
	for _, profile := range expiringSoon {
		if profile.ExpiryDate != nil && profile.ExpiryDate.Before(time.Now()) && profile.Status == "valid" {
			if err := s.repo.UpdateQualificationStatus(profile.ID, "expired"); err != nil {
				return fmt.Errorf("failed to update qualification status: %w", err)
			}
			
			// Deactivate the associated entity (client/supplier) if all qualifications are expired
			if err := s.checkAndDeactivateEntity(profile.EntityType, profile.EntityID, institutionID); err != nil {
				return fmt.Errorf("failed to check entity deactivation: %w", err)
			}
		}
	}
	
	return nil
}

func (s *Service) checkAndDeactivateEntity(entityType string, entityID uint64, institutionID uint64) error {
	profiles, err := s.repo.GetQualificationProfiles(entityType, entityID)
	if err != nil {
		return err
	}
	
	// Check if all qualifications are expired or suspended
	allExpired := true
	for _, profile := range profiles {
		if profile.Status == "valid" {
			allExpired = false
			break
		}
	}
	
	if allExpired {
		if entityType == "client" {
			return s.DeactivateClient(entityID, institutionID, 0) // System action
		} else if entityType == "supplier" {
			// Similar deactivation for suppliers
			supplier, err := s.repo.GetSupplier(entityID, institutionID)
			if err != nil {
				return err
			}
			supplier.Status = "inactive"
			return s.repo.UpdateSupplier(supplier)
		}
	}
	
	return nil
}

// Medication Restriction Management
func (s *Service) CreateMedicationRestriction(restriction *MedicationRestriction) error {
	if err := s.repo.CreateMedicationRestriction(restriction); err != nil {
		return fmt.Errorf("failed to create medication restriction: %w", err)
	}
	return nil
}

func (s *Service) CheckMedicationRestriction(req *RestrictionCheckRequest, institutionID uint64) (*RestrictionCheckResponse, error) {
	restriction, err := s.repo.GetMedicationRestriction(req.MedicationName, institutionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// No restriction found, medication is allowed
			return &RestrictionCheckResponse{Allowed: true}, nil
		}
		return nil, fmt.Errorf("failed to check medication restriction: %w", err)
	}
	
	response := &RestrictionCheckResponse{
		Allowed:         true,
		RestrictionType: restriction.RestrictionType,
		MaxQuantity:     restriction.MaxQuantity,
		MaxDaysSupply:   restriction.MaxDaysSupply,
	}
	
	// Parse required licenses
	if restriction.RequiredLicenses != "" {
		response.RequiredLicenses = strings.Split(restriction.RequiredLicenses, ",")
		for i, license := range response.RequiredLicenses {
			response.RequiredLicenses[i] = strings.TrimSpace(license)
		}
	}
	
	// Check quantity restrictions
	if restriction.MaxQuantity != nil && req.Quantity > *restriction.MaxQuantity {
		response.Allowed = false
		response.Reason = fmt.Sprintf("Maximum quantity allowed is %d", *restriction.MaxQuantity)
	}
	
	// Check days supply restrictions
	if restriction.MaxDaysSupply != nil && req.DaysSupply != nil && *req.DaysSupply > *restriction.MaxDaysSupply {
		response.Allowed = false
		response.Reason = fmt.Sprintf("Maximum days supply allowed is %d", *restriction.MaxDaysSupply)
	}
	
	// Check age restrictions
	if restriction.MinAge != nil && req.ClientAge != nil && *req.ClientAge < *restriction.MinAge {
		response.Allowed = false
		response.Reason = fmt.Sprintf("Minimum age required is %d", *restriction.MinAge)
	}
	
	// Check license requirements
	if len(response.RequiredLicenses) > 0 {
		response.Allowed = false
		response.Reason = fmt.Sprintf("License required: %s", strings.Join(response.RequiredLicenses, ", "))
	}
	
	return response, nil
}

// Prescription Management
func (s *Service) CreatePrescriptionRecord(req *CreatePrescriptionRequest, institutionID, userID uint64) (*PrescriptionRecord, error) {
	// Check medication restrictions first
	restrictionReq := &RestrictionCheckRequest{
		MedicationName: req.MedicationName,
		MedicationCode: req.MedicationCode,
		Quantity:       req.Quantity,
		DaysSupply:     req.DaysSupply,
	}
	
	restrictionResp, err := s.CheckMedicationRestriction(restrictionReq, institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to check medication restrictions: %w", err)
	}
	
	record := &PrescriptionRecord{
		InstitutionID:     institutionID,
		CaseID:           req.CaseID,
		ClientID:         req.ClientID,
		SupplierID:       req.SupplierID,
		MedicationName:   req.MedicationName,
		MedicationCode:   req.MedicationCode,
		Quantity:         req.Quantity,
		DaysSupply:       req.DaysSupply,
		PrescriptionDate: req.PrescriptionDate,
		PrescriberName:   req.PrescriberName,
		PrescriberLicense: req.PrescriberLicense,
		ValidationRequired: !restrictionResp.Allowed,
		CreatedBy:        userID,
	}
	
	if !restrictionResp.Allowed {
		record.ValidationRequired = true
	}
	
	if err := s.repo.CreatePrescriptionRecord(record); err != nil {
		return nil, fmt.Errorf("failed to create prescription record: %w", err)
	}
	
	// Check 7-day validation rule
	if err := s.checkSevenDayRule(req.ClientID, req.MedicationName, req.PrescriptionDate, record.ID, institutionID); err != nil {
		return nil, fmt.Errorf("7-day validation check failed: %w", err)
	}
	
	return record, nil
}

func (s *Service) checkSevenDayRule(clientID uint64, medicationName string, prescriptionDate time.Time, recordID, institutionID uint64) error {
	// Check if there's already a validation in the last 7 days
	validationDate := prescriptionDate
	exists, err := s.repo.CheckValidationLookback(clientID, medicationName, validationDate)
	if err != nil {
		return fmt.Errorf("failed to check validation lookback: %w", err)
	}
	
	if !exists {
		// Create validation lookback entry
		lookback := &ValidationLookback{
			InstitutionID:      institutionID,
			ClientID:           clientID,
			MedicationName:     medicationName,
			ValidationDate:     validationDate,
			PrescriptionRecordID: recordID,
		}
		
		if err := s.repo.CreateValidationLookback(lookback); err != nil {
			return fmt.Errorf("failed to create validation lookback: %w", err)
		}
	}
	
	return nil
}

func (s *Service) ValidatePrescription(prescriptionID uint64, req *ValidationRequest, userID uint64) error {
	return s.repo.ValidatePrescription(prescriptionID, req.Status, userID, req.ValidationNotes)
}

// Purchase Ledger Management
func (s *Service) CreatePurchaseLedgerEntry(req *CreatePurchaseLedgerRequest, institutionID, userID uint64) (*PurchaseLedger, error) {
	// Calculate total amount if not provided
	totalAmount := req.TotalAmount
	if totalAmount == nil && req.UnitPrice != nil {
		amount := float64(req.Quantity) * *req.UnitPrice
		totalAmount = &amount
	}
	
	entry := &PurchaseLedger{
		InstitutionID:          institutionID,
		CaseID:                req.CaseID,
		ClientID:              req.ClientID,
		SupplierID:            req.SupplierID,
		MedicationName:        req.MedicationName,
		Quantity:              req.Quantity,
		UnitPrice:             req.UnitPrice,
		TotalAmount:           totalAmount,
		PurchaseDate:          req.PurchaseDate,
		PrescriptionRecordID:  req.PrescriptionRecordID,
		Status:                "pending",
		ReferenceNumber:       req.ReferenceNumber,
		Notes:                 req.Notes,
		CreatedBy:             userID,
	}
	
	if err := s.repo.CreatePurchaseLedgerEntry(entry); err != nil {
		return nil, fmt.Errorf("failed to create purchase ledger entry: %w", err)
	}
	
	return entry, nil
}

func (s *Service) SearchPurchaseLedger(institutionID uint64, clientID *uint64, supplierID *uint64,
	medicationName string, status string, startDate, endDate *time.Time, limit, offset int) ([]*PurchaseLedger, error) {
	
	return s.repo.SearchPurchaseLedger(institutionID, clientID, supplierID, medicationName, status, startDate, endDate, limit, offset)
}
