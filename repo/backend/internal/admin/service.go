package admin

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"github.com/yoni/pharma-compliance-platform/internal/auth"
	"github.com/yoni/pharma-compliance-platform/internal/db"
)

type Service struct {
	db *db.DB
}

type Role struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ScopeOption struct {
	Label         string `json:"label"`
	InstitutionID int64  `json:"institutionId"`
	DepartmentID  *int64 `json:"departmentId,omitempty"`
	TeamID        *int64 `json:"teamId,omitempty"`
}

type Team struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type Department struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Name  string `json:"name"`
	Teams []Team `json:"teams"`
}

type Institution struct {
	ID          int64        `json:"id"`
	Code        string       `json:"code"`
	Name        string       `json:"name"`
	Departments []Department `json:"departments"`
}

func NewService(database *db.DB) *Service {
	return &Service{db: database}
}

func (s *Service) ListVisibleUsers(ctx context.Context, currentUser *auth.SessionUser) ([]auth.SessionUser, error) {
	query := `
SELECT DISTINCT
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
`

	var args []any
	if !currentUser.HasRole("system_admin") {
		query += `
JOIN user_scope_assignments usa ON usa.user_id = ?
WHERE u.institution_id = usa.institution_id
  AND (usa.department_id IS NULL OR u.department_id = usa.department_id)
  AND (usa.team_id IS NULL OR u.team_id = usa.team_id)
`
		args = append(args, currentUser.ID)
	}

	query += " ORDER BY u.username"

	rows, err := s.db.SQL.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []auth.SessionUser
	for rows.Next() {
		var user auth.SessionUser
		if err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.DisplayName,
			&user.Institution.ID,
			&user.Institution.Name,
			&user.Department.ID,
			&user.Department.Name,
			&user.Team.ID,
			&user.Team.Name,
		); err != nil {
			return nil, err
		}

		if err := s.loadUserRelations(ctx, &user); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `SELECT code, name, description FROM roles ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.Code, &role.Name, &role.Description); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (s *Service) OrganizationTree(ctx context.Context) ([]Institution, []ScopeOption, error) {
	query := `
SELECT
	i.id,
	i.code,
	i.name,
	d.id,
	d.code,
	d.name,
	t.id,
	t.code,
	t.name
FROM institutions i
LEFT JOIN departments d ON d.institution_id = i.id
LEFT JOIN teams t ON t.department_id = d.id
ORDER BY i.id, d.id, t.id`

	rows, err := s.db.SQL.QueryContext(ctx, query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	institutionMap := map[int64]*Institution{}
	departmentMap := map[string]*Department{}

	for rows.Next() {
		var (
			institutionID   int64
			institutionCode string
			institutionName string
			departmentID    sql.NullInt64
			departmentCode  sql.NullString
			departmentName  sql.NullString
			teamID          sql.NullInt64
			teamCode        sql.NullString
			teamName        sql.NullString
		)

		if err := rows.Scan(
			&institutionID,
			&institutionCode,
			&institutionName,
			&departmentID,
			&departmentCode,
			&departmentName,
			&teamID,
			&teamCode,
			&teamName,
		); err != nil {
			return nil, nil, err
		}

		inst, ok := institutionMap[institutionID]
		if !ok {
			inst = &Institution{ID: institutionID, Code: institutionCode, Name: institutionName}
			institutionMap[institutionID] = inst
		}

		if departmentID.Valid {
			key := fmt.Sprintf("%d:%d", institutionID, departmentID.Int64)
			dept, ok := departmentMap[key]
			if !ok {
				dept = &Department{ID: departmentID.Int64, Code: departmentCode.String, Name: departmentName.String}
				departmentMap[key] = dept
				inst.Departments = append(inst.Departments, *dept)
			}

			if teamID.Valid {
				for index := range inst.Departments {
					if inst.Departments[index].ID == departmentID.Int64 {
						inst.Departments[index].Teams = append(inst.Departments[index].Teams, Team{
							ID:   teamID.Int64,
							Code: teamCode.String,
							Name: teamName.String,
						})
					}
				}
			}
		}
	}

	var institutions []Institution
	for _, institution := range institutionMap {
		sort.Slice(institution.Departments, func(i, j int) bool {
			return institution.Departments[i].ID < institution.Departments[j].ID
		})
		institutions = append(institutions, *institution)
	}
	sort.Slice(institutions, func(i, j int) bool {
		return institutions[i].ID < institutions[j].ID
	})

	var scopes []ScopeOption
	for _, institution := range institutions {
		scopes = append(scopes, ScopeOption{
			Label:         institution.Name + " / All departments",
			InstitutionID: institution.ID,
		})

		for _, department := range institution.Departments {
			departmentID := department.ID
			scopes = append(scopes, ScopeOption{
				Label:         institution.Name + " / " + department.Name,
				InstitutionID: institution.ID,
				DepartmentID:  &departmentID,
			})

			for _, team := range department.Teams {
				teamID := team.ID
				departmentRef := department.ID
				scopes = append(scopes, ScopeOption{
					Label:         institution.Name + " / " + department.Name + " / " + team.Name,
					InstitutionID: institution.ID,
					DepartmentID:  &departmentRef,
					TeamID:        &teamID,
				})
			}
		}
	}

	return institutions, scopes, nil
}

func (s *Service) UpdateUserRoles(ctx context.Context, actor *auth.SessionUser, targetUserID int64, roleCodes []string) error {
	if !actor.HasPermission("admin.manage") {
		return auth.ErrUnauthorized
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = ?`, targetUserID); err != nil {
		return err
	}

	for _, roleCode := range roleCodes {
		roleCode = strings.TrimSpace(roleCode)
		if roleCode == "" {
			continue
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO user_roles (user_id, role_id)
			 SELECT ?, id FROM roles WHERE code = ?`,
			targetUserID,
			roleCode,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

type ScopeAssignmentInput struct {
	InstitutionID int64  `json:"institutionId"`
	DepartmentID  *int64 `json:"departmentId"`
	TeamID        *int64 `json:"teamId"`
}

func (s *Service) UpdateUserScopes(ctx context.Context, actor *auth.SessionUser, targetUserID int64, assignments []ScopeAssignmentInput) error {
	if !actor.HasPermission("admin.manage") {
		return auth.ErrUnauthorized
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var scopeID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM data_scopes WHERE code = 'managed_scope'`).Scan(&scopeID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM user_scope_assignments WHERE user_id = ?`, targetUserID); err != nil {
		return err
	}

	for _, assignment := range assignments {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO user_scope_assignments (user_id, scope_id, institution_id, department_id, team_id)
			 VALUES (?, ?, ?, ?, ?)`,
			targetUserID,
			scopeID,
			assignment.InstitutionID,
			assignment.DepartmentID,
			assignment.TeamID,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *Service) loadUserRelations(ctx context.Context, user *auth.SessionUser) error {
	roleRows, err := s.db.SQL.QueryContext(
		ctx,
		`SELECT r.code
		 FROM user_roles ur
		 JOIN roles r ON r.id = ur.role_id
		 WHERE ur.user_id = ?
		 ORDER BY r.code`,
		user.ID,
	)
	if err != nil {
		return err
	}
	defer roleRows.Close()

	for roleRows.Next() {
		var role string
		if err := roleRows.Scan(&role); err != nil {
			return err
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
		user.ID,
	)
	if err != nil {
		return err
	}
	defer permissionRows.Close()

	for permissionRows.Next() {
		var permission string
		if err := permissionRows.Scan(&permission); err != nil {
			return err
		}
		user.Permissions = append(user.Permissions, permission)
	}

	scopeRows, err := s.db.SQL.QueryContext(
		ctx,
		`SELECT institution_id, department_id, team_id
		 FROM user_scope_assignments
		 WHERE user_id = ?
		 ORDER BY institution_id, department_id, team_id`,
		user.ID,
	)
	if err != nil {
		return err
	}
	defer scopeRows.Close()

	for scopeRows.Next() {
		var scope auth.ScopeAssignment
		if err := scopeRows.Scan(&scope.InstitutionID, &scope.DepartmentID, &scope.TeamID); err != nil {
			return err
		}
		user.Scopes = append(user.Scopes, scope)
	}

	user.Menus = auth.BuildMenus(user.Permissions)
	return nil
}
