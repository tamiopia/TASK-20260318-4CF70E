package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/yoni/pharma-compliance-platform/internal/config"
	"github.com/yoni/pharma-compliance-platform/internal/db"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUnauthorized = errors.New("unauthorized")

type Service struct {
	db  *db.DB
	cfg config.Config
}

type LoginResult struct {
	Token string
	User  SessionUser
}

type SessionUser struct {
	ID          int64             `json:"id"`
	Username    string            `json:"username"`
	DisplayName string            `json:"displayName"`
	Institution scopeEntity       `json:"institution"`
	Department  scopeEntity       `json:"department"`
	Team        scopeEntity       `json:"team"`
	Scopes      []ScopeAssignment `json:"scopes"`
	Roles       []string          `json:"roles"`
	Permissions []string          `json:"permissions"`
	Menus       []MenuItem        `json:"menus"`
}

type MenuItem struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type scopeEntity struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ScopeAssignment struct {
	InstitutionID int64  `json:"institutionId"`
	DepartmentID  *int64 `json:"departmentId,omitempty"`
	TeamID        *int64 `json:"teamId,omitempty"`
}

func NewService(database *db.DB, cfg config.Config) *Service {
	return &Service{db: database, cfg: cfg}
}

func (s *Service) Seed(ctx context.Context) error {
	if len(s.cfg.SeedAdminPassword) < 8 {
		return fmt.Errorf("seed admin password must be at least 8 characters")
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := seedOrganization(ctx, tx); err != nil {
		return err
	}

	permissionDescriptions := map[string]string{
		"dashboard.view":   "Access the dashboard shell",
		"admin.manage":     "Manage users, roles, and scopes",
		"recruitment.view": "Access recruitment workflows",
		"compliance.view":  "Access compliance workflows",
		"cases.view":       "Access case handling workflows",
		"audit.view":       "Access audit views",
	}

	var permissions []string
	for code := range permissionDescriptions {
		permissions = append(permissions, code)
	}
	sort.Strings(permissions)

	for _, code := range permissions {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO permissions (code, description) VALUES (?, ?)
			 ON DUPLICATE KEY UPDATE description = VALUES(description)`,
			code,
			permissionDescriptions[code],
		); err != nil {
			return err
		}
	}

	roleDefinitions := []struct {
		Code        string
		Name        string
		Description string
		Permissions []string
	}{
		{
			Code:        "system_admin",
			Name:        "System Administrator",
			Description: "Full administrative access",
			Permissions: permissions,
		},
		{
			Code:        "recruitment_specialist",
			Name:        "Recruitment Specialist",
			Description: "Recruitment-focused access within assigned scope",
			Permissions: []string{"dashboard.view", "recruitment.view", "cases.view"},
		},
		{
			Code:        "compliance_admin",
			Name:        "Compliance Administrator",
			Description: "Compliance-focused access within assigned scope",
			Permissions: []string{"dashboard.view", "compliance.view", "audit.view"},
		},
		{
			Code:        "business_specialist",
			Name:        "Business Specialist",
			Description: "Case-oriented business operations access",
			Permissions: []string{"dashboard.view", "cases.view"},
		},
	}

	for _, role := range roleDefinitions {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO roles (code, name, description) VALUES (?, ?, ?)
			 ON DUPLICATE KEY UPDATE name = VALUES(name), description = VALUES(description)`,
			role.Code,
			role.Name,
			role.Description,
		); err != nil {
			return err
		}

		for _, permissionCode := range role.Permissions {
			if _, err := tx.ExecContext(
				ctx,
				`INSERT IGNORE INTO role_permissions (role_id, permission_id)
				 SELECT r.id, p.id
				 FROM roles r
				 JOIN permissions p ON p.code = ?
				 WHERE r.code = ?`,
				permissionCode,
				role.Code,
			); err != nil {
				return err
			}
		}
	}

	scopeDefinitions := []struct {
		Code        string
		Name        string
		Description string
	}{
		{"global_admin_scope", "Global Admin Scope", "Initial administrative scope"},
		{"managed_scope", "Managed Scope", "Institution, department, or team scope"},
	}

	for _, scope := range scopeDefinitions {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO data_scopes (code, name, description) VALUES (?, ?, ?)
			 ON DUPLICATE KEY UPDATE name = VALUES(name), description = VALUES(description)`,
			scope.Code,
			scope.Name,
			scope.Description,
		); err != nil {
			return err
		}
	}

	demoUsers := []struct {
		Username      string
		DisplayName   string
		Password      string
		InstitutionID int64
		DepartmentID  int64
		TeamID        int64
		RoleCode      string
		Scopes        []ScopeAssignment
	}{
		{
			Username:      s.cfg.SeedAdminUsername,
			DisplayName:   s.cfg.SeedAdminName,
			Password:      s.cfg.SeedAdminPassword,
			InstitutionID: 1,
			DepartmentID:  1,
			TeamID:        1,
			RoleCode:      "system_admin",
			Scopes: []ScopeAssignment{
				{InstitutionID: 1},
				{InstitutionID: 2},
			},
		},
		{
			Username:      "recruiter.north",
			DisplayName:   "North Recruitment Specialist",
			Password:      "recruit1234",
			InstitutionID: 1,
			DepartmentID:  1,
			TeamID:        1,
			RoleCode:      "recruitment_specialist",
			Scopes: []ScopeAssignment{
				{InstitutionID: 1, DepartmentID: int64ptr(1), TeamID: int64ptr(1)},
			},
		},
		{
			Username:      "recruiter.south",
			DisplayName:   "South Recruitment Specialist",
			Password:      "recruit1234",
			InstitutionID: 1,
			DepartmentID:  1,
			TeamID:        2,
			RoleCode:      "recruitment_specialist",
			Scopes: []ScopeAssignment{
				{InstitutionID: 1, DepartmentID: int64ptr(1), TeamID: int64ptr(2)},
			},
		},
		{
			Username:      "compliance.lead",
			DisplayName:   "Compliance Lead",
			Password:      "compliance1234",
			InstitutionID: 1,
			DepartmentID:  2,
			TeamID:        3,
			RoleCode:      "compliance_admin",
			Scopes: []ScopeAssignment{
				{InstitutionID: 1, DepartmentID: int64ptr(2)},
			},
		},
		{
			Username:      "business.branch",
			DisplayName:   "Branch Business Specialist",
			Password:      "business1234",
			InstitutionID: 2,
			DepartmentID:  3,
			TeamID:        4,
			RoleCode:      "business_specialist",
			Scopes: []ScopeAssignment{
				{InstitutionID: 2},
			},
		},
	}

	for _, demoUser := range demoUsers {
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(demoUser.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO users (
				username,
				display_name,
				password_hash,
				institution_id,
				department_id,
				team_id,
				is_active
			) VALUES (?, ?, ?, ?, ?, ?, 1)
			ON DUPLICATE KEY UPDATE
				display_name = VALUES(display_name),
				password_hash = VALUES(password_hash),
				institution_id = VALUES(institution_id),
				department_id = VALUES(department_id),
				team_id = VALUES(team_id),
				is_active = VALUES(is_active)`,
			demoUser.Username,
			demoUser.DisplayName,
			string(passwordHash),
			demoUser.InstitutionID,
			demoUser.DepartmentID,
			demoUser.TeamID,
		); err != nil {
			return err
		}

		if _, err := tx.ExecContext(
			ctx,
			`DELETE ur FROM user_roles ur
			 JOIN users u ON u.id = ur.user_id
			 WHERE u.username = ?`,
			demoUser.Username,
		); err != nil {
			return err
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO user_roles (user_id, role_id)
			 SELECT u.id, r.id
			 FROM users u
			 JOIN roles r ON r.code = ?
			 WHERE u.username = ?`,
			demoUser.RoleCode,
			demoUser.Username,
		); err != nil {
			return err
		}

		if _, err := tx.ExecContext(
			ctx,
			`DELETE usa FROM user_scope_assignments usa
			 JOIN users u ON u.id = usa.user_id
			 WHERE u.username = ?`,
			demoUser.Username,
		); err != nil {
			return err
		}

		scopeCode := "managed_scope"
		if demoUser.RoleCode == "system_admin" {
			scopeCode = "global_admin_scope"
		}

		for _, assignment := range demoUser.Scopes {
			if _, err := tx.ExecContext(
				ctx,
				`INSERT INTO user_scope_assignments (user_id, scope_id, institution_id, department_id, team_id)
				 SELECT u.id, s.id, ?, ?, ?
				 FROM users u
				 JOIN data_scopes s ON s.code = ?
				 WHERE u.username = ?`,
				assignment.InstitutionID,
				assignment.DepartmentID,
				assignment.TeamID,
				scopeCode,
				demoUser.Username,
			); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (s *Service) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	var userID, institutionID, departmentID, teamID int64
	var storedHash, displayName, institutionName, departmentName, teamName string

	err := s.db.SQL.QueryRowContext(
		ctx,
		`SELECT
			u.id,
			u.password_hash,
			u.display_name,
			i.id,
			i.name,
			d.id,
			d.name,
			t.id,
			t.name
		FROM users u
		JOIN institutions i ON i.id = u.institution_id
		JOIN departments d ON d.id = u.department_id
		JOIN teams t ON t.id = u.team_id
		WHERE u.username = ? AND u.is_active = 1`,
		username,
	).Scan(
		&userID,
		&storedHash,
		&displayName,
		&institutionID,
		&institutionName,
		&departmentID,
		&departmentName,
		&teamID,
		&teamName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, tokenHash, err := generateToken()
	if err != nil {
		return nil, err
	}

	ttlHours, err := time.ParseDuration(s.cfg.SessionTTLHours + "h")
	if err != nil {
		ttlHours = 8 * time.Hour
	}

	if _, err := s.db.SQL.ExecContext(
		ctx,
		`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)`,
		userID,
		tokenHash,
		time.Now().UTC().Add(ttlHours),
	); err != nil {
		return nil, err
	}

	user, err := s.userByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.DisplayName = displayName
	user.Institution.ID = institutionID
	user.Institution.Name = institutionName
	user.Department.ID = departmentID
	user.Department.Name = departmentName
	user.Team.ID = teamID
	user.Team.Name = teamName

	return &LoginResult{
		Token: token,
		User:  *user,
	}, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	tokenHash := hashToken(token)
	if _, err := s.db.SQL.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash); err != nil {
		return err
	}

	return nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (*SessionUser, error) {
	if token == "" {
		return nil, ErrUnauthorized
	}

	var userID int64
	err := s.db.SQL.QueryRowContext(
		ctx,
		`SELECT user_id
		 FROM sessions
		 WHERE token_hash = ? AND expires_at > UTC_TIMESTAMP()`,
		hashToken(token),
	).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}

	user, err := s.userByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) userByID(ctx context.Context, userID int64) (*SessionUser, error) {
	var user SessionUser

	err := s.db.SQL.QueryRowContext(
		ctx,
		`SELECT
			u.id,
			u.username,
			u.display_name,
			i.id,
			i.name,
			d.id,
			d.name,
			t.id,
			t.name
		FROM users u
		JOIN institutions i ON i.id = u.institution_id
		JOIN departments d ON d.id = u.department_id
		JOIN teams t ON t.id = u.team_id
		WHERE u.id = ?`,
		userID,
	).Scan(
		&user.ID,
		&user.Username,
		&user.DisplayName,
		&user.Institution.ID,
		&user.Institution.Name,
		&user.Department.ID,
		&user.Department.Name,
		&user.Team.ID,
		&user.Team.Name,
	)
	if err != nil {
		return nil, err
	}

	roleRows, err := s.db.SQL.QueryContext(
		ctx,
		`SELECT r.code
		 FROM user_roles ur
		 JOIN roles r ON r.id = ur.role_id
		 WHERE ur.user_id = ?
		 ORDER BY r.code`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer roleRows.Close()

	for roleRows.Next() {
		var role string
		if err := roleRows.Scan(&role); err != nil {
			return nil, err
		}
		user.Roles = append(user.Roles, role)
	}

	permissionRows, err := s.db.SQL.QueryContext(
		ctx,
		`SELECT DISTINCT p.code
		 FROM user_roles ur
		 JOIN role_permissions rp ON rp.role_id = ur.role_id
		 JOIN permissions p ON p.id = rp.permission_id
		 WHERE ur.user_id = ?
		 ORDER BY p.code`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer permissionRows.Close()

	for permissionRows.Next() {
		var permission string
		if err := permissionRows.Scan(&permission); err != nil {
			return nil, err
		}
		user.Permissions = append(user.Permissions, permission)
	}

	scopeRows, err := s.db.SQL.QueryContext(
		ctx,
		`SELECT institution_id, department_id, team_id
		 FROM user_scope_assignments
		 WHERE user_id = ?
		 ORDER BY institution_id, department_id, team_id`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer scopeRows.Close()

	for scopeRows.Next() {
		var scope ScopeAssignment
		if err := scopeRows.Scan(&scope.InstitutionID, &scope.DepartmentID, &scope.TeamID); err != nil {
			return nil, err
		}
		user.Scopes = append(user.Scopes, scope)
	}

	user.Menus = BuildMenus(user.Permissions)

	return &user, nil
}

func BuildMenus(permissions []string) []MenuItem {
	seen := map[string]bool{}
	var menus []MenuItem

	addMenu := func(key, label string) {
		if seen[key] {
			return
		}
		seen[key] = true
		menus = append(menus, MenuItem{Key: key, Label: label})
	}

	addMenu("dashboard", "Dashboard")

	for _, permission := range permissions {
		switch {
		case strings.HasPrefix(permission, "admin."):
			addMenu("admin", "Administration")
		case strings.HasPrefix(permission, "recruitment."):
			addMenu("recruitment", "Recruitment")
		case strings.HasPrefix(permission, "compliance."):
			addMenu("compliance", "Compliance")
		case strings.HasPrefix(permission, "cases."):
			addMenu("cases", "Case Ledger")
		case strings.HasPrefix(permission, "audit."):
			addMenu("audit", "Audit Logs")
		}
	}

	return menus
}

func generateToken() (plain string, hashed string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}

	plain = base64.RawURLEncoding.EncodeToString(buf)
	hashed = hashToken(plain)

	return plain, hashed, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", sum[:])
}

func seedOrganization(ctx context.Context, tx *sql.Tx) error {
	statements := []struct {
		query string
		args  []any
	}{
		{
			query: `INSERT INTO institutions (id, code, name) VALUES (1, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"default-inst", "Default Institution"},
		},
		{
			query: `INSERT INTO departments (id, institution_id, code, name) VALUES (1, 1, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"recruitment-ops", "Recruitment Operations"},
		},
		{
			query: `INSERT INTO teams (id, department_id, institution_id, code, name) VALUES (1, 1, 1, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"north-hiring", "North Hiring Team"},
		},
		{
			query: `INSERT INTO teams (id, department_id, institution_id, code, name) VALUES (2, 1, 1, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"south-hiring", "South Hiring Team"},
		},
		{
			query: `INSERT INTO departments (id, institution_id, code, name) VALUES (2, 1, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"compliance-ops", "Compliance Operations"},
		},
		{
			query: `INSERT INTO teams (id, department_id, institution_id, code, name) VALUES (3, 2, 1, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"qualification-review", "Qualification Review Team"},
		},
		{
			query: `INSERT INTO institutions (id, code, name) VALUES (2, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"branch-inst", "Branch Institution"},
		},
		{
			query: `INSERT INTO departments (id, institution_id, code, name) VALUES (3, 2, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"branch-business", "Branch Business Operations"},
		},
		{
			query: `INSERT INTO teams (id, department_id, institution_id, code, name) VALUES (4, 3, 2, ?, ?)
				ON DUPLICATE KEY UPDATE code = VALUES(code), name = VALUES(name)`,
			args: []any{"satellite-team", "Satellite Team"},
		},
	}

	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement.query, statement.args...); err != nil {
			return err
		}
	}

	return nil
}

func (u *SessionUser) HasPermission(permission string) bool {
	for _, granted := range u.Permissions {
		if granted == permission {
			return true
		}
	}
	return false
}

func (u *SessionUser) HasRole(role string) bool {
	for _, granted := range u.Roles {
		if granted == role {
			return true
		}
	}
	return false
}

func int64ptr(value int64) *int64 {
	return &value
}
