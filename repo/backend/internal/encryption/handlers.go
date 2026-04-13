package encryption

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

// RegisterRoutes registers encryption routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	encryption := router.Group("/encryption")
	{
		encryption.GET("/keys", h.GetKeys)
		encryption.POST("/keys", h.CreateKey)
		encryption.GET("/keys/:id", h.GetKey)
		encryption.PUT("/keys/:id", h.UpdateKey)
		encryption.POST("/keys/:id/rotate", h.RotateKey)
		encryption.POST("/keys/:id/revoke", h.RevokeKey)
		encryption.GET("/keys/active", h.GetActiveKey)
		encryption.POST("/encrypt", h.EncryptData)
		encryption.POST("/decrypt", h.DecryptData)
		encryption.GET("/operations", h.GetOperations)
		encryption.GET("/config", h.GetConfig)
	}
}

// CreateKey handles POST /encryption/keys
func (h *Handler) CreateKey(c *gin.Context) {
	var req CreateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	key, err := h.service.EncryptSensitiveData(
		c.Request.Context(),
		req.DataType,
		req.EntityID,
		req.EntityType,
		req.Plaintext,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, key)
}

// GetKeys handles GET /encryption/keys
func (h *Handler) GetKeys(c *gin.Context) {
	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	keys, err := h.service.GetKeys(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, keys)
}

// GetKey handles GET /encryption/keys/:id
func (h *Handler) GetKey(c *gin.Context) {
	keyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid key ID"})
		return
	}

	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	key, err := h.service.GetKey(keyID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, key)
}

// UpdateKey handles PUT /encryption/keys/:id
func (h *Handler) UpdateKey(c *gin.Context) {
	keyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid key ID"})
		return
	}

	var req UpdateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	key, err := h.service.UpdateKey(keyID, userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, key)
}

// RotateKey handles POST /encryption/keys/:id/rotate
func (h *Handler) RotateKey(c *gin.Context) {
	keyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid key ID"})
		return
	}

	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	key, err := h.service.RotateKey(keyID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, key)
}

// RevokeKey handles POST /encryption/keys/:id/revoke
func (h *Handler) RevokeKey(c *gin.Context) {
	keyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid key ID"})
		return
	}

	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	err := h.service.RevokeKey(keyID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "key revoked"})
}

// GetActiveKey handles GET /encryption/keys/active
func (h *Handler) GetActiveKey(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	if institutionID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "institution_id is required"})
		return
	}

	key, err := h.service.GetActiveKey(institutionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, key)
}

// EncryptData handles POST /encryption/encrypt
func (h *Handler) EncryptData(c *gin.Context) {
	var req EncryptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	encryptedData, err := h.service.EncryptSensitiveData(
		c.Request.Context(),
		req.DataType,
		req.EntityID,
		req.EntityType,
		req.Plaintext,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"encrypted_value": encryptedData.EncryptedValue,
		"checksum": encryptedData.Checksum,
		"key_id": encryptedData.KeyID,
		"algorithm": encryptedData.Algorithm,
	})
}

// DecryptData handles POST /encryption/decrypt
func (h *Handler) DecryptData(c *gin.Context) {
	var req DecryptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	plaintext, err := h.service.DecryptSensitiveData(c.Request.Context(), req.DataID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"decrypted_value": plaintext,
	})
}

// GetOperations handles GET /encryption/operations
func (h *Handler) GetOperations(c *gin.Context) {
	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	operations, err := h.service.GetOperations(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, operations)
}

// GetConfig handles GET /encryption/config
func (h *Handler) GetConfig(c *gin.Context) {
	userID := c.GetUint64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	config, err := h.service.GetConfig(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, config)
}
