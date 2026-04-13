package compliance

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

// Client operations
func (r *Repository) CreateClient(client *Client) error {
	query := `
		INSERT INTO clients (institution_id, department_id, team_id, name, code, contact_person, 
			contact_phone, contact_email, address, status, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query, client.InstitutionID, client.DepartmentID, client.TeamID,
		client.Name, client.Code, client.ContactPerson, client.ContactPhone, client.ContactEmail,
		client.Address, client.Status, client.CreatedBy, client.UpdatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	client.ID = uint64(id)
	return nil
}

func (r *Repository) GetClient(id uint64, institutionID uint64) (*Client, error) {
	query := `
		SELECT id, institution_id, department_id, team_id, name, code, contact_person, 
			contact_phone, contact_email, address, status, created_at, created_by, 
			updated_at, updated_by, deleted_at
		FROM clients 
		WHERE id = ? AND institution_id = ? AND deleted_at IS NULL
	`
	
	client := &Client{}
	err := r.db.QueryRow(query, id, institutionID).Scan(
		&client.ID, &client.InstitutionID, &client.DepartmentID, &client.TeamID,
		&client.Name, &client.Code, &client.ContactPerson, &client.ContactPhone,
		&client.ContactEmail, &client.Address, &client.Status, &client.CreatedAt,
		&client.CreatedBy, &client.UpdatedAt, &client.UpdatedBy, &client.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (r *Repository) ListClients(institutionID uint64, departmentID *uint64, teamID *uint64, 
	status string, limit, offset int) ([]*Client, error) {
	
	query := `
		SELECT id, institution_id, department_id, team_id, name, code, contact_person, 
			contact_phone, contact_email, address, status, created_at, created_by, 
			updated_at, updated_by, deleted_at
		FROM clients 
		WHERE institution_id = ? AND deleted_at IS NULL
	`
	args := []interface{}{institutionID}
	
	if departmentID != nil {
		query += " AND department_id = ?"
		args = append(args, *departmentID)
	}
	if teamID != nil {
		query += " AND team_id = ?"
		args = append(args, *teamID)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	
	query += " ORDER BY name LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var clients []*Client
	for rows.Next() {
		client := &Client{}
		err := rows.Scan(
			&client.ID, &client.InstitutionID, &client.DepartmentID, &client.TeamID,
			&client.Name, &client.Code, &client.ContactPerson, &client.ContactPhone,
			&client.ContactEmail, &client.Address, &client.Status, &client.CreatedAt,
			&client.CreatedBy, &client.UpdatedAt, &client.UpdatedBy, &client.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		clients = append(clients, client)
	}
	return clients, nil
}

func (r *Repository) UpdateClient(client *Client) error {
	query := `
		UPDATE clients SET 
			department_id = ?, team_id = ?, name = ?, code = ?, contact_person = ?,
			contact_phone = ?, contact_email = ?, address = ?, status = ?, 
			updated_at = CURRENT_TIMESTAMP, updated_by = ?
		WHERE id = ? AND institution_id = ?
	`
	
	_, err := r.db.Exec(query, client.DepartmentID, client.TeamID, client.Name, client.Code,
		client.ContactPerson, client.ContactPhone, client.ContactEmail, client.Address,
		client.Status, client.UpdatedBy, client.ID, client.InstitutionID)
	return err
}

// Supplier operations
func (r *Repository) CreateSupplier(supplier *Supplier) error {
	query := `
		INSERT INTO suppliers (institution_id, department_id, team_id, name, code, license_number,
			contact_person, contact_phone, contact_email, address, status, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query, supplier.InstitutionID, supplier.DepartmentID, supplier.TeamID,
		supplier.Name, supplier.Code, supplier.LicenseNumber, supplier.ContactPerson,
		supplier.ContactPhone, supplier.ContactEmail, supplier.Address, supplier.Status,
		supplier.CreatedBy, supplier.UpdatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	supplier.ID = uint64(id)
	return nil
}

func (r *Repository) GetSupplier(id uint64, institutionID uint64) (*Supplier, error) {
	query := `
		SELECT id, institution_id, department_id, team_id, name, code, license_number,
			contact_person, contact_phone, contact_email, address, status, created_at, 
			created_by, updated_at, updated_by, deleted_at
		FROM suppliers 
		WHERE id = ? AND institution_id = ? AND deleted_at IS NULL
	`
	
	supplier := &Supplier{}
	err := r.db.QueryRow(query, id, institutionID).Scan(
		&supplier.ID, &supplier.InstitutionID, &supplier.DepartmentID, &supplier.TeamID,
		&supplier.Name, &supplier.Code, &supplier.LicenseNumber, &supplier.ContactPerson,
		&supplier.ContactPhone, &supplier.ContactEmail, &supplier.Address, &supplier.Status,
		&supplier.CreatedAt, &supplier.CreatedBy, &supplier.UpdatedAt, &supplier.UpdatedBy,
		&supplier.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return supplier, nil
}

func (r *Repository) ListSuppliers(institutionID uint64, departmentID *uint64, teamID *uint64,
	status string, limit, offset int) ([]*Supplier, error) {
	
	query := `
		SELECT id, institution_id, department_id, team_id, name, code, license_number,
			contact_person, contact_phone, contact_email, address, status, created_at, 
			created_by, updated_at, updated_by, deleted_at
		FROM suppliers 
		WHERE institution_id = ? AND deleted_at IS NULL
	`
	args := []interface{}{institutionID}
	
	if departmentID != nil {
		query += " AND department_id = ?"
		args = append(args, *departmentID)
	}
	if teamID != nil {
		query += " AND team_id = ?"
		args = append(args, *teamID)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	
	query += " ORDER BY name LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var suppliers []*Supplier
	for rows.Next() {
		supplier := &Supplier{}
		err := rows.Scan(
			&supplier.ID, &supplier.InstitutionID, &supplier.DepartmentID, &supplier.TeamID,
			&supplier.Name, &supplier.Code, &supplier.LicenseNumber, &supplier.ContactPerson,
			&supplier.ContactPhone, &supplier.ContactEmail, &supplier.Address, &supplier.Status,
			&supplier.CreatedAt, &supplier.CreatedBy, &supplier.UpdatedAt, &supplier.UpdatedBy,
			&supplier.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		suppliers = append(suppliers, supplier)
	}
	return suppliers, nil
}

// Qualification Profile operations
func (r *Repository) CreateQualificationProfile(profile *QualificationProfile) error {
	query := `
		INSERT INTO qualification_profiles (institution_id, department_id, team_id, entity_type,
			entity_id, qualification_type, qualification_number, issued_date, expiry_date,
			issuing_authority, status, notes, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query, profile.InstitutionID, profile.DepartmentID, profile.TeamID,
		profile.EntityType, profile.EntityID, profile.QualificationType, profile.QualificationNumber,
		profile.IssuedDate, profile.ExpiryDate, profile.IssuingAuthority, profile.Status,
		profile.Notes, profile.CreatedBy, profile.UpdatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	profile.ID = uint64(id)
	return nil
}

func (r *Repository) GetQualificationProfiles(entityType string, entityID uint64) ([]*QualificationProfile, error) {
	query := `
		SELECT id, institution_id, department_id, team_id, entity_type, entity_id,
			qualification_type, qualification_number, issued_date, expiry_date,
			issuing_authority, status, notes, created_at, created_by, updated_at, updated_by
		FROM qualification_profiles 
		WHERE entity_type = ? AND entity_id = ?
		ORDER BY created_at DESC
	`
	
	rows, err := r.db.Query(query, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var profiles []*QualificationProfile
	for rows.Next() {
		profile := &QualificationProfile{}
		err := rows.Scan(
			&profile.ID, &profile.InstitutionID, &profile.DepartmentID, &profile.TeamID,
			&profile.EntityType, &profile.EntityID, &profile.QualificationType,
			&profile.QualificationNumber, &profile.IssuedDate, &profile.ExpiryDate,
			&profile.IssuingAuthority, &profile.Status, &profile.Notes, &profile.CreatedAt,
			&profile.CreatedBy, &profile.UpdatedAt, &profile.UpdatedBy,
		)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

func (r *Repository) GetExpiringQualifications(days int) ([]*QualificationProfile, error) {
	query := `
		SELECT id, institution_id, department_id, team_id, entity_type, entity_id,
			qualification_type, qualification_number, issued_date, expiry_date,
			issuing_authority, status, notes, created_at, created_by, updated_at, updated_by
		FROM qualification_profiles 
		WHERE expiry_date IS NOT NULL 
		AND expiry_date BETWEEN CURDATE() AND DATE_ADD(CURDATE(), INTERVAL ? DAY)
		AND status = 'valid'
		ORDER BY expiry_date ASC
	`
	
	rows, err := r.db.Query(query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var profiles []*QualificationProfile
	for rows.Next() {
		profile := &QualificationProfile{}
		err := rows.Scan(
			&profile.ID, &profile.InstitutionID, &profile.DepartmentID, &profile.TeamID,
			&profile.EntityType, &profile.EntityID, &profile.QualificationType,
			&profile.QualificationNumber, &profile.IssuedDate, &profile.ExpiryDate,
			&profile.IssuingAuthority, &profile.Status, &profile.Notes, &profile.CreatedAt,
			&profile.CreatedBy, &profile.UpdatedAt, &profile.UpdatedBy,
		)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

func (r *Repository) UpdateQualificationStatus(profileID uint64, status string) error {
	query := `UPDATE qualification_profiles SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.db.Exec(query, status, profileID)
	return err
}

// Medication Restriction operations
func (r *Repository) CreateMedicationRestriction(restriction *MedicationRestriction) error {
	query := `
		INSERT INTO medication_restrictions (institution_id, department_id, team_id, medication_name,
			medication_code, restriction_type, max_quantity, max_days_supply, min_age,
			required_licenses, description, status, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query, restriction.InstitutionID, restriction.DepartmentID,
		restriction.TeamID, restriction.MedicationName, restriction.MedicationCode,
		restriction.RestrictionType, restriction.MaxQuantity, restriction.MaxDaysSupply,
		restriction.MinAge, restriction.RequiredLicenses, restriction.Description,
		restriction.Status, restriction.CreatedBy, restriction.UpdatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	restriction.ID = uint64(id)
	return nil
}

func (r *Repository) GetMedicationRestriction(medicationName string, institutionID uint64) (*MedicationRestriction, error) {
	query := `
		SELECT id, institution_id, department_id, team_id, medication_name, medication_code,
			restriction_type, max_quantity, max_days_supply, min_age, required_licenses,
			description, status, created_at, created_by, updated_at, updated_by
		FROM medication_restrictions 
		WHERE medication_name = ? AND institution_id = ? AND status = 'active'
	`
	
	restriction := &MedicationRestriction{}
	err := r.db.QueryRow(query, medicationName, institutionID).Scan(
		&restriction.ID, &restriction.InstitutionID, &restriction.DepartmentID,
		&restriction.TeamID, &restriction.MedicationName, &restriction.MedicationCode,
		&restriction.RestrictionType, &restriction.MaxQuantity, &restriction.MaxDaysSupply,
		&restriction.MinAge, &restriction.RequiredLicenses, &restriction.Description,
		&restriction.Status, &restriction.CreatedAt, &restriction.CreatedBy,
		&restriction.UpdatedAt, &restriction.UpdatedBy,
	)
	if err != nil {
		return nil, err
	}
	return restriction, nil
}

// Prescription Record operations
func (r *Repository) CreatePrescriptionRecord(record *PrescriptionRecord) error {
	query := `
		INSERT INTO prescription_records (institution_id, department_id, team_id, case_id,
			client_id, supplier_id, medication_name, medication_code, quantity, days_supply,
			prescription_date, prescriber_name, prescriber_license, validation_required,
			created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query, record.InstitutionID, record.DepartmentID, record.TeamID,
		record.CaseID, record.ClientID, record.SupplierID, record.MedicationName,
		record.MedicationCode, record.Quantity, record.DaysSupply, record.PrescriptionDate,
		record.PrescriberName, record.PrescriberLicense, record.ValidationRequired,
		record.CreatedBy)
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

func (r *Repository) ValidatePrescription(prescriptionID uint64, status string, validatedBy uint64, notes string) error {
	query := `
		UPDATE prescription_records 
		SET validation_status = ?, validated_at = CURRENT_TIMESTAMP, validated_by = ?, validation_notes = ?
		WHERE id = ?
	`
	_, err := r.db.Exec(query, status, validatedBy, notes, prescriptionID)
	return err
}

func (r *Repository) CheckValidationLookback(clientID uint64, medicationName string, validationDate time.Time) (bool, error) {
	query := `
		SELECT COUNT(*) FROM validation_lookback 
		WHERE client_id = ? AND medication_name = ? AND validation_date = ?
	`
	
	var count int
	err := r.db.QueryRow(query, clientID, medicationName, validationDate).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) CreateValidationLookback(lookback *ValidationLookback) error {
	query := `
		INSERT INTO validation_lookback (institution_id, client_id, medication_name, 
			validation_date, prescription_record_id)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query, lookback.InstitutionID, lookback.ClientID,
		lookback.MedicationName, lookback.ValidationDate, lookback.PrescriptionRecordID)
	return err
}

// Purchase Ledger operations
func (r *Repository) CreatePurchaseLedgerEntry(entry *PurchaseLedger) error {
	query := `
		INSERT INTO purchase_ledger (institution_id, department_id, team_id, case_id,
			client_id, supplier_id, medication_name, quantity, unit_price, total_amount,
			purchase_date, prescription_record_id, status, reference_number, notes, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query, entry.InstitutionID, entry.DepartmentID, entry.TeamID,
		entry.CaseID, entry.ClientID, entry.SupplierID, entry.MedicationName,
		entry.Quantity, entry.UnitPrice, entry.TotalAmount, entry.PurchaseDate,
		entry.PrescriptionRecordID, entry.Status, entry.ReferenceNumber, entry.Notes,
		entry.CreatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	entry.ID = uint64(id)
	return nil
}

func (r *Repository) SearchPurchaseLedger(institutionID uint64, clientID *uint64, supplierID *uint64,
	medicationName string, status string, startDate, endDate *time.Time, limit, offset int) ([]*PurchaseLedger, error) {
	
	query := `
		SELECT id, institution_id, department_id, team_id, case_id, client_id, supplier_id,
			medication_name, quantity, unit_price, total_amount, purchase_date, 
			prescription_record_id, status, reference_number, notes, created_at, created_by,
			updated_at, updated_by
		FROM purchase_ledger 
		WHERE institution_id = ?
	`
	args := []interface{}{institutionID}
	
	if clientID != nil {
		query += " AND client_id = ?"
		args = append(args, *clientID)
	}
	if supplierID != nil {
		query += " AND supplier_id = ?"
		args = append(args, *supplierID)
	}
	if medicationName != "" {
		query += " AND medication_name LIKE ?"
		args = append(args, "%"+medicationName+"%")
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	if startDate != nil {
		query += " AND purchase_date >= ?"
		args = append(args, *startDate)
	}
	if endDate != nil {
		query += " AND purchase_date <= ?"
		args = append(args, *endDate)
	}
	
	query += " ORDER BY purchase_date DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var entries []*PurchaseLedger
	for rows.Next() {
		entry := &PurchaseLedger{}
		err := rows.Scan(
			&entry.ID, &entry.InstitutionID, &entry.DepartmentID, &entry.TeamID,
			&entry.CaseID, &entry.ClientID, &entry.SupplierID, &entry.MedicationName,
			&entry.Quantity, &entry.UnitPrice, &entry.TotalAmount, &entry.PurchaseDate,
			&entry.PrescriptionRecordID, &entry.Status, &entry.ReferenceNumber,
			&entry.Notes, &entry.CreatedAt, &entry.CreatedBy, &entry.UpdatedAt,
			&entry.UpdatedBy,
		)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
