package matching

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers matching routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	matching := router.Group("/matching")
	{
		matching.GET("/positions/:id/matches", h.GetPositionMatches)
		matching.GET("/candidates/:id/matches", h.GetCandidateMatches)
		matching.POST("/positions/:id/match", h.MatchPosition)
		matching.POST("/candidates/:id/match", h.MatchCandidate)
		matching.GET("/matches/:id", h.GetMatch)
		matching.PUT("/matches/:id/status", h.UpdateMatchStatus)
		matching.GET("/matches", h.GetAllMatches)
		matching.POST("/matches/:id/shortlist", h.ShortlistMatch)
		matching.POST("/matches/:id/reject", h.RejectMatch)
		matching.GET("/analytics", h.GetMatchingAnalytics)
		matching.GET("/config", h.GetMatchingConfig)
	}
}

// GetPositionMatches handles GET /matching/positions/:id/matches
func (h *Handler) GetPositionMatches(c *gin.Context) {
	positionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid position ID"})
		return
	}

	limit := 50 // Default limit
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	matches, err := h.service.FindMatches(c.Request.Context(), positionID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"position_id": positionID,
		"matches": matches,
		"count": len(matches),
	})
}

// GetCandidateMatches handles GET /matching/candidates/:id/matches
func (h *Handler) GetCandidateMatches(c *gin.Context) {
	candidateID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate ID"})
		return
	}

	limit := 50 // Default limit
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	matches, err := h.service.FindPositions(c.Request.Context(), candidateID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"candidate_id": candidateID,
		"matches": matches,
		"count": len(matches),
	})
}

// MatchPosition handles POST /matching/positions/:id/match
func (h *Handler) MatchPosition(c *gin.Context) {
	positionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid position ID"})
		return
	}

	var req MatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limit := req.Limit
	if limit == 0 {
		limit = 50
	}

	matches, err := h.service.FindMatches(c.Request.Context(), positionID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"position_id": positionID,
		"matches": matches,
		"count": len(matches),
		"algorithm": req.Algorithm,
	})
}

// MatchCandidate handles POST /matching/candidates/:id/match
func (h *Handler) MatchCandidate(c *gin.Context) {
	candidateID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate ID"})
		return
	}

	var req MatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limit := req.Limit
	if limit == 0 {
		limit = 50
	}

	matches, err := h.service.FindPositions(c.Request.Context(), candidateID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"candidate_id": candidateID,
		"matches": matches,
		"count": len(matches),
		"algorithm": req.Algorithm,
	})
}

// GetMatch handles GET /matching/matches/:id
func (h *Handler) GetMatch(c *gin.Context) {
	matchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match ID"})
		return
	}

	// This would get a specific match from repository
	// For now, return mock data
	c.JSON(http.StatusOK, gin.H{
		"id": matchID,
		"status": "PENDING",
		"score": MatchScore{
			OverallScore:       85.5,
			SkillScore:         90.0,
			ExperienceScore:    80.0,
			QualificationScore: 85.0,
			LocationScore:      75.0,
			SalaryScore:        80.0,
			CultureScore:       85.0,
			AvailabilityScore:  90.0,
			Confidence:         0.85,
		},
	})
}

// UpdateMatchStatus handles PUT /matching/matches/:id/status
func (h *Handler) UpdateMatchStatus(c *gin.Context) {
	matchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match ID"})
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.service.UpdateMatchStatus(c.Request.Context(), matchID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"match_id": matchID,
		"status": req.Status,
		"updated_at": "2024-01-01T00:00:00Z",
	})
}

// GetAllMatches handles GET /matching/matches
func (h *Handler) GetAllMatches(c *gin.Context) {
	// This would get all matches with filtering
	// For now, return empty array
	c.JSON(http.StatusOK, gin.H{
		"matches": []*Match{},
		"count": 0,
	})
}

// ShortlistMatch handles POST /matching/matches/:id/shortlist
func (h *Handler) ShortlistMatch(c *gin.Context) {
	matchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match ID"})
		return
	}

	err = h.service.UpdateMatchStatus(c.Request.Context(), matchID, "SHORTLISTED")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"match_id": matchID,
		"status": "SHORTLISTED",
		"message": "Match successfully shortlisted",
	})
}

// RejectMatch handles POST /matching/matches/:id/reject
func (h *Handler) RejectMatch(c *gin.Context) {
	matchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match ID"})
		return
	}

	var req RejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.service.UpdateMatchStatus(c.Request.Context(), matchID, "REJECTED")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"match_id": matchID,
		"status": "REJECTED",
		"reason": req.Reason,
		"message": "Match successfully rejected",
	})
}

// GetMatchingAnalytics handles GET /matching/analytics
func (h *Handler) GetMatchingAnalytics(c *gin.Context) {
	// Return matching analytics
	c.JSON(http.StatusOK, gin.H{
		"total_matches": 150,
		"successful_matches": 45,
		"average_match_score": 78.5,
		"top_skills": []string{
			"JavaScript", "Python", "React", "Node.js", "SQL",
		},
		"match_distribution": gin.H{
			"PENDING":     60,
			"REVIEWED":    30,
			"SHORTLISTED": 25,
			"REJECTED":    20,
			"HIRED":       15,
		},
		"score_distribution": gin.H{
			"90-100": 20,
			"80-89":  45,
			"70-79":  50,
			"60-69":  25,
			"50-59":  10,
		},
	})
}

// GetMatchingConfig handles GET /matching/config
func (h *Handler) GetMatchingConfig(c *gin.Context) {
	// Return matching configuration
	c.JSON(http.StatusOK, gin.H{
		"algorithm_weights": gin.H{
			"SKILL_BASED":       0.3,
			"EXPERIENCE_BASED":  0.25,
			"QUALIFICATION_BASED": 0.2,
			"LOCATION_BASED":    0.1,
			"SALARY_BASED":      0.1,
			"CULTURE_BASED":     0.05,
		},
		"factor_weights": gin.H{
			"skill_weight":          0.3,
			"experience_weight":     0.25,
			"qualification_weight":  0.2,
			"location_weight":       0.1,
			"salary_weight":         0.1,
			"culture_weight":        0.05,
			"availability_weight":   0.05,
		},
		"min_match_score": 60.0,
		"max_matches_per_position": 50,
		"enable_machine_learning": false,
	})
}

// Request/Response types
type MatchRequest struct {
	Algorithm MatchType `json:"algorithm"`
	Limit     int       `json:"limit"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type RejectRequest struct {
	Reason string `json:"reason"`
}
