package security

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

// RegisterRoutes registers security testing routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	security := router.Group("/security")
	{
		security.GET("/tests", h.GetTests)
		security.POST("/tests", h.CreateTest)
		security.GET("/tests/:id", h.GetTest)
		security.PUT("/tests/:id", h.UpdateTest)
		security.POST("/tests/:id/run", h.RunTest)
		security.GET("/suites", h.GetTestSuites)
		security.POST("/suites", h.CreateTestSuite)
		security.GET("/suites/:id", h.GetTestSuite)
		security.POST("/suites/:id/run", h.RunTestSuite)
		security.GET("/results", h.GetTestResults)
		security.GET("/scan", h.RunSecurityScan)
		security.GET("/config", h.GetSecurityConfig)
	}
}

// GetTests handles GET /security/tests
func (h *Handler) GetTests(c *gin.Context) {
	tests, err := h.service.GetTests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tests)
}

// CreateTest handles POST /security/tests
func (h *Handler) CreateTest(c *gin.Context) {
	var test SecurityTest
	if err := c.ShouldBindJSON(&test); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdTest, err := h.service.CreateTest(&test)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdTest)
}

// GetTest handles GET /security/tests/:id
func (h *Handler) GetTest(c *gin.Context) {
	testID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid test ID"})
		return
	}

	test, err := h.service.GetTest(testID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, test)
}

// UpdateTest handles PUT /security/tests/:id
func (h *Handler) UpdateTest(c *gin.Context) {
	testID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid test ID"})
		return
	}

	var test SecurityTest
	if err := c.ShouldBindJSON(&test); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedTest, err := h.service.UpdateTest(testID, &test)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedTest)
}

// RunTest handles POST /security/tests/:id/run
func (h *Handler) RunTest(c *gin.Context) {
	testID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid test ID"})
		return
	}

	result, err := h.service.RunTest(c.Request.Context(), testID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetTestSuites handles GET /security/suites
func (h *Handler) GetTestSuites(c *gin.Context) {
	suites, err := h.service.GetTestSuites()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, suites)
}

// CreateTestSuite handles POST /security/suites
func (h *Handler) CreateTestSuite(c *gin.Context) {
	var suite SecurityTestSuite
	if err := c.ShouldBindJSON(&suite); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdSuite, err := h.service.CreateTestSuite(&suite)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdSuite)
}

// GetTestSuite handles GET /security/suites/:id
func (h *Handler) GetTestSuite(c *gin.Context) {
	suiteID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid suite ID"})
		return
	}

	suite, err := h.service.GetTestSuite(suiteID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, suite)
}

// RunTestSuite handles POST /security/suites/:id/run
func (h *Handler) RunTestSuite(c *gin.Context) {
	suiteID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid suite ID"})
		return
	}

	result, err := h.service.RunTestSuite(c.Request.Context(), suiteID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetTestResults handles GET /security/results
func (h *Handler) GetTestResults(c *gin.Context) {
	var filter SecurityTestFilter
	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := h.service.GetTestResults(&filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

// RunSecurityScan handles GET /security/scan
func (h *Handler) RunSecurityScan(c *gin.Context) {
	// This would run a comprehensive security scan
	// For now, return a mock result
	c.JSON(http.StatusOK, gin.H{
		"scan_type": "comprehensive",
		"status": "completed",
		"vulnerabilities_found": 0,
		"risk_level": "LOW",
		"scan_duration_ms": 5000,
		"recommendations": []string{
			"Enable rate limiting",
			"Implement input validation",
			"Use HTTPS everywhere",
			"Regular security scans recommended",
		},
	})
}

// GetSecurityConfig handles GET /security/config
func (h *Handler) GetSecurityConfig(c *gin.Context) {
	// Return security configuration
	c.JSON(http.StatusOK, gin.H{
		"authentication": gin.H{
			"password_policy": "min_8_chars, requires_uppercase, requires_number, requires_special",
			"session_timeout": "30_minutes",
			"max_login_attempts": 5,
			"lockout_duration": "15_minutes",
		},
		"authorization": gin.H{
			"rbac_enabled": true,
			"scope_enforcement": true,
			"api_rate_limit": "100_requests_per_minute",
		},
		"input_validation": gin.H{
			"sql_injection_protection": true,
			"xss_protection": true,
			"csrf_protection": true,
			"input_sanitization": true,
		},
		"encryption": gin.H{
			"encryption_at_rest": true,
			"encryption_at_database": true,
			"key_rotation_days": 90,
			"algorithm": "AES-256-GCM",
		},
	})
}
