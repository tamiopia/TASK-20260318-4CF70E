package validation

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// InputValidator provides comprehensive input validation
type InputValidator struct {
	config ValidationConfig
}

func NewInputValidator(config ValidationConfig) *InputValidator {
	return &InputValidator{config: config}
}

// ValidationResult represents the result of input validation
type ValidationResult struct {
	Valid   bool     `json:"valid"`
	Errors  []string `json:"errors"`
	Warnings []string `json:"warnings"`
}

// ValidationRule represents a validation rule
type ValidationRule struct {
	Name        string
	Required    bool
	MinLength   *int
	MaxLength   *int
	Pattern     *string
	Min         *float64
	Max         *float64
	Allowed     []string
	Forbidden   []string
	Custom      func(interface{}) error
}

// Common validation patterns
var (
	emailPattern    = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	phonePattern    = regexp.MustCompile(`^[\+]?[1-9][\d]{0,15}$`)
	namePattern     = regexp.MustCompile(`^[a-zA-Z\s\-'\.]{2,100}$`)
	addressPattern  = regexp.MustCompile(`^[a-zA-Z0-9\s\-\.,#]{5,200}$`)
	uuidPattern     = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	alphanumeric   = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	safeString     = regexp.MustCompile(`^[a-zA-Z0-9\s\-_.,@#$%&*()+=\[\]{}|\\:;'"<>/?]+$`)
	sqlInjection   = regexp.MustCompile(`(?i)(union|select|insert|update|delete|drop|create|alter|exec|script|javascript|vbscript)`)
	xssPattern     = regexp.MustCompile(`(?i)(<script|<iframe|<object|<embed|javascript:|vbscript:|onload|onerror|onclick)`)
)

// ValidateEmail validates email format
func (v *InputValidator) ValidateEmail(email string) ValidationResult {
	result := ValidationResult{Valid: true}

	if email == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "email is required")
		return result
	}

	if !emailPattern.MatchString(email) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid email format")
	}

	if len(email) > 254 {
		result.Valid = false
		result.Errors = append(result.Errors, "email too long")
	}

	// Check for common suspicious patterns
	if strings.Contains(strings.ToLower(email), "test@") || strings.Contains(strings.ToLower(email), "example@") {
		result.Warnings = append(result.Warnings, "using test/example email address")
	}

	return result
}

// ValidatePhone validates phone number format
func (v *InputValidator) ValidatePhone(phone string) ValidationResult {
	result := ValidationResult{Valid: true}

	if phone == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "phone number is required")
		return result
	}

	if !phonePattern.MatchString(phone) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid phone number format")
	}

	if len(phone) < 10 || len(phone) > 16 {
		result.Valid = false
		result.Errors = append(result.Errors, "phone number length invalid")
	}

	return result
}

// ValidateName validates person name
func (v *InputValidator) ValidateName(name string, fieldName string) ValidationResult {
	result := ValidationResult{Valid: true}

	if name == "" {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("%s is required", fieldName))
		return result
	}

	if !namePattern.MatchString(name) {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("invalid %s format", fieldName))
	}

	if len(strings.TrimSpace(name)) < 2 {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("%s too short", fieldName))
	}

	if len(name) > 100 {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("%s too long", fieldName))
	}

	return result
}

// ValidateAddress validates address
func (v *InputValidator) ValidateAddress(address string) ValidationResult {
	result := ValidationResult{Valid: true}

	if address == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "address is required")
		return result
	}

	if !addressPattern.MatchString(address) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid address format")
	}

	if len(strings.TrimSpace(address)) < 5 {
		result.Valid = false
		result.Errors = append(result.Errors, "address too short")
	}

	if len(address) > 200 {
		result.Valid = false
		result.Errors = append(result.Errors, "address too long")
	}

	return result
}

// ValidateUUID validates UUID format
func (v *InputValidator) ValidateUUID(uuid string) ValidationResult {
	result := ValidationResult{Valid: true}

	if uuid == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "UUID is required")
		return result
	}

	if !uuidPattern.MatchString(uuid) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid UUID format")
	}

	return result
}

// ValidateMedicationName validates medication name
func (v *InputValidator) ValidateMedicationName(name string) ValidationResult {
	result := ValidationResult{Valid: true}

	if name == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "medication name is required")
		return result
	}

	// Check for SQL injection
	if sqlInjection.MatchString(name) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid characters in medication name")
	}

	// Check for XSS
	if xssPattern.MatchString(name) {
		result.Valid = false
		result.Errors = append(result.Errors, "potentially unsafe content in medication name")
	}

	if len(name) < 2 || len(name) > 100 {
		result.Valid = false
		result.Errors = append(result.Errors, "medication name length invalid")
	}

	// Only allow letters, numbers, spaces, hyphens
	if !regexp.MustCompile(`^[a-zA-Z0-9\s\-]+$`).MatchString(name) {
		result.Valid = false
		result.Errors = append(result.Errors, "medication name contains invalid characters")
	}

	return result
}

// ValidateQuantity validates medication quantity
func (v *InputValidator) ValidateQuantity(quantity int) ValidationResult {
	result := ValidationResult{Valid: true}

	if quantity <= 0 {
		result.Valid = false
		result.Errors = append(result.Errors, "quantity must be positive")
	}

	if quantity > 1000 {
		result.Valid = false
		result.Errors = append(result.Errors, "quantity too large")
	}

	return result
}

// ValidatePrice validates price
func (v *InputValidator) ValidatePrice(price float64) ValidationResult {
	result := ValidationResult{Valid: true}

	if price < 0 {
		result.Valid = false
		result.Errors = append(result.Errors, "price cannot be negative")
	}

	if price > 100000 {
		result.Valid = false
		result.Errors = append(result.Errors, "price too high")
	}

	// Check for reasonable precision
	if price > 0 && price < 0.01 {
		result.Warnings = append(result.Warnings, "price seems unusually low")
	}

	return result
}

// ValidateDate validates date
func (v *InputValidator) ValidateDate(dateStr string) ValidationResult {
	result := ValidationResult{Valid: true}

	if dateStr == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "date is required")
		return result
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid date format (use YYYY-MM-DD)")
		return result
	}

	// Check for reasonable date range
	if date.Before(time.Now().AddDate(-10, 0, 0)) {
		result.Warnings = append(result.Warnings, "date is more than 10 years in the past")
	}

	if date.After(time.Now().AddDate(10, 0, 0)) {
		result.Warnings = append(result.Warnings, "date is more than 10 years in the future")
	}

	return result
}

// ValidateDescription validates text description
func (v *InputValidator) ValidateDescription(description string, maxLength int) ValidationResult {
	result := ValidationResult{Valid: true}

	if description == "" {
		result.Warnings = append(result.Warnings, "description is empty")
		return result
	}

	if len(description) > maxLength {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("description too long (max %d characters)", maxLength))
	}

	// Check for SQL injection
	if sqlInjection.MatchString(description) {
		result.Valid = false
		result.Errors = append(result.Errors, "potentially unsafe content in description")
	}

	// Check for XSS
	if xssPattern.MatchString(description) {
		result.Valid = false
		result.Errors = append(result.Errors, "potentially unsafe content in description")
	}

	return result
}

// ValidatePassword validates password strength
func (v *InputValidator) ValidatePassword(password string) ValidationResult {
	result := ValidationResult{Valid: true}

	if len(password) < 8 {
		result.Valid = false
		result.Errors = append(result.Errors, "password must be at least 8 characters")
	}

	if len(password) > 128 {
		result.Valid = false
		result.Errors = append(result.Errors, "password too long")
	}

	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		result.Valid = false
		result.Errors = append(result.Errors, "password must contain uppercase letter")
	}

	if !hasLower {
		result.Valid = false
		result.Errors = append(result.Errors, "password must contain lowercase letter")
	}

	if !hasNumber {
		result.Valid = false
		result.Errors = append(result.Errors, "password must contain number")
	}

	if !hasSpecial {
		result.Valid = false
		result.Errors = append(result.Errors, "password must contain special character")
	}

	return result
}

// ValidateSearchQuery validates search query
func (v *InputValidator) ValidateSearchQuery(query string) ValidationResult {
	result := ValidationResult{Valid: true}

	if len(query) == 0 {
		result.Valid = false
		result.Errors = append(result.Errors, "search query is empty")
		return result
	}

	if len(query) > 500 {
		result.Valid = false
		result.Errors = append(result.Errors, "search query too long")
	}

	// Check for SQL injection
	if sqlInjection.MatchString(query) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid search query")
	}

	// Check for XSS
	if xssPattern.MatchString(query) {
		result.Valid = false
		result.Errors = append(result.Errors, "unsafe content in search query")
	}

	return result
}

// ValidateID validates numeric ID
func (v *InputValidator) ValidateID(idStr string) (uint64, ValidationResult) {
	result := ValidationResult{Valid: true}

	if idStr == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "ID is required")
		return 0, result
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid ID format")
		return 0, result
	}

	if id == 0 {
		result.Valid = false
		result.Errors = append(result.Errors, "ID cannot be zero")
		return 0, result
	}

	return id, result
}

// ValidatePagination validates pagination parameters
func (v *InputValidator) ValidatePagination(pageStr, limitStr string) (int, int, ValidationResult) {
	result := ValidationResult{Valid: true}
	
	page := 1
	limit := 50

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		} else {
			result.Valid = false
			result.Errors = append(result.Errors, "invalid page number")
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		} else {
			result.Valid = false
			result.Errors = append(result.Errors, "invalid limit (must be between 1 and 1000)")
		}
	}

	return page, limit, result
}

// SanitizeString sanitizes input string
func (v *InputValidator) SanitizeString(input string) string {
	// Remove potentially dangerous characters
	sanitized := strings.ReplaceAll(input, "<", "&lt;")
	sanitized = strings.ReplaceAll(sanitized, ">", "&gt;")
	sanitized = strings.ReplaceAll(sanitized, "\"", "&quot;")
	sanitized = strings.ReplaceAll(sanitized, "'", "&#x27;")
	sanitized = strings.ReplaceAll(sanitized, "&", "&amp;")
	
	// Trim whitespace
	sanitized = strings.TrimSpace(sanitized)
	
	return sanitized
}

// ValidateClientInput validates client input data
func (v *InputValidator) ValidateClientInput(name, email, phone, address string) ValidationResult {
	result := ValidationResult{Valid: true}
	
	// Validate name
	nameResult := v.ValidateName(name, "name")
	if !nameResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, nameResult.Errors...)
	}
	result.Warnings = append(result.Warnings, nameResult.Warnings...)
	
	// Validate email
	emailResult := v.ValidateEmail(email)
	if !emailResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, emailResult.Errors...)
	}
	result.Warnings = append(result.Warnings, emailResult.Warnings...)
	
	// Validate phone
	phoneResult := v.ValidatePhone(phone)
	if !phoneResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, phoneResult.Errors...)
	}
	result.Warnings = append(result.Warnings, phoneResult.Warnings...)
	
	// Validate address
	addressResult := v.ValidateAddress(address)
	if !addressResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, addressResult.Errors...)
	}
	result.Warnings = append(result.Warnings, addressResult.Warnings...)
	
	return result
}

// ValidateMedicationPurchaseInput validates medication purchase input
func (v *InputValidator) ValidateMedicationPurchaseInput(medicationName string, quantity int, unitPrice float64) ValidationResult {
	result := ValidationResult{Valid: true}
	
	// Validate medication name
	medResult := v.ValidateMedicationName(medicationName)
	if !medResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, medResult.Errors...)
	}
	result.Warnings = append(result.Warnings, medResult.Warnings...)
	
	// Validate quantity
	quantResult := v.ValidateQuantity(quantity)
	if !quantResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, quantResult.Errors...)
	}
	result.Warnings = append(result.Warnings, quantResult.Warnings...)
	
	// Validate price
	priceResult := v.ValidatePrice(unitPrice)
	if !priceResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, priceResult.Errors...)
	}
	result.Warnings = append(result.Warnings, priceResult.Warnings...)
	
	return result
}
