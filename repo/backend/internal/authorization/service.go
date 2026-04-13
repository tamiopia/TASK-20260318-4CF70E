package authorization

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	permissionRepo PermissionRepository
	policyRepo     PolicyRepository
	accessLogRepo  AccessLogRepository
}

type PermissionRepository interface {
	GetUserPermissions(ctx context.Context, userID, institutionID uint64) ([]*ObjectPermission, error)
	GetRolePermissions(ctx context.Context, roleID uint64) ([]*RolePermission, error)
	CreatePermission(ctx context.Context, permission *ObjectPermission) error
	RevokePermission(ctx context.Context, permissionID uint64) error
}

type PolicyRepository interface {
	GetActivePolicies(ctx context.Context, institutionID uint64) ([]*AccessPolicy, error)
	EvaluatePolicy(ctx context.Context, policy *AccessPolicy, context *AccessContext) (bool, error)
}

type AccessLogRepository interface {
	LogAccess(ctx context.Context, log *AccessLog) error
}

func NewService(permissionRepo PermissionRepository, policyRepo PolicyRepository, accessLogRepo AccessLogRepository) *Service {
	return &Service{
		permissionRepo: permissionRepo,
		policyRepo:     policyRepo,
		accessLogRepo:  accessLogRepo,
	}
}

// CheckAccess evaluates access rights for a user to a specific resource
func (s *Service) CheckAccess(ctx context.Context, accessCtx *AccessContext) (*AccessDecision, error) {
	startTime := time.Now()
	
	decision := &AccessDecision{
		Allowed:       false,
		AccessLevel:   AccessLevelNone,
		Reason:        "Access denied by default",
		EvaluatedAt:   time.Now(),
		EvaluationTime: 0,
	}
	
	// 1. Check direct object permissions
	permissions, err := s.permissionRepo.GetUserPermissions(ctx, accessCtx.UserID, accessCtx.InstitutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}
	
	for _, perm := range permissions {
		if perm.ResourceType == accessCtx.ResourceType && 
		   perm.ResourceID == accessCtx.ResourceID && 
		   perm.IsActive {
			
			if s.hasRequiredAccess(perm.AccessLevel, accessCtx.RequestedLevel) {
				decision.Allowed = true
				decision.AccessLevel = perm.AccessLevel
				decision.Reason = "Direct object permission granted"
				decision.PermissionUsed = perm
				break
			}
		}
	}
	
	// 2. If not granted by direct permissions, check role-based permissions
	if !decision.Allowed {
		rolePermissions, err := s.getUserRolePermissions(ctx, accessCtx.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to get role permissions: %w", err)
		}
		
		for _, rolePerm := range rolePermissions {
			if rolePerm.ResourceType == accessCtx.ResourceType {
				if s.hasRequiredAccess(rolePerm.AccessLevel, accessCtx.RequestedLevel) {
					decision.Allowed = true
					decision.AccessLevel = rolePerm.AccessLevel
					decision.Reason = "Role-based permission granted"
					decision.RoleUsed = rolePerm
					break
				}
			}
		}
	}
	
	// 3. Apply access policies
	if decision.Allowed {
		policies, err := s.policyRepo.GetActivePolicies(ctx, accessCtx.InstitutionID)
		if err != nil {
			return nil, fmt.Errorf("failed to get policies: %w", err)
		}
		
		for _, policy := range policies {
			if policy.ResourceType == accessCtx.ResourceType {
				allowed, err := s.policyRepo.EvaluatePolicy(ctx, policy, accessCtx)
				if err != nil {
					continue // Skip policy on error
				}
				
				if policy.Effect == "DENY" && allowed {
					decision.Allowed = false
					decision.AccessLevel = AccessLevelNone
					decision.Reason = "Access denied by policy: " + policy.Name
					decision.PolicyApplied = policy
					break
				}
			}
		}
	}
	
	// 4. Final evaluation time
	decision.EvaluationTime = time.Since(startTime).Milliseconds()
	
	// 5. Log access attempt
	go s.logAccessAttempt(ctx, accessCtx, decision)
	
	return decision, nil
}

// GrantPermission grants a permission to a user
func (s *Service) GrantPermission(ctx context.Context, permission *ObjectPermission) error {
	// Check if user has authority to grant this permission
	accessCtx := &AccessContext{
		UserID:         getUserID(ctx),
		InstitutionID: permission.InstitutionID,
		ResourceType:   permission.ResourceType,
		ResourceID:     permission.ResourceID,
		RequestedLevel: AccessLevelAdmin,
		RequestTime:    time.Now(),
	}
	
	decision, err := s.CheckAccess(ctx, accessCtx)
	if err != nil {
		return fmt.Errorf("failed to check grant authority: %w", err)
	}
	
	if !decision.Allowed {
		return fmt.Errorf("insufficient permissions to grant access")
	}
	
	permission.GrantedBy = getUserID(ctx)
	permission.GrantedAt = time.Now()
	permission.IsActive = true
	
	return s.permissionRepo.CreatePermission(ctx, permission)
}

// RevokePermission revokes a permission from a user
func (s *Service) RevokePermission(ctx context.Context, permissionID uint64) error {
	return s.permissionRepo.RevokePermission(ctx, permissionID)
}

// RequestAccess creates an access request
func (s *Service) RequestAccess(ctx context.Context, request *AccessRequest) error {
	request.RequestedBy = getUserID(ctx)
	request.Status = "PENDING"
	request.CreatedAt = time.Now()
	
	// Store the access request (implementation would save to database)
	return nil
}

// getUserRolePermissions gets all permissions through user roles
func (s *Service) getUserRolePermissions(ctx context.Context, userID uint64) ([]*RolePermission, error) {
	// This would get user roles and then get permissions for each role
	// For now, return empty slice
	return []*RolePermission{}, nil
}

// hasRequiredAccess checks if the granted access level meets the required level
func (s *Service) hasRequiredAccess(granted, required AccessLevel) bool {
	levels := map[AccessLevel]int{
		AccessLevelNone:   0,
		AccessLevelRead:   1,
		AccessLevelWrite:  2,
		AccessLevelDelete: 3,
		AccessLevelAdmin:  4,
		AccessLevelOwner:  5,
	}
	
	return levels[granted] >= levels[required]
}

// logAccessAttempt logs access attempt for audit trail
func (s *Service) logAccessAttempt(ctx context.Context, accessCtx *AccessContext, decision *AccessDecision) {
	log := &AccessLog{
		UserID:         accessCtx.UserID,
		ResourceType:   accessCtx.ResourceType,
		ResourceID:     accessCtx.ResourceID,
		RequestedLevel: accessCtx.RequestedLevel,
		Decision:       decision.Allowed,
		AccessLevel:    decision.AccessLevel,
		Reason:         decision.Reason,
		IPAddress:      accessCtx.IPAddress,
		UserAgent:      accessCtx.UserAgent,
		Duration:       decision.EvaluationTime,
		InstitutionID: accessCtx.InstitutionID,
		CreatedAt:      time.Now(),
	}
	
	s.accessLogRepo.LogAccess(ctx, log)
}

// Helper functions
func getUserID(ctx context.Context) uint64 {
	if userID, ok := ctx.Value("user_id").(uint64); ok {
		return userID
	}
	return 1 // Default user ID for system operations
}
