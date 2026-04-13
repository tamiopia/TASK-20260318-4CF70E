package recruitment

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yoni/pharma-compliance-platform/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) DashboardSummary(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	summary, err := h.service.DashboardSummary(c.Request.Context(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load summary"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

func (h *Handler) ListCandidates(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	candidates, err := h.service.ListCandidates(c.Request.Context(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load candidates"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"candidates": candidates})
}

func (h *Handler) CreateCandidate(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var input CandidateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate payload"})
		return
	}
	candidate, duplicate, err := h.service.CreateCandidate(c.Request.Context(), user, input)
	if err != nil {
		status := http.StatusInternalServerError
		payload := gin.H{"error": err.Error()}
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		if err == ErrDuplicateCandidate {
			status = http.StatusConflict
			payload["duplicate"] = duplicate
		}
		c.JSON(status, payload)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"candidate": candidate})
}

func (h *Handler) UpdateCandidate(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	candidateID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate id"})
		return
	}
	var input CandidateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate payload"})
		return
	}
	candidate, duplicate, err := h.service.UpdateCandidate(c.Request.Context(), user, candidateID, input)
	if err != nil {
		status := http.StatusInternalServerError
		payload := gin.H{"error": err.Error()}
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		if err == ErrDuplicateCandidate {
			status = http.StatusConflict
			payload["duplicate"] = duplicate
		}
		c.JSON(status, payload)
		return
	}
	c.JSON(http.StatusOK, gin.H{"candidate": candidate})
}

func (h *Handler) ListPositions(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	positions, err := h.service.ListPositions(c.Request.Context(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load positions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"positions": positions})
}

func (h *Handler) CreatePosition(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var input PositionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid position payload"})
		return
	}
	position, err := h.service.CreatePosition(c.Request.Context(), user, input)
	if err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"position": position})
}

func (h *Handler) UpdatePosition(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	positionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid position id"})
		return
	}
	var input PositionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid position payload"})
		return
	}
	position, err := h.service.UpdatePosition(c.Request.Context(), user, positionID, input)
	if err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"position": position})
}

func (h *Handler) ListMergeEvents(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	events, err := h.service.ListMergeEvents(c.Request.Context(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load merge events"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mergeEvents": events})
}

func (h *Handler) MergeCandidate(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	candidateID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate id"})
		return
	}
	var input MergeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid merge payload"})
		return
	}
	if err := h.service.MergeCandidate(c.Request.Context(), user, candidateID, input); err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "merged"})
}

func (h *Handler) CandidateMatches(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	candidateID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate id"})
		return
	}

	results, err := h.service.CandidateMatches(c.Request.Context(), user, candidateID)
	if err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"matches": results})
}

func (h *Handler) PositionMatches(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	positionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid position id"})
		return
	}

	results, err := h.service.PositionMatches(c.Request.Context(), user, positionID)
	if err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"matches": results})
}
