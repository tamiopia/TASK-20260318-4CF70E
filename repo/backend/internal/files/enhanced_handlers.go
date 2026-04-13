package files

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type EnhancedHandler struct {
	service *EnhancedService
}

func NewEnhancedHandler(service *EnhancedService) *EnhancedHandler {
	return &EnhancedHandler{service: service}
}

// RegisterRoutes registers enhanced file routes
func (h *EnhancedHandler) RegisterRoutes(router *gin.RouterGroup) {
	upload := router.Group("/upload")
	{
		upload.POST("/initiate", h.InitiateUpload)
		upload.POST("/chunk", h.UploadChunk)
		upload.POST("/complete", h.CompleteUpload)
	}

	files := router.Group("/files")
	{
		files.POST("/validate", h.ValidateFile)
		files.POST("/references", h.CreateFileReference)
		files.GET("/search", h.SearchFiles)
		files.GET("/:referenceId/download", h.DownloadFile)
		files.GET("/:referenceId/info", h.GetFileInfo)
	}

	attachments := router.Group("/attachments")
	{
		attachments.POST("", h.CreateAttachmentIndex)
		attachments.GET("/entity/:entityType/:entityId", h.GetEntityAttachments)
	}

	archive := router.Group("/archive")
	{
		archive.POST("/browse", h.BrowseArchive)
	}

	admin := router.Group("/admin")
	{
		admin.GET("/statistics", h.GetFileStatistics)
		admin.POST("/:blobId/scan", h.ScanFile)
		admin.POST("/:blobId/quarantine", h.QuarantineFile)
		admin.GET("/whitelist", h.GetFileWhitelist)
	}
}

// Upload Handlers
func (h *EnhancedHandler) InitiateUpload(c *gin.Context) {
	var req InitiateUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	response, err := h.service.InitiateUpload(&req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

func (h *EnhancedHandler) UploadChunk(c *gin.Context) {
	var req UploadChunkRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get chunk data from multipart form
	file, header, err := c.Request.FormFile("chunk_data")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chunk_data file required"})
		return
	}
	defer file.Close()

	// Read chunk data
	chunkData := make([]byte, header.Size)
	if _, err := file.Read(chunkData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read chunk data"})
		return
	}

	req.ChunkData = chunkData

	response, err := h.service.UploadChunk(&req, chunkData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *EnhancedHandler) CompleteUpload(c *gin.Context) {
	var req CompleteUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.CompleteUpload(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// File Management Handlers
func (h *EnhancedHandler) ValidateFile(c *gin.Context) {
	var req FileValidationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")

	response, err := h.service.ValidateFile(&req, institutionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *EnhancedHandler) CreateFileReference(c *gin.Context) {
	var req CreateFileReferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint64("user_id")

	ref, err := h.service.CreateFileReference(&req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ref)
}

func (h *EnhancedHandler) SearchFiles(c *gin.Context) {
	var req FileSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	response, err := h.service.SearchFiles(&req, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *EnhancedHandler) DownloadFile(c *gin.Context) {
	referenceID, err := strconv.ParseUint(c.Param("referenceId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reference ID"})
		return
	}

	userID := c.GetUint64("user_id")

	blob, _, err := h.service.GetFileForDownload(referenceID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Set download headers
	c.Header("Content-Disposition", "attachment; filename="+blob.OriginalFilename)
	c.Header("Content-Type", blob.MimeType)
	c.Header("Content-Length", strconv.FormatUint(blob.FileSize, 10))

	// Serve file
	c.File(blob.StoragePath)
}

func (h *EnhancedHandler) GetFileInfo(c *gin.Context) {
	referenceID, err := strconv.ParseUint(c.Param("referenceId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reference ID"})
		return
	}

	ref, err := h.service.repo.GetFileReference(referenceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File reference not found"})
		return
	}

	blob, err := h.service.repo.GetFileBlob(ref.BlobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File blob not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reference": ref,
		"blob":      blob,
	})
}

// Attachment Handlers
func (h *EnhancedHandler) CreateAttachmentIndex(c *gin.Context) {
	var req CreateAttachmentIndexRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint64("user_id")

	index, err := h.service.CreateAttachmentIndex(&req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, index)
}

func (h *EnhancedHandler) GetEntityAttachments(c *gin.Context) {
	entityType := c.Param("entityType")
	entityID, err := strconv.ParseUint(c.Param("entityId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid entity ID"})
		return
	}

	attachmentType := c.Query("attachment_type")

	attachments, err := h.service.GetEntityAttachments(entityType, entityID, attachmentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, attachments)
}

// Archive Handlers
func (h *EnhancedHandler) BrowseArchive(c *gin.Context) {
	var req ArchiveBrowseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.BrowseArchive(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Admin Handlers
func (h *EnhancedHandler) GetFileStatistics(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")

	stats, err := h.service.GetFileStatistics(institutionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *EnhancedHandler) ScanFile(c *gin.Context) {
	blobID, err := strconv.ParseUint(c.Param("blobId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blob ID"})
		return
	}

	response, err := h.service.ScanFile(blobID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *EnhancedHandler) QuarantineFile(c *gin.Context) {
	blobID, err := strconv.ParseUint(c.Param("blobId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blob ID"})
		return
	}

	var req QuarantineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.BlobID = blobID
	userID := c.GetUint64("user_id")

	response, err := h.service.QuarantineFile(&req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *EnhancedHandler) GetFileWhitelist(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")

	whitelists, err := h.service.repo.GetAllFileWhitelist(&institutionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, whitelists)
}
