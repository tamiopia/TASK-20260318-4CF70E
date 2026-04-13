package authorization

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// AuthorizationMiddleware provides object-level authorization
type AuthorizationMiddleware struct {
	service *Service
}

func NewAuthorizationMiddleware(service *Service) *AuthorizationMiddleware {
	return &AuthorizationMiddleware{service: service}
}

// RequireAccess creates middleware that requires specific access level
func (m *AuthorizationMiddleware) RequireAccess(resourceType ResourceType, accessLevel AccessLevel) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetUint64("user_id")
		institutionID := c.GetUint64("institution_id")
		
		// Extract resource ID from URL parameters or request body
		resourceID, err := m.extractResourceID(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid resource ID"})
			c.Abort()
			return
		}
		
		// Create access context
		accessCtx := &AccessContext{
			UserID:         userID,
			InstitutionID: institutionID,
			ResourceType:   resourceType,
			ResourceID:     resourceID,
			RequestedLevel: accessLevel,
			UserRoles:      m.getUserRoles(c),
			UserScopes:     m.getUserScopes(c),
			RequestTime:    getCurrentTime(),
			IPAddress:      c.ClientIP(),
			UserAgent:      c.GetHeader("User-Agent"),
			Metadata:       make(map[string]interface{}),
		}
		
		// Check access
		decision, err := m.service.CheckAccess(c.Request.Context(), accessCtx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "access check failed"})
			c.Abort()
			return
		}
		
		// If access denied, return appropriate error
		if !decision.Allowed {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "access denied",
				"reason": decision.Reason,
				"required_level": string(accessLevel),
				"resource_type": string(resourceType),
				"resource_id": resourceID,
			})
			c.Abort()
			return
		}
		
		// Store decision in context for potential use in handlers
		c.Set("access_decision", decision)
		c.Next()
	}
}

// RequireOwnership creates middleware that requires ownership of the resource
func (m *AuthorizationMiddleware) RequireOwnership(resourceType ResourceType) gin.HandlerFunc {
	return m.RequireAccess(resourceType, AccessLevelOwner)
}

// RequireReadAccess creates middleware that requires read access
func (m *AuthorizationMiddleware) RequireReadAccess(resourceType ResourceType) gin.HandlerFunc {
	return m.RequireAccess(resourceType, AccessLevelRead)
}

// RequireWriteAccess creates middleware that requires write access
func (m *AuthorizationMiddleware) RequireWriteAccess(resourceType ResourceType) gin.HandlerFunc {
	return m.RequireAccess(resourceType, AccessLevelWrite)
}

// RequireDeleteAccess creates middleware that requires delete access
func (m *AuthorizationMiddleware) RequireDeleteAccess(resourceType ResourceType) gin.HandlerFunc {
	return m.RequireAccess(resourceType, AccessLevelDelete)
}

// RequireAdminAccess creates middleware that requires admin access
func (m *AuthorizationMiddleware) RequireAdminAccess(resourceType ResourceType) gin.HandlerFunc {
	return m.RequireAccess(resourceType, AccessLevelAdmin)
}

// extractResourceID extracts resource ID from the request
func (m *AuthorizationMiddleware) extractResourceID(c *gin.Context) (uint64, error) {
	// Try to get from URL parameters first
	if idParam := c.Param("id"); idParam != "" {
		return strconv.ParseUint(idParam, 10, 64)
	}
	
	// Try to get from query parameters
	if idParam := c.Query("id"); idParam != "" {
		return strconv.ParseUint(idParam, 10, 64)
	}
	
	// Try to get from request body for POST/PUT requests
	if c.Request.Method == "POST" || c.Request.Method == "PUT" {
		var body map[string]interface{}
		if err := c.ShouldBindJSON(&body); err == nil {
			if id, ok := body["id"].(float64); ok {
				return uint64(id), nil
			}
			if id, ok := body["resource_id"].(float64); ok {
				return uint64(id), nil
			}
		}
	}
	
	return 0, fmt.Errorf("resource ID not found")
}

// getUserRoles extracts user roles from context
func (m *AuthorizationMiddleware) getUserRoles(c *gin.Context) []string {
	if roles, exists := c.Get("user_roles"); exists {
		if roleSlice, ok := roles.([]string); ok {
			return roleSlice
		}
	}
	return []string{}
}

// getUserScopes extracts user scopes from context
func (m *AuthorizationMiddleware) getUserScopes(c *gin.Context) []string {
	if scopes, exists := c.Get("user_scopes"); exists {
		if scopeSlice, ok := scopes.([]string); ok {
			return scopeSlice
		}
	}
	return []string{}
}

// getCurrentTime returns current time (can be mocked for testing)
func getCurrentTime() time.Time {
	return time.Now()
}

// ScopeBasedAccess creates middleware for scope-based access control
func (m *AuthorizationMiddleware) ScopeBasedAccess(requiredScopes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userScopes := m.getUserScopes(c)
		
		// Check if user has any of the required scopes
		hasRequiredScope := false
		for _, requiredScope := range requiredScopes {
			for _, userScope := range userScopes {
				if userScope == requiredScope || strings.HasPrefix(userScope, requiredScope+".") {
					hasRequiredScope = true
					break
				}
			}
			if hasRequiredScope {
				break
			}
		}
		
		if !hasRequiredScope {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "insufficient scopes",
				"required": requiredScopes,
				"provided": userScopes,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// RoleBasedAccess creates middleware for role-based access control
func (m *AuthorizationMiddleware) RoleBasedAccess(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles := m.getUserRoles(c)
		
		// Check if user has any of the required roles
		hasRequiredRole := false
		for _, requiredRole := range requiredRoles {
			for _, userRole := range userRoles {
				if userRole == requiredRole {
					hasRequiredRole = true
					break
				}
			}
			if hasRequiredRole {
				break
			}
		}
		
		if !hasRequiredRole {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "insufficient roles",
				"required": requiredRoles,
				"provided": userRoles,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}
