package validation

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ValidationMiddleware provides input validation for all endpoints
type ValidationMiddleware struct {
	validator *InputValidator
}

func NewValidationMiddleware(validator *InputValidator) *ValidationMiddleware {
	return &ValidationMiddleware{validator: validator}
}

// ValidateClientInput validates client creation/update input
func (m *ValidationMiddleware) ValidateClientInput() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Name        string `json:"name" binding:"required"`
			Email       string `json:"email" binding:"required"`
			Phone       string `json:"phone" binding:"required"`
			Address     string `json:"address" binding:"required"`
			ContactPerson *string `json:"contact_person"`
			ContactPhone *string `json:"contact_phone"`
			ContactEmail *string `json:"contact_email"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
			c.Abort()
			return
		}

		// Validate main client data
		result := m.validator.ValidateClientInput(input.Name, input.Email, input.Phone, input.Address)
		if !result.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "validation failed",
				"errors": result.Errors,
			})
			c.Abort()
			return
		}

		// Validate optional contact person if provided
		if input.ContactPerson != nil && *input.ContactPerson != "" {
			nameResult := m.validator.ValidateName(*input.ContactPerson, "contact person")
			if !nameResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "contact person validation failed",
					"errors": nameResult.Errors,
				})
				c.Abort()
				return
			}
		}

		// Validate optional contact phone if provided
		if input.ContactPhone != nil && *input.ContactPhone != "" {
			phoneResult := m.validator.ValidatePhone(*input.ContactPhone)
			if !phoneResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "contact phone validation failed",
					"errors": phoneResult.Errors,
				})
				c.Abort()
				return
			}
		}

		// Validate optional contact email if provided
		if input.ContactEmail != nil && *input.ContactEmail != "" {
			emailResult := m.validator.ValidateEmail(*input.ContactEmail)
			if !emailResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "contact email validation failed",
					"errors": emailResult.Errors,
				})
				c.Abort()
				return
			}
		}

		// Store sanitized data
		c.Set("sanitized_name", m.validator.SanitizeString(input.Name))
		c.Set("sanitized_email", m.validator.SanitizeString(input.Email))
		c.Set("sanitized_phone", m.validator.SanitizeString(input.Phone))
		c.Set("sanitized_address", m.validator.SanitizeString(input.Address))

		c.Next()
	}
}

// ValidateSupplierInput validates supplier creation/update input
func (m *ValidationMiddleware) ValidateSupplierInput() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Name         string `json:"name" binding:"required"`
			Code         string `json:"code" binding:"required"`
			LicenseNumber *string `json:"license_number"`
			ContactPerson *string `json:"contact_person"`
			ContactPhone  *string `json:"contact_phone"`
			ContactEmail  *string `json:"contact_email"`
			Address       *string `json:"address"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
			c.Abort()
			return
		}

		// Validate name
		nameResult := m.validator.ValidateName(input.Name, "supplier name")
		if !nameResult.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "supplier name validation failed",
				"errors": nameResult.Errors,
			})
			c.Abort()
			return
		}

		// Validate code (alphanumeric only)
		if !regexp.MustCompile(`^[A-Z0-9]{3,20}$`).MatchString(strings.ToUpper(input.Code)) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "supplier code must be 3-20 alphanumeric characters",
			})
			c.Abort()
			return
		}

		// Validate optional fields
		if input.LicenseNumber != nil && *input.LicenseNumber != "" {
			if len(*input.LicenseNumber) < 5 || len(*input.LicenseNumber) > 50 {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "license number length invalid",
				})
				c.Abort()
				return
			}
		}

		if input.ContactPerson != nil && *input.ContactPerson != "" {
			nameResult := m.validator.ValidateName(*input.ContactPerson, "contact person")
			if !nameResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "contact person validation failed",
					"errors": nameResult.Errors,
				})
				c.Abort()
				return
			}
		}

		if input.ContactPhone != nil && *input.ContactPhone != "" {
			phoneResult := m.validator.ValidatePhone(*input.ContactPhone)
			if !phoneResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "contact phone validation failed",
					"errors": phoneResult.Errors,
				})
				c.Abort()
				return
			}
		}

		if input.ContactEmail != nil && *input.ContactEmail != "" {
			emailResult := m.validator.ValidateEmail(*input.ContactEmail)
			if !emailResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "contact email validation failed",
					"errors": emailResult.Errors,
				})
				c.Abort()
				return
			}
		}

		if input.Address != nil && *input.Address != "" {
			addressResult := m.validator.ValidateAddress(*input.Address)
			if !addressResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "address validation failed",
					"errors": addressResult.Errors,
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// ValidateCaseInput validates case creation/update input
func (m *ValidationMiddleware) ValidateCaseInput() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Title       string `json:"title" binding:"required"`
			Description string `json:"description" binding:"required"`
			ClientID    uint64 `json:"client_id" binding:"required"`
			Priority    string `json:"priority" binding:"required"`
			DueDate     *string `json:"due_date"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
			c.Abort()
			return
		}

		// Validate title
		if len(strings.TrimSpace(input.Title)) < 3 || len(input.Title) > 200 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "title must be between 3 and 200 characters",
			})
			c.Abort()
			return
		}

		// Validate description
		descResult := m.validator.ValidateDescription(input.Description, 2000)
		if !descResult.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "description validation failed",
				"errors": descResult.Errors,
			})
			c.Abort()
			return
		}

		// Validate priority
		validPriorities := []string{"low", "medium", "high"}
		isValidPriority := false
		for _, p := range validPriorities {
			if strings.ToLower(input.Priority) == p {
				isValidPriority = true
				break
			}
		}
		if !isValidPriority {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "priority must be low, medium, or high",
			})
			c.Abort()
			return
		}

		// Validate due date if provided
		if input.DueDate != nil && *input.DueDate != "" {
			dateResult := m.validator.ValidateDate(*input.DueDate)
			if !dateResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "due date validation failed",
					"errors": dateResult.Errors,
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// ValidateMedicationPurchaseInput validates medication purchase input
func (m *ValidationMiddleware) ValidateMedicationPurchaseInput() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			ClientID       uint64  `json:"client_id" binding:"required"`
			MedicationName string  `json:"medication_name" binding:"required"`
			Quantity       int     `json:"quantity" binding:"required"`
			UnitPrice      float64 `json:"unit_price" binding:"required"`
			PrescriptionID *uint64 `json:"prescription_id"`
			PurchaseDate   string  `json:"purchase_date"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
			c.Abort()
			return
		}

		// Validate medication purchase data
		result := m.validator.ValidateMedicationPurchaseInput(input.MedicationName, input.Quantity, input.UnitPrice)
		if !result.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "medication purchase validation failed",
				"errors": result.Errors,
			})
			c.Abort()
			return
		}

		// Validate purchase date if provided
		if input.PurchaseDate != "" && input.PurchaseDate != "0000-00-00" {
			dateResult := m.validator.ValidateDate(input.PurchaseDate)
			if !dateResult.Valid {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "purchase date validation failed",
					"errors": dateResult.Errors,
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// ValidateSearchQuery validates search query parameters
func (m *ValidationMiddleware) ValidateSearchQuery() gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("q")
		if query == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "search query is required"})
			c.Abort()
			return
		}

		result := m.validator.ValidateSearchQuery(query)
		if !result.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "search query validation failed",
				"errors": result.Errors,
			})
			c.Abort()
			return
		}

		// Store sanitized query
		c.Set("sanitized_query", m.validator.SanitizeString(query))
		c.Next()
	}
}

// ValidatePagination validates pagination parameters
func (m *ValidationMiddleware) ValidatePagination() gin.HandlerFunc {
	return func(c *gin.Context) {
		pageStr := c.Query("page")
		limitStr := c.Query("limit")

		page, limit, result := m.validator.ValidatePagination(pageStr, limitStr)
		if !result.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "pagination validation failed",
				"errors": result.Errors,
			})
			c.Abort()
			return
		}

		// Store validated pagination
		c.Set("page", page)
		c.Set("limit", limit)
		c.Next()
	}
}

// ValidateID validates ID parameter
func (m *ValidationMiddleware) ValidateID(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param(paramName)
		if idStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("%s is required", paramName),
			})
			c.Abort()
			return
		}

		id, result := m.validator.ValidateID(idStr)
		if !result.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("%s validation failed", paramName),
				"errors": result.Errors,
			})
			c.Abort()
			return
		}

		// Store validated ID
		c.Set(fmt.Sprintf("validated_%s", paramName), id)
		c.Next()
	}
}

// ValidateFileUpload validates file upload parameters
func (m *ValidationMiddleware) ValidateFileUpload() gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "file upload required"})
			c.Abort()
			return
		}

		// Validate file size (max 50MB)
		maxSize := int64(50 * 1024 * 1024)
		if file.Size > maxSize {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "file too large (max 50MB)",
			})
			c.Abort()
			return
		}

		// Validate file type
		allowedTypes := map[string]bool{
			"application/pdf":  true,
			"image/jpeg":       true,
			"image/png":        true,
			"text/plain":       true,
			"application/msword": true,
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		}

		if !allowedTypes[file.Header.Get("Content-Type")] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "file type not allowed",
			})
			c.Abort()
			return
		}

		// Validate filename
		filename := file.Filename
		if len(filename) == 0 || len(filename) > 255 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid filename",
			})
			c.Abort()
			return
		}

		// Check for dangerous filename patterns
		dangerousPatterns := []string{
			"..", "\\", "/", ":", "*", "?", "\"", "<", ">", "|",
		}
		for _, pattern := range dangerousPatterns {
			if strings.Contains(filename, pattern) {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "filename contains invalid characters",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// ValidateLoginInput validates login credentials
func (m *ValidationMiddleware) ValidateLoginInput() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
			c.Abort()
			return
		}

		// Validate username (email format)
		emailResult := m.validator.ValidateEmail(input.Username)
		if !emailResult.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "username (email) validation failed",
				"errors": emailResult.Errors,
			})
			c.Abort()
			return
		}

		// Validate password
		passwordResult := m.validator.ValidatePassword(input.Password)
		if !passwordResult.Valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "password validation failed",
				"errors": passwordResult.Errors,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
