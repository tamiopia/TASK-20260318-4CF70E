package authorization

import (
	"time"
)

// PermissionType represents different types of permissions
type PermissionType string

const (
	PermissionRead   PermissionType = "READ"
	PermissionWrite  PermissionType = "WRITE"
	PermissionDelete PermissionType = "DELETE"
	PermissionShare  PermissionType = "SHARE"
	PermissionAdmin  PermissionType = "ADMIN"
)

// ResourceType represents different types of resources
type ResourceType string

const (
	ResourceTypeClient       ResourceType = "CLIENT"
	ResourceTypeSupplier     ResourceType = "SUPPLIER"
	ResourceTypeCase        ResourceType = "CASE"
	ResourceTypeFile        ResourceType = "FILE"
	ResourceTypeUser        ResourceType = "USER"
	ResourceTypeInstitution ResourceType = "INSTITUTION"
	ResourceTypeDepartment   ResourceType = "DEPARTMENT"
	ResourceTypeTeam        ResourceType = "TEAM"
)

// AccessLevel represents access levels for resources
type AccessLevel string

const (
	AccessLevelNone       AccessLevel = "NONE"
	AccessLevelRead       AccessLevel = "READ"
	AccessLevelWrite      AccessLevel = "WRITE"
	AccessLevelDelete     AccessLevel = "DELETE"
	AccessLevelAdmin      AccessLevel = "ADMIN"
	AccessLevelOwner      AccessLevel = "OWNER"
)

// ObjectPermission represents permission on a specific object
type ObjectPermission struct {
	ID            uint64        `json:"id" db:"id"`
	UserID         uint64        `json:"user_id" db:"user_id"`
	ResourceType   ResourceType  `json:"resource_type" db:"resource_type"`
	ResourceID     uint64        `json:"resource_id" db:"resource_id"`
	Permission     PermissionType `json:"permission" db:"permission"`
	AccessLevel    AccessLevel    `json:"access_level" db:"access_level"`
	InstitutionID uint64        `json:"institution_id" db:"institution_id"`
	GrantedBy      uint64        `json:"granted_by" db:"granted_by"`
	GrantedAt      time.Time     `json:"granted_at" db:"granted_at"`
	ExpiresAt      *time.Time    `json:"expires_at" db:"expires_at"`
	IsActive       bool          `json:"is_active" db:"is_active"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
}

// RolePermission represents permission granted through a role
type RolePermission struct {
	ID            uint64        `json:"id" db:"id"`
	RoleID         uint64        `json:"role_id" db:"role_id"`
	ResourceType   ResourceType  `json:"resource_type" db:"resource_type"`
	Permission     PermissionType `json:"permission" db:"permission"`
	AccessLevel    AccessLevel    `json:"access_level" db:"access_level"`
	InstitutionID uint64        `json:"institution_id" db:"institution_id"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
}

// AccessRequest represents a request for access to a resource
type AccessRequest struct {
	ID            uint64        `json:"id" db:"id"`
	UserID         uint64        `json:"user_id" db:"user_id"`
	ResourceType   ResourceType  `json:"resource_type" db:"resource_type"`
	ResourceID     uint64        `json:"resource_id" db:"resource_id"`
	RequestedLevel AccessLevel    `json:"requested_level" db:"requested_level"`
	Reason         string        `json:"reason" db:"reason"`
	Status         string        `json:"status" db:"status"` // PENDING, APPROVED, REJECTED
	RequestedBy    uint64        `json:"requested_by" db:"requested_by"`
	ApprovedBy     *uint64       `json:"approved_by" db:"approved_by"`
	ApprovedAt     *time.Time    `json:"approved_at" db:"approved_at"`
	ExpiresAt      *time.Time    `json:"expires_at" db:"expires_at"`
	InstitutionID uint64        `json:"institution_id" db:"institution_id"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
}

// AccessPolicy represents an access control policy
type AccessPolicy struct {
	ID            uint64        `json:"id" db:"id"`
	Name           string        `json:"name" db:"name"`
	Description    string        `json:"description" db:"description"`
	ResourceType   ResourceType  `json:"resource_type" db:"resource_type"`
	Rule           string        `json:"rule" db:"rule"` // JSON expression for rule evaluation
	Effect         string        `json:"effect" db:"effect"` // ALLOW, DENY
	Priority       int           `json:"priority" db:"priority"`
	InstitutionID uint64        `json:"institution_id" db:"institution_id"`
	IsActive       bool          `json:"is_active" db:"is_active"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
	CreatedBy      uint64        `json:"created_by" db:"created_by"`
}

// AccessContext represents the context for access evaluation
type AccessContext struct {
	UserID         uint64                  `json:"user_id"`
	InstitutionID uint64                  `json:"institution_id"`
	ResourceType   ResourceType            `json:"resource_type"`
	ResourceID     uint64                  `json:"resource_id"`
	RequestedLevel AccessLevel             `json:"requested_level"`
	UserRoles      []string                 `json:"user_roles"`
	UserScopes     []string                 `json:"user_scopes"`
	RequestTime    time.Time                `json:"request_time"`
	IPAddress      string                   `json:"ip_address"`
	UserAgent      string                   `json:"user_agent"`
	Metadata       map[string]interface{}    `json:"metadata"`
}

// AccessDecision represents the result of access evaluation
type AccessDecision struct {
	Allowed        bool                    `json:"allowed"`
	AccessLevel    AccessLevel              `json:"access_level"`
	Reason         string                   `json:"reason"`
	PolicyApplied   *AccessPolicy            `json:"policy_applied"`
	PermissionUsed  *ObjectPermission        `json:"permission_used"`
	RoleUsed       *RolePermission          `json:"role_used"`
	EvaluatedAt    time.Time                `json:"evaluated_at"`
	EvaluationTime  int64                   `json:"evaluation_time"` // in milliseconds
}

// AccessLog represents a log of access attempts
type AccessLog struct {
	ID            uint64        `json:"id" db:"id"`
	UserID         uint64        `json:"user_id" db:"user_id"`
	ResourceType   ResourceType  `json:"resource_type" db:"resource_type"`
	ResourceID     uint64        `json:"resource_id" db:"resource_id"`
	RequestedLevel AccessLevel    `json:"requested_level" db:"requested_level"`
	Decision       bool          `json:"decision" db:"decision"`
	AccessLevel    AccessLevel    `json:"access_level" db:"access_level"`
	Reason         string        `json:"reason" db:"reason"`
	IPAddress      string        `json:"ip_address" db:"ip_address"`
	UserAgent      string        `json:"user_agent" db:"user_agent"`
	Duration       int64         `json:"duration" db:"duration"` // in milliseconds
	InstitutionID uint64        `json:"institution_id" db:"institution_id"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
}
