package audit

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

// RegisterRoutes registers audit routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	audit := router.Group("/audit")
	{
		audit.GET("", h.GetAuditLogs)
		audit.GET("/report", h.GetAuditReport)
		audit.GET("/users", h.GetTopUsers)
		audit.GET("/entities", h.GetTopEntities)
		audit.POST("/search", h.SearchAuditLogs)
		audit.GET("/export", h.ExportAuditLogs)
	}
}

// GetAuditLogs handles GET /audit
func (h *Handler) GetAuditLogs(c *gin.Context) {
	var filter AuditFilter
	
	// Parse query parameters
	if userIDStr := c.Query("user_id"); userIDStr != "" {
		if userID, err := strconv.ParseUint(userIDStr, 10, 64); err == nil {
			filter.UserID = &userID
		}
	}
	
	if username := c.Query("username"); username != "" {
		filter.Username = &username
	}
	
	if institutionIDStr := c.Query("institution_id"); institutionIDStr != "" {
		if institutionID, err := strconv.ParseUint(institutionIDStr, 10, 64); err == nil {
			filter.InstitutionID = &institutionID
		}
	}
	
	if eventTypeStr := c.Query("event_type"); eventTypeStr != "" {
		filter.EventType = (*AuditEventType)(&eventTypeStr)
	}
	
	if severityStr := c.Query("severity"); severityStr != "" {
		filter.Severity = (*AuditSeverity)(&severityStr)
	}
	
	if entityTypeStr := c.Query("entity_type"); entityTypeStr != "" {
		filter.EntityType = &entityTypeStr
	}
	
	if entityIDStr := c.Query("entity_id"); entityIDStr != "" {
		if entityID, err := strconv.ParseUint(entityIDStr, 10, 64); err == nil {
			filter.EntityID = &entityID
		}
	}
	
	if ipAddress := c.Query("ip_address"); ipAddress != "" {
		filter.IPAddress = &ipAddress
	}
	
	if correlationID := c.Query("correlation_id"); correlationID != "" {
		filter.CorrelationID = &correlationID
	}
	
	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}
	
	// Parse pagination
	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = &limit
		}
	}
	
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			filter.Offset = &offset
		}
	}
	
	// Parse time range
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			filter.StartTime = &startTime
		}
	}
	
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			filter.EndTime = &endTime
		}
	}
	
	logs, err := h.service.GetAuditLogs(c.Request.Context(), &filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"logs": logs,
		"count": len(logs),
	})
}

// GetAuditReport handles GET /audit/report
func (h *Handler) GetAuditReport(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	if institutionID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "institution_id is required"})
		return
	}
	
	startTime := time.Now().AddDate(0, -1, 0) // Last 30 days
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if start, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = start
		}
	}
	
	endTime := time.Now()
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if end, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = end
		}
	}
	
	report, err := h.service.GetAuditReport(c.Request.Context(), institutionID, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, report)
}

// GetTopUsers handles GET /audit/users
func (h *Handler) GetTopUsers(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	if institutionID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "institution_id is required"})
		return
	}
	
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	
	startTime := time.Now().AddDate(0, -1, 0) // Last 30 days
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if start, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = start
		}
	}
	
	endTime := time.Now()
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if end, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = end
		}
	}
	
	users, err := h.service.repo.getTopUsers(institutionID, startTime, endTime, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
	})
}

// GetTopEntities handles GET /audit/entities
func (h *Handler) GetTopEntities(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	if institutionID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "institution_id is required"})
		return
	}
	
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	
	startTime := time.Now().AddDate(0, -1, 0) // Last 30 days
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if start, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = start
		}
	}
	
	endTime := time.Now()
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if end, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = end
		}
	}
	
	entities, err := h.service.repo.getTopEntities(institutionID, startTime, endTime, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"entities": entities,
		"count": len(entities),
	})
}

// SearchAuditLogs handles POST /audit/search
func (h *Handler) SearchAuditLogs(c *gin.Context) {
	var filter AuditFilter
	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	logs, err := h.service.GetAuditLogs(c.Request.Context(), &filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"logs": logs,
		"count": len(logs),
	})
}

// ExportAuditLogs handles GET /audit/export
func (h *Handler) ExportAuditLogs(c *gin.Context) {
	var filter AuditFilter
	
	// Parse query parameters (same as GetAuditLogs)
	if userIDStr := c.Query("user_id"); userIDStr != "" {
		if userID, err := strconv.ParseUint(userIDStr, 10, 64); err == nil {
			filter.UserID = &userID
		}
	}
	
	if institutionIDStr := c.Query("institution_id"); institutionIDStr != "" {
		if institutionID, err := strconv.ParseUint(institutionIDStr, 10, 64); err == nil {
			filter.InstitutionID = &institutionID
		}
	}
	
	startTime := time.Now().AddDate(0, -1, 0) // Last 30 days
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if start, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = start
		}
	}
	
	endTime := time.Now()
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if end, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = end
		}
	}
	
	logs, err := h.service.GetAuditLogs(c.Request.Context(), &filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// Set headers for CSV export
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=audit_logs.csv")
	
	// Write CSV response
	c.String(http.StatusOK, "ID,Correlation ID,User ID,Username,Institution ID,Event Type,Entity ID,Entity Type,Entity Name,Description,Severity,IP Address,User Agent,Old Values,New Values,Additional Data,Status,Error Message,Duration,Timestamp\n")
	
	for _, log := range logs {
		c.Writer.WriteString(fmt.Sprintf("%d,%s,%d,%s,%d,%s,%d,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%d,%s\n",
			log.ID,
			log.CorrelationID,
			*filter.UserID,
			*log.Username,
			*filter.InstitutionID,
			log.EventType,
			*log.EntityID,
			*log.EntityType,
			*log.EntityName,
			log.Description,
			log.Severity,
			log.IPAddress,
			*log.UserAgent,
			*log.OldValues,
			*log.NewValues,
			*log.AdditionalData,
			log.Status,
			*log.ErrorMessage,
			*log.Duration,
			log.Timestamp.Format(time.RFC3339),
		))
	}
}
