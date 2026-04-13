package cases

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

// RegisterRoutes registers case routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	cases := router.Group("/cases")
	{
		cases.POST("", h.CreateCase)
		cases.GET("", h.SearchCases)
		cases.GET("/:id", h.GetCase)
		cases.PUT("/:id", h.UpdateCase)
		cases.DELETE("/:id", h.DeleteCase)
		cases.POST("/:id/assign", h.AssignCase)
		cases.POST("/:id/unassign", h.UnassignCase)
		cases.PUT("/:id/status", h.ChangeCaseStatus)
		cases.GET("/:id/timeline", h.GetCaseTimeline)
		cases.POST("/:id/processing", h.CreateProcessingRecord)
		cases.POST("/:id/fees", h.CreateCaseFee)
		cases.POST("/:id/comments", h.CreateCaseComment)
		cases.GET("/:id/comments", h.GetCaseComments)
	}

	dashboard := router.Group("/dashboard")
	{
		dashboard.GET("/cases", h.GetCaseDashboard)
	}

	utilities := router.Group("/utilities")
	{
		utilities.POST("/check-duplicate", h.CheckDuplicate)
	}
}

// Case CRUD Handlers
func (h *Handler) CreateCase(c *gin.Context) {
	var req CreateCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	case_, err := h.service.CreateCase(&req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, case_)
}

func (h *Handler) GetCase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")

	case_, err := h.service.GetCase(id, institutionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Case not found"})
		return
	}

	c.JSON(http.StatusOK, case_)
}

func (h *Handler) UpdateCase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	var req UpdateCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	case_, err := h.service.UpdateCase(id, &req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, case_)
}

func (h *Handler) DeleteCase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	if err := h.service.DeleteCase(id, institutionID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Case deleted successfully"})
}

func (h *Handler) SearchCases(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	var req CaseSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	response, err := h.service.SearchCases(&req, institutionID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Assignment Handlers
func (h *Handler) AssignCase(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	var req AssignCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	if err := h.service.AssignCase(caseID, &req, institutionID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Case assigned successfully"})
}

func (h *Handler) UnassignCase(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	if err := h.service.UnassignCase(caseID, institutionID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Case unassigned successfully"})
}

// Status Management Handlers
func (h *Handler) ChangeCaseStatus(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	var req ChangeCaseStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	if err := h.service.ChangeCaseStatus(caseID, &req, institutionID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Case status changed successfully"})
}

// Timeline and Dashboard Handlers
func (h *Handler) GetCaseTimeline(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")
	includeInternal := c.DefaultQuery("include_internal", "false") == "true"

	timeline, err := h.service.GetCaseTimeline(caseID, institutionID, includeInternal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, timeline)
}

func (h *Handler) GetCaseDashboard(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	dashboard, err := h.service.GetCaseDashboard(institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dashboard)
}

// Processing Record Handlers
func (h *Handler) CreateProcessingRecord(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	var req CreateProcessingRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	record, err := h.service.CreateProcessingRecord(caseID, &req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, record)
}

// Fee Handlers
func (h *Handler) CreateCaseFee(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	var req CreateCaseFeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	fee, err := h.service.CreateCaseFee(caseID, &req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, fee)
}

// Comment Handlers
func (h *Handler) CreateCaseComment(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	var req CreateCaseCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	comment, err := h.service.CreateCaseComment(caseID, &req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, comment)
}

func (h *Handler) GetCaseComments(c *gin.Context) {
	caseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid case ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")
	includeInternal := c.DefaultQuery("include_internal", "false") == "true"

	// Get case first to verify access
	_, err = h.service.GetCase(caseID, institutionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Case not found"})
		return
	}

	comments, err := h.service.GetCaseComments(caseID, includeInternal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, comments)
}

// Utility Handlers
func (h *Handler) CheckDuplicate(c *gin.Context) {
	var req struct {
		Title       string  `json:"title" binding:"required"`
		Description  string  `json:"description"`
		ClientID     *uint64 `json:"client_id"`
		CaseType     string  `json:"case_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")

	response, err := h.service.CheckDuplicate(req.Title, req.Description, req.ClientID, req.CaseType, institutionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}
