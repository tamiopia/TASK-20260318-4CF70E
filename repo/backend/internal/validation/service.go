package validation

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	purchaseRepo      PurchaseRepository
	prescriptionRepo  PrescriptionRepository
	validationRepo    ValidationRepository
	restrictionRepo   RestrictionRepository
	config            ValidationConfig
}

type PurchaseRepository interface {
	GetPurchaseHistory(ctx context.Context, clientID uint64, medicationName string, days int) ([]*MedicationPurchase, error)
	CreatePurchase(ctx context.Context, purchase *MedicationPurchase) error
	GetPurchase(ctx context.Context, purchaseID uint64) (*MedicationPurchase, error)
}

type PrescriptionRepository interface {
	GetActivePrescription(ctx context.Context, clientID uint64, medicationName string) (*Prescription, error)
	GetPrescription(ctx context.Context, prescriptionID uint64) (*Prescription, error)
}

type ValidationRepository interface {
	CreateValidationResult(ctx context.Context, result *ValidationResult) error
	GetValidationRule(ctx context.Context, ruleType ValidationType) (*ValidationRule, error)
}

type RestrictionRepository interface {
	GetMedicationRestriction(ctx context.Context, medicationName string) (*MedicationRestriction, error)
	LogViolation(ctx context.Context, violation *RestrictionViolation) error
}

type MedicationRestriction struct {
	Name                string    `json:"name"`
	RestrictionType     string    `json:"restriction_type"` // CONTROLLED, PRESCRIPTION_ONLY, QUANTITY_LIMIT, TIME_LIMIT
	MaxQuantity         int       `json:"max_quantity"`
	TimeWindow          int       `json:"time_window"`        // in days
	RequiresPrescription bool     `json:"requires_prescription"`
	AgeRestriction      *int      `json:"age_restriction"`
	DrugInteractions    []string  `json:"drug_interactions"`
	AllergyWarnings     []string  `json:"allergy_warnings"`
}

func NewService(purchaseRepo PurchaseRepository, prescriptionRepo PrescriptionRepository, validationRepo ValidationRepository, restrictionRepo RestrictionRepository, config ValidationConfig) *Service {
	return &Service{
		purchaseRepo:     purchaseRepo,
		prescriptionRepo: prescriptionRepo,
		validationRepo:   validationRepo,
		restrictionRepo:  restrictionRepo,
		config:          config,
	}
}

// ValidateMedicationPurchase validates a medication purchase against all rules
func (s *Service) ValidateMedicationPurchase(ctx context.Context, purchase *MedicationPurchase) (*ValidationResult, error) {
	startTime := time.Now()
	
	result := &ValidationResult{
		EntityID:      purchase.ID,
		EntityType:    "medication_purchase",
		ValidatedAt:   startTime,
		ValidatedBy:   1, // System user
		InstitutionID: purchase.InstitutionID,
		Details: ValidationDetails{
			InputData: map[string]interface{}{
				"client_id":        purchase.ClientID,
				"medication_name":  purchase.MedicationName,
				"quantity":         purchase.Quantity,
				"purchase_date":    purchase.PurchaseDate,
				"prescription_id":  purchase.PrescriptionID,
			},
			Warnings:       []string{},
			Recommendations: []string{},
		},
	}

	// 1. Check 7-day purchase limit
	if s.config.SevenDayPurchaseLimit {
		violation, err := s.validateSevenDayLimit(ctx, purchase)
		if err != nil {
			return nil, fmt.Errorf("failed to validate 7-day limit: %w", err)
		}
		
		if violation != nil {
			result.Status = ValidationStatusFailed
			result.Message = violation.Details
			result.Details.Warnings = append(result.Details.Warnings, violation.ViolationType)
			result.Details.Recommendations = append(result.Details.Recommendations, "Purchase blocked due to 7-day limit violation")
			
			// Log violation
			go s.restrictionRepo.LogViolation(ctx, violation)
			
			return result, nil
		}
	}

	// 2. Check prescription requirement
	if s.config.PrescriptionRequired {
		valid, err := s.validatePrescriptionRequirement(ctx, purchase)
		if err != nil {
			return nil, fmt.Errorf("failed to validate prescription: %w", err)
		}
		
		if !valid {
			result.Status = ValidationStatusFailed
			result.Message = "Prescription required for this medication"
			result.Details.Warnings = append(result.Details.Warnings, "Missing prescription")
			result.Details.Recommendations = append(result.Details.Recommendations, "Obtain valid prescription before purchase")
			
			return result, nil
		}
	}

	// 3. Check controlled substance restrictions
	if s.config.ControlledSubstanceCheck {
		violation, err := s.validateControlledSubstance(ctx, purchase)
		if err != nil {
			return nil, fmt.Errorf("failed to validate controlled substance: %w", err)
		}
		
		if violation != nil {
			result.Status = ValidationStatusFailed
			result.Message = "Controlled substance restriction violation"
			result.Details.Warnings = append(result.Details.Warnings, "Controlled substance violation")
			result.Details.Recommendations = append(result.Details.Recommendations, "Verify authorization and documentation")
			
			// Log violation
			go s.restrictionRepo.LogViolation(ctx, violation)
			
			return result, nil
		}
	}

	// 4. Check drug interactions
	if s.config.DrugInteractionCheck {
		warnings, err := s.validateDrugInteractions(ctx, purchase)
		if err != nil {
			return nil, fmt.Errorf("failed to validate drug interactions: %w", err)
		}
		
		if len(warnings) > 0 {
			result.Details.Warnings = append(result.Details.Warnings, warnings...)
		}
	}

	// 5. Check allergies
	if s.config.AllergyCheck {
		warnings, err := s.validateAllergies(ctx, purchase)
		if err != nil {
			return nil, fmt.Errorf("failed to validate allergies: %w", err)
		}
		
		if len(warnings) > 0 {
			result.Details.Warnings = append(result.Details.Warnings, warnings...)
			result.Status = ValidationStatusWarning
		}
	}

	// 6. Check age verification
	if s.config.AgeVerification {
		valid, err := s.validateAgeRequirement(ctx, purchase)
		if err != nil {
			return nil, fmt.Errorf("failed to validate age: %w", err)
		}
		
		if !valid {
			result.Status = ValidationStatusFailed
			result.Message = "Age requirement not met"
			result.Details.Warnings = append(result.Details.Warnings, "Age restriction violation")
			result.Details.Recommendations = append(result.Details.Recommendations, "Verify client age and authorization")
			
			return result, nil
		}
	}

	// If all validations pass
	result.Status = ValidationStatusPassed
	result.Message = "All validation checks passed"
	result.Details.Confidence = 1.0

	// Save validation result
	if err := s.validationRepo.CreateValidationResult(ctx, result); err != nil {
		return nil, fmt.Errorf("failed to save validation result: %w", err)
	}

	return result, nil
}

// validateSevenDayLimit validates the 7-day purchase limit
func (s *Service) validateSevenDayLimit(ctx context.Context, purchase *MedicationPurchase) (*RestrictionViolation, error) {
	// Get purchase history for the last 7 days
	purchases, err := s.purchaseRepo.GetPurchaseHistory(ctx, purchase.ClientID, purchase.MedicationName, 7)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase history: %w", err)
	}

	// Calculate total quantity in last 7 days
	totalQuantity := purchase.Quantity
	for _, histPurchase := range purchases {
		totalQuantity += histPurchase.Quantity
	}

	// Check against limit
	if totalQuantity > s.config.SevenDayQuantityLimit {
		return &RestrictionViolation{
			ViolationType:   "SEVEN_DAY_QUANTITY_LIMIT",
			MedicationName:  purchase.MedicationName,
			RuleName:        "7-Day Purchase Limit",
			RuleDescription: fmt.Sprintf("Maximum quantity of %d units per 7 days", s.config.SevenDayQuantityLimit),
			ViolatedAt:      time.Now(),
			Severity:        "HIGH",
			Action:          "BLOCKED",
			Details:         fmt.Sprintf("Total quantity %d exceeds limit of %d", totalQuantity, s.config.SevenDayQuantityLimit),
		}, nil
	}

	return nil, nil
}

// validatePrescriptionRequirement validates prescription requirement
func (s *Service) validatePrescriptionRequirement(ctx context.Context, purchase *MedicationPurchase) (bool, error) {
	if purchase.PrescriptionID == nil {
		return false, nil
	}

	prescription, err := s.prescriptionRepo.GetPrescription(ctx, *purchase.PrescriptionID)
	if err != nil {
		return false, fmt.Errorf("failed to get prescription: %w", err)
	}

	// Check if prescription is valid
	if prescription.Status != "ACTIVE" {
		return false, nil
	}

	// Check if prescription is expired
	if time.Now().After(prescription.ExpiresAt) {
		return false, nil
	}

	// Check if prescription matches medication
	if prescription.MedicationName != purchase.MedicationName {
		return false, nil
	}

	// Check if prescription has refills available
	if prescription.RefillsUsed >= prescription.RefillsAllowed {
		return false, nil
	}

	return true, nil
}

// validateControlledSubstance validates controlled substance restrictions
func (s *Service) validateControlledSubstance(ctx context.Context, purchase *MedicationPurchase) (*RestrictionViolation, error) {
	restriction, err := s.restrictionRepo.GetMedicationRestriction(ctx, purchase.MedicationName)
	if err != nil {
		return nil, fmt.Errorf("failed to get medication restriction: %w", err)
	}

	if restriction == nil || restriction.RestrictionType != "CONTROLLED" {
		return nil, nil // Not a controlled substance
	}

	// Check if prescription is required and present
	if restriction.RequiresPrescription && purchase.PrescriptionID == nil {
		return &RestrictionViolation{
			ViolationType:   "CONTROLLED_SUBSTANCE_NO_PRESCRIPTION",
			MedicationName:  purchase.MedicationName,
			RuleName:        "Controlled Substance Requirement",
			RuleDescription: "Prescription required for controlled substances",
			ViolatedAt:      time.Now(),
			Severity:        "CRITICAL",
			Action:          "BLOCKED",
			Details:         "Controlled substance requires valid prescription",
		}, nil
	}

	// Check quantity limits
	if restriction.MaxQuantity > 0 && purchase.Quantity > restriction.MaxQuantity {
		return &RestrictionViolation{
			ViolationType:   "CONTROLLED_SUBSTANCE_QUANTITY_LIMIT",
			MedicationName:  purchase.MedicationName,
			RuleName:        "Controlled Substance Quantity Limit",
			RuleDescription: fmt.Sprintf("Maximum quantity of %d units", restriction.MaxQuantity),
			ViolatedAt:      time.Now(),
			Severity:        "HIGH",
			Action:          "BLOCKED",
			Details:         fmt.Sprintf("Quantity %d exceeds maximum allowed %d", purchase.Quantity, restriction.MaxQuantity),
		}, nil
	}

	return nil, nil
}

// validateDrugInteractions checks for potential drug interactions
func (s *Service) validateDrugInteractions(ctx context.Context, purchase *MedicationPurchase) ([]string, error) {
	restriction, err := s.restrictionRepo.GetMedicationRestriction(ctx, purchase.MedicationName)
	if err != nil {
		return nil, fmt.Errorf("failed to get medication restriction: %w", err)
	}

	if restriction == nil || len(restriction.DrugInteractions) == 0 {
		return []string{}, nil
	}

	// Get client's recent medication purchases
	recentPurchases, err := s.purchaseRepo.GetPurchaseHistory(ctx, purchase.ClientID, "", 30) // Last 30 days
	if err != nil {
		return nil, fmt.Errorf("failed to get recent purchases: %w", err)
	}

	var warnings []string
	for _, interaction := range restriction.DrugInteractions {
		for _, recentPurchase := range recentPurchases {
			if recentPurchase.MedicationName == interaction {
				warnings = append(warnings, fmt.Sprintf("Potential interaction with %s", interaction))
			}
		}
	}

	return warnings, nil
}

// validateAllergies checks for potential allergic reactions
func (s *Service) validateAllergies(ctx context.Context, purchase *MedicationPurchase) ([]string, error) {
	restriction, err := s.restrictionRepo.GetMedicationRestriction(ctx, purchase.MedicationName)
	if err != nil {
		return nil, fmt.Errorf("failed to get medication restriction: %w", err)
	}

	if restriction == nil || len(restriction.AllergyWarnings) == 0 {
		return []string{}, nil
	}

	// This would check client's allergy records
	// For now, return empty warnings (would need client allergy repository)
	return []string{}, nil
}

// validateAgeRequirement validates age-based restrictions
func (s *Service) validateAgeRequirement(ctx context.Context, purchase *MedicationPurchase) (bool, error) {
	restriction, err := s.restrictionRepo.GetMedicationRestriction(ctx, purchase.MedicationName)
	if err != nil {
		return false, fmt.Errorf("failed to get medication restriction: %w", err)
	}

	if restriction == nil || restriction.AgeRestriction == nil {
		return true, nil // No age restriction
	}

	// This would check client's age
	// For now, return true (would need client repository with age information)
	return true, nil
}

// GetValidationReport generates a validation report for a client
func (s *Service) GetValidationReport(ctx context.Context, clientID uint64, startDate, endDate time.Time) (*ValidationReport, error) {
	// This would generate a comprehensive validation report
	// For now, return mock data
	return &ValidationReport{
		ClientID:        clientID,
		StartDate:       startDate,
		EndDate:         endDate,
		TotalPurchases: 0,
		ValidatedPurchases: 0,
		Violations:      []RestrictionViolation{},
		Warnings:        []string{},
		GeneratedAt:     time.Now(),
	}, nil
}

type ValidationReport struct {
	ClientID            uint64              `json:"client_id"`
	StartDate           time.Time           `json:"start_date"`
	EndDate             time.Time           `json:"end_date"`
	TotalPurchases      int                 `json:"total_purchases"`
	ValidatedPurchases int                 `json:"validated_purchases"`
	Violations          []RestrictionViolation `json:"violations"`
	Warnings            []string            `json:"warnings"`
	GeneratedAt         time.Time           `json:"generated_at"`
}
