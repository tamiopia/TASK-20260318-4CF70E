package validation

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers validation routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	validation := router.Group("/validation")
	{
		validation.POST("/purchase", h.ValidatePurchase)
		validation.GET("/purchase/:id", h.GetPurchaseValidation)
		validation.GET("/client/:id/report", h.GetClientValidationReport)
		validation.GET("/rules", h.GetValidationRules)
		validation.POST("/rules", h.CreateValidationRule)
		validation.PUT("/rules/:id", h.UpdateValidationRule)
		validation.GET("/violations", h.GetViolations)
		validation.GET("/config", h.GetValidationConfig)
		validation.PUT("/config", h.UpdateValidationConfig)
	}
}

// ValidatePurchase handles POST /validation/purchase
func (h *Handler) ValidatePurchase(c *gin.Context) {
	var purchase MedicationPurchase
	if err := c.ShouldBindJSON(&purchase); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set current time if not provided
	if purchase.PurchaseDate.IsZero() {
		purchase.PurchaseDate = time.Now()
	}

	result, err := h.service.ValidateMedicationPurchase(c.Request.Context(), &purchase)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"purchase_id": purchase.ID,
		"validation": result,
		"allowed": result.Status == ValidationStatusPassed,
	})
}

// GetPurchaseValidation handles GET /validation/purchase/:id
func (h *Handler) GetPurchaseValidation(c *gin.Context) {
	purchaseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid purchase ID"})
		return
	}

	// This would get validation result from repository
	// For now, return mock data
	c.JSON(http.StatusOK, gin.H{
		"purchase_id": purchaseID,
		"validation": ValidationResult{
			ID:            purchaseID,
			Status:        ValidationStatusPassed,
			Message:       "All validation checks passed",
			ValidatedAt:   time.Now(),
			Details: ValidationDetails{
				RuleName:   "Medication Purchase Validation",
				RuleType:   ValidationTypeMedicationPurchase,
				Confidence: 1.0,
				Warnings:   []string{},
				Recommendations: []string{},
			},
		},
	})
}

// GetClientValidationReport handles GET /validation/client/:id/report
func (h *Handler) GetClientValidationReport(c *gin.Context) {
	clientID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client ID"})
		return
	}

	// Parse date range
	startDate := time.Now().AddDate(0, -1, 0) // Last 30 days
	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if start, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			startDate = start
		}
	}

	endDate := time.Now()
	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if end, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			endDate = end
		}
	}

	report, err := h.service.GetValidationReport(c.Request.Context(), clientID, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetValidationRules handles GET /validation/rules
func (h *Handler) GetValidationRules(c *gin.Context) {
	ruleType := c.Query("type")
	
	// This would get validation rules from repository
	// For now, return mock data
	rules := []ValidationRule{
		{
			ID:            1,
			Name:          "7-Day Purchase Limit",
			Type:          ValidationTypeMedicationPurchase,
			Description:   "Limits medication purchases to maximum quantity within 7 days",
			RuleExpression: "total_quantity <= limit",
			Severity:      "HIGH",
			IsActive:      true,
			CreatedAt:     time.Now(),
			CreatedBy:     1,
		},
		{
			ID:            2,
			Name:          "Prescription Requirement",
			Type:          ValidationTypePrescription,
			Description:   "Requires valid prescription for certain medications",
			RuleExpression: "prescription_id != null AND prescription.status == 'ACTIVE'",
			Severity:      "CRITICAL",
			IsActive:      true,
			CreatedAt:     time.Now(),
			CreatedBy:     1,
		},
	}

	if ruleType != "" {
		// Filter by type
		filteredRules := []ValidationRule{}
		for _, rule := range rules {
			if string(rule.Type) == ruleType {
				filteredRules = append(filteredRules, rule)
			}
		}
		rules = filteredRules
	}

	c.JSON(http.StatusOK, gin.H{
		"rules": rules,
		"count": len(rules),
	})
}

// CreateValidationRule handles POST /validation/rules
func (h *Handler) CreateValidationRule(c *gin.Context) {
	var rule ValidationRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// This would create validation rule in repository
	// For now, return mock response
	rule.ID = uint64(time.Now().Unix())
	rule.CreatedAt = time.Now()
	rule.CreatedBy = 1

	c.JSON(http.StatusCreated, rule)
}

// UpdateValidationRule handles PUT /validation/rules/:id
func (h *Handler) UpdateValidationRule(c *gin.Context) {
	ruleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rule ID"})
		return
	}

	var rule ValidationRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// This would update validation rule in repository
	// For now, return mock response
	rule.ID = ruleID

	c.JSON(http.StatusOK, rule)
}

// GetViolations handles GET /validation/violations
func (h *Handler) GetViolations(c *gin.Context) {
	// Parse query parameters
	clientID := c.Query("client_id")
	medicationName := c.Query("medication_name")
	violationType := c.Query("violation_type")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// This would get violations from repository
	// For now, return mock data
	violations := []RestrictionViolation{
		{
			ViolationType:   "SEVEN_DAY_QUANTITY_LIMIT",
			MedicationName:  "Oxycodone",
			RuleName:        "7-Day Purchase Limit",
			RuleDescription: "Maximum quantity of 30 units per 7 days",
			ViolatedAt:      time.Now().Add(-24 * time.Hour),
			Severity:        "HIGH",
			Action:          "BLOCKED",
			Details:         "Total quantity 45 exceeds limit of 30",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"violations": violations,
		"count": len(violations),
		"filters": gin.H{
			"client_id":       clientID,
			"medication_name": medicationName,
			"violation_type": violationType,
			"start_date":     startDate,
			"end_date":       endDate,
		},
	})
}

// GetValidationConfig handles GET /validation/config
func (h *Handler) GetValidationConfig(c *gin.Context) {
	// This would get validation config from repository
	// For now, return default config
	c.JSON(http.StatusOK, gin.H{
		"seven_day_purchase_limit":     true,
		"seven_day_quantity_limit":     30,
		"prescription_required":        true,
		"controlled_substance_check":   true,
		"drug_interaction_check":      true,
		"allergy_check":                true,
		"age_verification":             true,
		"license_validation":           true,
		"automatic_blocking":            true,
		"warning_threshold":            0.8,
		"block_threshold":              0.9,
	})
}

// UpdateValidationConfig handles PUT /validation/config
func (h *Handler) UpdateValidationConfig(c *gin.Context) {
	var config ValidationConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// This would update validation config in repository
	// For now, return mock response
	c.JSON(http.StatusOK, gin.H{
		"message": "Validation configuration updated successfully",
		"config": config,
	})
}
