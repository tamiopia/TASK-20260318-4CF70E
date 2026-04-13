package recruitment

import (
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yoni/pharma-compliance-platform/internal/auth"
)

type ImportRequest struct {
	Files []ImportBlobRef `json:"files"`
}

func (h *Handler) CreateImportJob(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var input ImportRequest
	if err := c.ShouldBindJSON(&input); err != nil || len(input.Files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid import payload"})
		return
	}

	storageRoot := os.Getenv("STORAGE_ROOT")
	if storageRoot == "" {
		storageRoot = "./storage"
	}

	job, err := h.service.CreateImportJob(c.Request.Context(), user, input.Files, storageRoot)
	if err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrUnauthorized {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"job": job})
}

func (h *Handler) GetImportJob(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	job, err := h.service.GetImportJob(c.Request.Context(), user, jobID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"job": job})
}

func (h *Handler) CommitImportItem(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	itemID, err := strconv.ParseInt(c.Param("item"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item id"})
		return
	}

	var input CandidateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid candidate payload"})
		return
	}

	candidate, err := h.service.CommitImportItem(c.Request.Context(), user, itemID, input)
	if err != nil {
		status := http.StatusInternalServerError
		payload := gin.H{"error": err.Error()}
		if err == ErrDuplicateCandidate {
			status = http.StatusConflict
		}
		c.JSON(status, payload)
		return
	}

	c.JSON(http.StatusOK, gin.H{"candidate": candidate, "status": "committed"})
}
