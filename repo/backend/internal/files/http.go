package files

import (
	"io"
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

type SessionInput struct {
	FileName    string `json:"fileName" binding:"required"`
	TotalSize   int64  `json:"totalSize" binding:"required"`
	TotalChunks int    `json:"totalChunks" binding:"required"`
	MimeType    string `json:"mimeType" binding:"required"`
}

func (h *Handler) CreateSession(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var input SessionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session payload"})
		return
	}

	session, err := h.service.CreateSession(c.Request.Context(), user, input.FileName, input.TotalSize, input.TotalChunks, input.MimeType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"session": session})
}

func (h *Handler) UploadChunk(c *gin.Context) {
	sessionID := c.Param("id")
	chunkIndexStr := c.Param("index")

	chunkIndex, err := strconv.Atoi(chunkIndexStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chunk index"})
		return
	}

	data, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read chunk data"})
		return
	}

	if err := h.service.SaveChunk(c.Request.Context(), sessionID, chunkIndex, data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "uploaded"})
}

func (h *Handler) CommitSession(c *gin.Context) {
	user, ok := auth.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	sessionID := c.Param("id")
	blobID, err := h.service.CommitSession(c.Request.Context(), user, sessionID)
	if err != nil {
		status := http.StatusInternalServerError
		if err == ErrSessionNotFound || err == ErrChunkMissing {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"blobId": blobID, "status": "committed"})
}

func RegisterRoutes(r *gin.RouterGroup, authMiddleware gin.HandlerFunc, svc *Service) {
	h := NewHandler(svc)
	filesGroup := r.Group("/files")
	filesGroup.Use(authMiddleware)
	{
		filesGroup.POST("/sessions", h.CreateSession)
		filesGroup.PUT("/sessions/:id/chunks/:index", h.UploadChunk)
		filesGroup.POST("/sessions/:id/commit", h.CommitSession)
	}
}
