package recruitment

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/yoni/pharma-compliance-platform/internal/auth"
	"github.com/yoni/pharma-compliance-platform/internal/db"
)

var ErrDuplicateCandidate = errors.New("duplicate candidate detected")

type Service struct {
	db *db.DB
}

type scopeEntity struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Candidate struct {
	ID              int64             `json:"id"`
	FullName        string            `json:"fullName"`
	Email           string            `json:"email"`
	PhoneMasked     string            `json:"phoneMasked"`
	IDNumberMasked  string            `json:"idNumberMasked"`
	EducationLevel  string            `json:"educationLevel"`
	YearsExperience int               `json:"yearsExperience"`
	Status          string            `json:"status"`
	Skills          []string          `json:"skills"`
	Tags            []string          `json:"tags"`
	CustomFields    map[string]string `json:"customFields"`
	Institution     scopeEntity       `json:"institution"`
	Department      scopeEntity       `json:"department"`
	Team            scopeEntity       `json:"team"`
}

type Position struct {
	ID                 int64             `json:"id"`
	Title              string            `json:"title"`
	EducationLevel     string            `json:"educationLevel"`
	MinYearsExperience int               `json:"minYearsExperience"`
	Status             string            `json:"status"`
	RequiredSkills     []string          `json:"requiredSkills"`
	Tags               []string          `json:"tags"`
	CustomFields       map[string]string `json:"customFields"`
	Institution        scopeEntity       `json:"institution"`
	Department         scopeEntity       `json:"department"`
	Team               scopeEntity       `json:"team"`
}

type MergeEvent struct {
	ID                int64  `json:"id"`
	SourceCandidateID int64  `json:"sourceCandidateId"`
	TargetCandidateID int64  `json:"targetCandidateId"`
	SourceName        string `json:"sourceName"`
	TargetName        string `json:"targetName"`
	Reason            string `json:"reason"`
	MergedBy          string `json:"mergedBy"`
	CreatedAt         string `json:"createdAt"`
}

type CandidateInput struct {
	FullName        string            `json:"fullName"`
	Email           string            `json:"email"`
	Phone           string            `json:"phone"`
	IDNumber        string            `json:"idNumber"`
	EducationLevel  string            `json:"educationLevel"`
	YearsExperience int               `json:"yearsExperience"`
	Skills          []string          `json:"skills"`
	Tags            []string          `json:"tags"`
	CustomFields    map[string]string `json:"customFields"`
	InstitutionID   int64             `json:"institutionId"`
	DepartmentID    int64             `json:"departmentId"`
	TeamID          int64             `json:"teamId"`
}

type PositionInput struct {
	Title              string            `json:"title"`
	EducationLevel     string            `json:"educationLevel"`
	MinYearsExperience int               `json:"minYearsExperience"`
	RequiredSkills     []string          `json:"requiredSkills"`
	Tags               []string          `json:"tags"`
	CustomFields       map[string]string `json:"customFields"`
	InstitutionID      int64             `json:"institutionId"`
	DepartmentID       int64             `json:"departmentId"`
	TeamID             int64             `json:"teamId"`
}

type DuplicateCandidate struct {
	ID          int64  `json:"id"`
	FullName    string `json:"fullName"`
	Reason      string `json:"reason"`
	PhoneMasked string `json:"phoneMasked"`
}

type DashboardSummary struct {
	VisibleUsers     int `json:"visibleUsers"`
	Candidates       int `json:"candidates"`
	Positions        int `json:"positions"`
	OpenPositions    int `json:"openPositions"`
	RecruiterInScope int `json:"recruiterInScope"`
}

type MergeInput struct {
	TargetCandidateID int64  `json:"targetCandidateId"`
	Reason            string `json:"reason"`
}

type MatchResult struct {
	Candidate            Candidate   `json:"candidate"`
	Position             Position    `json:"position"`
	Score                int         `json:"score"`
	Reasons              []string    `json:"reasons"`
	SimilarCandidates    []Candidate `json:"similarCandidates"`
	SimilarPositions     []Position  `json:"similarPositions"`
	MatchedSkills        []string    `json:"matchedSkills"`
	MissingSkills        []string    `json:"missingSkills"`
	ExperienceGap        int         `json:"experienceGap"`
	EducationRequirement string      `json:"educationRequirement"`
}

func NewService(database *db.DB) *Service {
	return &Service{db: database}
}

func (s *Service) Seed(ctx context.Context) error {
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	candidates := []struct {
		SeedKey         string
		FullName        string
		Email           string
		Phone           string
		IDNumber        string
		EducationLevel  string
		YearsExperience int
		Skills          []string
		Tags            []string
		CustomFields    map[string]string
		InstitutionID   int64
		DepartmentID    int64
		TeamID          int64
	}{
		{"cand-north-1", "Amelia Carter", "amelia.carter@local", "0712000111", "ID-001122", "Bachelor", 6, []string{"GMP", "Talent Mapping", "Excel"}, []string{"priority", "medical-sales"}, map[string]string{"source": "career fair"}, 1, 1, 1},
		{"cand-north-2", "Jonas Reed", "jonas.reed@local", "0712000222", "ID-001133", "Master", 8, []string{"Pharmacovigilance", "Compliance", "Auditing"}, []string{"compliance"}, map[string]string{"license": "active"}, 1, 2, 3},
		{"cand-south-1", "Priya Shah", "priya.shah@local", "0712000333", "ID-001144", "Bachelor", 4, []string{"Recruiting", "Interviewing", "CRM"}, []string{"south-pipeline"}, map[string]string{"language": "English/Arabic"}, 1, 1, 2},
		{"cand-branch-1", "David Mwangi", "david.mwangi@local", "0712000444", "ID-001155", "Diploma", 5, []string{"Operations", "Case Handling", "Reporting"}, []string{"branch"}, map[string]string{"mobility": "Regional"}, 2, 3, 4},
	}

	for _, candidate := range candidates {
		skillsJSON, _ := json.Marshal(candidate.Skills)
		tagsJSON, _ := json.Marshal(candidate.Tags)
		customJSON, _ := json.Marshal(candidate.CustomFields)

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO candidates (
				seed_key, institution_id, department_id, team_id, full_name, email,
				phone_masked, phone_hash, id_number_masked, id_number_hash,
				education_level, years_experience, skills_json, tags_json, custom_fields_json, status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'active')
			ON DUPLICATE KEY UPDATE
				full_name = VALUES(full_name),
				email = VALUES(email),
				phone_masked = VALUES(phone_masked),
				phone_hash = VALUES(phone_hash),
				id_number_masked = VALUES(id_number_masked),
				id_number_hash = VALUES(id_number_hash),
				education_level = VALUES(education_level),
				years_experience = VALUES(years_experience),
				skills_json = VALUES(skills_json),
				tags_json = VALUES(tags_json),
				custom_fields_json = VALUES(custom_fields_json),
				status = VALUES(status)`,
			candidate.SeedKey,
			candidate.InstitutionID,
			candidate.DepartmentID,
			candidate.TeamID,
			candidate.FullName,
			candidate.Email,
			maskValue(candidate.Phone),
			hashValue(candidate.Phone),
			maskValue(candidate.IDNumber),
			hashValue(candidate.IDNumber),
			candidate.EducationLevel,
			candidate.YearsExperience,
			string(skillsJSON),
			string(tagsJSON),
			string(customJSON),
		); err != nil {
			return err
		}
	}

	positions := []struct {
		SeedKey            string
		Title              string
		EducationLevel     string
		MinYearsExperience int
		RequiredSkills     []string
		Tags               []string
		CustomFields       map[string]string
		InstitutionID      int64
		DepartmentID       int64
		TeamID             int64
		Status             string
	}{
		{"pos-north-1", "Senior Recruitment Specialist", "Bachelor", 5, []string{"Recruiting", "Stakeholder Management", "Excel"}, []string{"hiring", "north"}, map[string]string{"openings": "2"}, 1, 1, 1, "open"},
		{"pos-south-1", "Talent Pipeline Coordinator", "Bachelor", 3, []string{"CRM", "Interview Scheduling", "Reporting"}, []string{"south"}, map[string]string{"priority": "medium"}, 1, 1, 2, "open"},
		{"pos-compliance-1", "Compliance Documentation Lead", "Master", 6, []string{"Compliance", "Auditing", "SOP"}, []string{"compliance"}, map[string]string{"shift": "day"}, 1, 2, 3, "open"},
		{"pos-branch-1", "Branch Operations Specialist", "Diploma", 4, []string{"Operations", "Reporting", "Case Handling"}, []string{"branch"}, map[string]string{"travel": "required"}, 2, 3, 4, "draft"},
	}

	for _, position := range positions {
		requiredSkillsJSON, _ := json.Marshal(position.RequiredSkills)
		tagsJSON, _ := json.Marshal(position.Tags)
		customJSON, _ := json.Marshal(position.CustomFields)

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO positions (
				seed_key, institution_id, department_id, team_id, title,
				education_level, min_years_experience, required_skills_json,
				tags_json, custom_fields_json, status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				title = VALUES(title),
				education_level = VALUES(education_level),
				min_years_experience = VALUES(min_years_experience),
				required_skills_json = VALUES(required_skills_json),
				tags_json = VALUES(tags_json),
				custom_fields_json = VALUES(custom_fields_json),
				status = VALUES(status)`,
			position.SeedKey,
			position.InstitutionID,
			position.DepartmentID,
			position.TeamID,
			position.Title,
			position.EducationLevel,
			position.MinYearsExperience,
			string(requiredSkillsJSON),
			string(tagsJSON),
			string(customJSON),
			position.Status,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *Service) ListCandidates(ctx context.Context, currentUser *auth.SessionUser) ([]Candidate, error) {
	query := `
SELECT
	c.id, c.full_name, c.email, c.phone_masked, c.id_number_masked, c.education_level,
	c.years_experience, c.status, c.skills_json, c.tags_json, c.custom_fields_json,
	i.id, i.name, d.id, d.name, t.id, t.name
FROM candidates c
JOIN institutions i ON i.id = c.institution_id
JOIN departments d ON d.id = c.department_id
JOIN teams t ON t.id = c.team_id
WHERE c.status <> 'merged'`
	query, args := appendScopeFilter(query, currentUser, "c")
	query += " ORDER BY c.full_name"

	rows, err := s.db.SQL.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []Candidate
	for rows.Next() {
		var candidate Candidate
		var skillsJSON, tagsJSON, customJSON string
		if err := rows.Scan(
			&candidate.ID, &candidate.FullName, &candidate.Email, &candidate.PhoneMasked, &candidate.IDNumberMasked,
			&candidate.EducationLevel, &candidate.YearsExperience, &candidate.Status, &skillsJSON, &tagsJSON, &customJSON,
			&candidate.Institution.ID, &candidate.Institution.Name,
			&candidate.Department.ID, &candidate.Department.Name,
			&candidate.Team.ID, &candidate.Team.Name,
		); err != nil {
			return nil, err
		}
		decodeStringSlice(skillsJSON, &candidate.Skills)
		decodeStringSlice(tagsJSON, &candidate.Tags)
		decodeMap(customJSON, &candidate.CustomFields)
		candidates = append(candidates, candidate)
	}

	return candidates, nil
}

func (s *Service) CreateCandidate(ctx context.Context, currentUser *auth.SessionUser, input CandidateInput) (*Candidate, *DuplicateCandidate, error) {
	if !canManageRecruitment(currentUser) {
		return nil, nil, auth.ErrUnauthorized
	}
	if duplicate, err := s.findDuplicateCandidate(ctx, 0, input.InstitutionID, input.Phone, input.IDNumber); err != nil || duplicate != nil {
		return nil, duplicate, errOrDuplicate(err, duplicate)
	}

	skillsJSON, _ := json.Marshal(input.Skills)
	tagsJSON, _ := json.Marshal(input.Tags)
	customJSON, _ := json.Marshal(input.CustomFields)

	result, err := s.db.SQL.ExecContext(
		ctx,
		`INSERT INTO candidates (
			institution_id, department_id, team_id, full_name, email,
			phone_masked, phone_hash, id_number_masked, id_number_hash,
			education_level, years_experience, skills_json, tags_json, custom_fields_json, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'active')`,
		input.InstitutionID, input.DepartmentID, input.TeamID, input.FullName, input.Email,
		maskValue(input.Phone), hashValue(input.Phone), maskValue(input.IDNumber), hashValue(input.IDNumber),
		input.EducationLevel, input.YearsExperience, string(skillsJSON), string(tagsJSON), string(customJSON),
	)
	if err != nil {
		return nil, nil, err
	}
	id, _ := result.LastInsertId()
	candidate, err := s.getCandidateByID(ctx, id)
	return candidate, nil, err
}

func (s *Service) UpdateCandidate(ctx context.Context, currentUser *auth.SessionUser, candidateID int64, input CandidateInput) (*Candidate, *DuplicateCandidate, error) {
	if !canManageRecruitment(currentUser) {
		return nil, nil, auth.ErrUnauthorized
	}
	if duplicate, err := s.findDuplicateCandidate(ctx, candidateID, input.InstitutionID, input.Phone, input.IDNumber); err != nil || duplicate != nil {
		return nil, duplicate, errOrDuplicate(err, duplicate)
	}

	skillsJSON, _ := json.Marshal(input.Skills)
	tagsJSON, _ := json.Marshal(input.Tags)
	customJSON, _ := json.Marshal(input.CustomFields)

	if _, err := s.db.SQL.ExecContext(
		ctx,
		`UPDATE candidates
		 SET institution_id = ?, department_id = ?, team_id = ?, full_name = ?, email = ?,
		     phone_masked = ?, phone_hash = ?, id_number_masked = ?, id_number_hash = ?,
		     education_level = ?, years_experience = ?, skills_json = ?, tags_json = ?, custom_fields_json = ?
		 WHERE id = ?`,
		input.InstitutionID, input.DepartmentID, input.TeamID, input.FullName, input.Email,
		maskValue(input.Phone), hashValue(input.Phone), maskValue(input.IDNumber), hashValue(input.IDNumber),
		input.EducationLevel, input.YearsExperience, string(skillsJSON), string(tagsJSON), string(customJSON),
		candidateID,
	); err != nil {
		return nil, nil, err
	}
	candidate, err := s.getCandidateByID(ctx, candidateID)
	return candidate, nil, err
}

func (s *Service) ListPositions(ctx context.Context, currentUser *auth.SessionUser) ([]Position, error) {
	query := `
SELECT
	p.id, p.title, p.education_level, p.min_years_experience, p.status,
	p.required_skills_json, p.tags_json, p.custom_fields_json,
	i.id, i.name, d.id, d.name, t.id, t.name
FROM positions p
JOIN institutions i ON i.id = p.institution_id
JOIN departments d ON d.id = p.department_id
JOIN teams t ON t.id = p.team_id
WHERE 1 = 1`
	query, args := appendScopeFilter(query, currentUser, "p")
	query += " ORDER BY p.title"

	rows, err := s.db.SQL.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []Position
	for rows.Next() {
		var position Position
		var skillsJSON, tagsJSON, customJSON string
		if err := rows.Scan(
			&position.ID, &position.Title, &position.EducationLevel, &position.MinYearsExperience, &position.Status,
			&skillsJSON, &tagsJSON, &customJSON,
			&position.Institution.ID, &position.Institution.Name,
			&position.Department.ID, &position.Department.Name,
			&position.Team.ID, &position.Team.Name,
		); err != nil {
			return nil, err
		}
		decodeStringSlice(skillsJSON, &position.RequiredSkills)
		decodeStringSlice(tagsJSON, &position.Tags)
		decodeMap(customJSON, &position.CustomFields)
		positions = append(positions, position)
	}
	return positions, nil
}

func (s *Service) CreatePosition(ctx context.Context, currentUser *auth.SessionUser, input PositionInput) (*Position, error) {
	if !canManageRecruitment(currentUser) {
		return nil, auth.ErrUnauthorized
	}
	skillsJSON, _ := json.Marshal(input.RequiredSkills)
	tagsJSON, _ := json.Marshal(input.Tags)
	customJSON, _ := json.Marshal(input.CustomFields)
	result, err := s.db.SQL.ExecContext(
		ctx,
		`INSERT INTO positions (
			institution_id, department_id, team_id, title, education_level,
			min_years_experience, required_skills_json, tags_json, custom_fields_json, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'draft')`,
		input.InstitutionID, input.DepartmentID, input.TeamID, input.Title, input.EducationLevel,
		input.MinYearsExperience, string(skillsJSON), string(tagsJSON), string(customJSON),
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return s.getPositionByID(ctx, id)
}

func (s *Service) UpdatePosition(ctx context.Context, currentUser *auth.SessionUser, positionID int64, input PositionInput) (*Position, error) {
	if !canManageRecruitment(currentUser) {
		return nil, auth.ErrUnauthorized
	}
	skillsJSON, _ := json.Marshal(input.RequiredSkills)
	tagsJSON, _ := json.Marshal(input.Tags)
	customJSON, _ := json.Marshal(input.CustomFields)
	if _, err := s.db.SQL.ExecContext(
		ctx,
		`UPDATE positions
		 SET institution_id = ?, department_id = ?, team_id = ?, title = ?, education_level = ?,
		     min_years_experience = ?, required_skills_json = ?, tags_json = ?, custom_fields_json = ?
		 WHERE id = ?`,
		input.InstitutionID, input.DepartmentID, input.TeamID, input.Title, input.EducationLevel,
		input.MinYearsExperience, string(skillsJSON), string(tagsJSON), string(customJSON), positionID,
	); err != nil {
		return nil, err
	}
	return s.getPositionByID(ctx, positionID)
}

func (s *Service) MergeCandidate(ctx context.Context, currentUser *auth.SessionUser, sourceCandidateID int64, input MergeInput) error {
	if !canManageRecruitment(currentUser) {
		return auth.ErrUnauthorized
	}
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO candidate_merge_events (source_candidate_id, target_candidate_id, merged_by_user_id, reason)
		 VALUES (?, ?, ?, ?)`,
		sourceCandidateID, input.TargetCandidateID, currentUser.ID, input.Reason,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE candidates SET status = 'merged' WHERE id = ?`, sourceCandidateID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) ListMergeEvents(ctx context.Context, currentUser *auth.SessionUser) ([]MergeEvent, error) {
	query := `
SELECT
	m.id, m.source_candidate_id, m.target_candidate_id, source.full_name, target.full_name, m.reason,
	u.display_name, DATE_FORMAT(m.created_at, '%Y-%m-%d %H:%i:%s')
FROM candidate_merge_events m
JOIN candidates source ON source.id = m.source_candidate_id
JOIN candidates target ON target.id = m.target_candidate_id
JOIN users u ON u.id = m.merged_by_user_id
WHERE 1 = 1`
	query, args := appendScopeFilter(query, currentUser, "source")
	query += " ORDER BY m.created_at DESC"

	rows, err := s.db.SQL.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []MergeEvent
	for rows.Next() {
		var event MergeEvent
		if err := rows.Scan(&event.ID, &event.SourceCandidateID, &event.TargetCandidateID, &event.SourceName, &event.TargetName, &event.Reason, &event.MergedBy, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (s *Service) DashboardSummary(ctx context.Context, currentUser *auth.SessionUser) (*DashboardSummary, error) {
	candidates, err := s.countScoped(ctx, currentUser, "candidates", "c")
	if err != nil {
		return nil, err
	}
	positions, err := s.countScoped(ctx, currentUser, "positions", "p")
	if err != nil {
		return nil, err
	}
	openPositions, err := s.countScopedWithCondition(ctx, currentUser, "positions", "p", "p.status = 'open'")
	if err != nil {
		return nil, err
	}
	visibleUsers, err := s.countScopedUsers(ctx, currentUser)
	if err != nil {
		return nil, err
	}
	recruiterCount, err := s.countScopedRecruiters(ctx, currentUser)
	if err != nil {
		return nil, err
	}

	return &DashboardSummary{
		VisibleUsers:     visibleUsers,
		Candidates:       candidates,
		Positions:        positions,
		OpenPositions:    openPositions,
		RecruiterInScope: recruiterCount,
	}, nil
}

func (s *Service) CandidateMatches(ctx context.Context, currentUser *auth.SessionUser, candidateID int64) ([]MatchResult, error) {
	candidate, err := s.getCandidateByID(ctx, candidateID)
	if err != nil {
		return nil, err
	}

	if !s.canAccessScope(currentUser, candidate.Institution.ID, candidate.Department.ID, candidate.Team.ID) {
		return nil, auth.ErrUnauthorized
	}

	positions, err := s.ListPositions(ctx, currentUser)
	if err != nil {
		return nil, err
	}

	var results []MatchResult
	for _, position := range positions {
		score, reasons, matchedSkills, missingSkills, experienceGap := scoreCandidateAgainstPosition(*candidate, position)
		results = append(results, MatchResult{
			Candidate:            *candidate,
			Position:             position,
			Score:                score,
			Reasons:              reasons,
			SimilarCandidates:    s.similarCandidates(ctx, currentUser, *candidate, candidateID, 3),
			SimilarPositions:     s.similarPositions(positions, position, position.ID, 3),
			MatchedSkills:        matchedSkills,
			MissingSkills:        missingSkills,
			ExperienceGap:        experienceGap,
			EducationRequirement: position.EducationLevel,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Position.Title < results[j].Position.Title
		}
		return results[i].Score > results[j].Score
	})

	return results, nil
}

func (s *Service) PositionMatches(ctx context.Context, currentUser *auth.SessionUser, positionID int64) ([]MatchResult, error) {
	position, err := s.getPositionByID(ctx, positionID)
	if err != nil {
		return nil, err
	}

	if !s.canAccessScope(currentUser, position.Institution.ID, position.Department.ID, position.Team.ID) {
		return nil, auth.ErrUnauthorized
	}

	candidates, err := s.ListCandidates(ctx, currentUser)
	if err != nil {
		return nil, err
	}
	positions, err := s.ListPositions(ctx, currentUser)
	if err != nil {
		return nil, err
	}

	var results []MatchResult
	for _, candidate := range candidates {
		score, reasons, matchedSkills, missingSkills, experienceGap := scoreCandidateAgainstPosition(candidate, *position)
		results = append(results, MatchResult{
			Candidate:            candidate,
			Position:             *position,
			Score:                score,
			Reasons:              reasons,
			SimilarCandidates:    s.similarCandidates(ctx, currentUser, candidate, candidate.ID, 3),
			SimilarPositions:     s.similarPositions(positions, *position, positionID, 3),
			MatchedSkills:        matchedSkills,
			MissingSkills:        missingSkills,
			ExperienceGap:        experienceGap,
			EducationRequirement: position.EducationLevel,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Candidate.FullName < results[j].Candidate.FullName
		}
		return results[i].Score > results[j].Score
	})

	return results, nil
}

func (s *Service) findDuplicateCandidate(ctx context.Context, candidateID, institutionID int64, phone, idNumber string) (*DuplicateCandidate, error) {
	var conditions []string
	var args []any
	if normalized := hashValue(phone); normalized != "" {
		conditions = append(conditions, "phone_hash = ?")
		args = append(args, normalized)
	}
	if normalized := hashValue(idNumber); normalized != "" {
		conditions = append(conditions, "id_number_hash = ?")
		args = append(args, normalized)
	}
	if len(conditions) == 0 {
		return nil, nil
	}

	query := fmt.Sprintf(`SELECT id, full_name, phone_masked FROM candidates WHERE institution_id = ? AND status <> 'merged' AND (%s) AND id <> ? LIMIT 1`, strings.Join(conditions, " OR "))
	args = append([]any{institutionID}, args...)
	args = append(args, candidateID)

	var duplicate DuplicateCandidate
	if err := s.db.SQL.QueryRowContext(ctx, query, args...).Scan(&duplicate.ID, &duplicate.FullName, &duplicate.PhoneMasked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	duplicate.Reason = "Same phone number or ID number already exists in this institution."
	return &duplicate, nil
}

func (s *Service) getCandidateByID(ctx context.Context, candidateID int64) (*Candidate, error) {
	row := s.db.SQL.QueryRowContext(
		ctx,
		`SELECT
			c.id, c.full_name, c.email, c.phone_masked, c.id_number_masked, c.education_level,
			c.years_experience, c.status, c.skills_json, c.tags_json, c.custom_fields_json,
			i.id, i.name, d.id, d.name, t.id, t.name
		FROM candidates c
		JOIN institutions i ON i.id = c.institution_id
		JOIN departments d ON d.id = c.department_id
		JOIN teams t ON t.id = c.team_id
		WHERE c.id = ?`,
		candidateID,
	)
	var candidate Candidate
	var skillsJSON, tagsJSON, customJSON string
	if err := row.Scan(
		&candidate.ID, &candidate.FullName, &candidate.Email, &candidate.PhoneMasked, &candidate.IDNumberMasked,
		&candidate.EducationLevel, &candidate.YearsExperience, &candidate.Status, &skillsJSON, &tagsJSON, &customJSON,
		&candidate.Institution.ID, &candidate.Institution.Name,
		&candidate.Department.ID, &candidate.Department.Name,
		&candidate.Team.ID, &candidate.Team.Name,
	); err != nil {
		return nil, err
	}
	decodeStringSlice(skillsJSON, &candidate.Skills)
	decodeStringSlice(tagsJSON, &candidate.Tags)
	decodeMap(customJSON, &candidate.CustomFields)
	return &candidate, nil
}

func (s *Service) getPositionByID(ctx context.Context, positionID int64) (*Position, error) {
	row := s.db.SQL.QueryRowContext(
		ctx,
		`SELECT
			p.id, p.title, p.education_level, p.min_years_experience, p.status,
			p.required_skills_json, p.tags_json, p.custom_fields_json,
			i.id, i.name, d.id, d.name, t.id, t.name
		FROM positions p
		JOIN institutions i ON i.id = p.institution_id
		JOIN departments d ON d.id = p.department_id
		JOIN teams t ON t.id = p.team_id
		WHERE p.id = ?`,
		positionID,
	)
	var position Position
	var skillsJSON, tagsJSON, customJSON string
	if err := row.Scan(
		&position.ID, &position.Title, &position.EducationLevel, &position.MinYearsExperience, &position.Status,
		&skillsJSON, &tagsJSON, &customJSON,
		&position.Institution.ID, &position.Institution.Name,
		&position.Department.ID, &position.Department.Name,
		&position.Team.ID, &position.Team.Name,
	); err != nil {
		return nil, err
	}
	decodeStringSlice(skillsJSON, &position.RequiredSkills)
	decodeStringSlice(tagsJSON, &position.Tags)
	decodeMap(customJSON, &position.CustomFields)
	return &position, nil
}

func (s *Service) countScoped(ctx context.Context, currentUser *auth.SessionUser, table, alias string) (int, error) {
	return s.countScopedWithCondition(ctx, currentUser, table, alias, "1 = 1")
}

func (s *Service) countScopedWithCondition(ctx context.Context, currentUser *auth.SessionUser, table, alias, condition string) (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s %s WHERE %s", table, alias, condition)
	query, args := appendScopeFilter(query, currentUser, alias)
	var count int
	if err := s.db.SQL.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (s *Service) countScopedUsers(ctx context.Context, currentUser *auth.SessionUser) (int, error) {
	query := "SELECT COUNT(*) FROM users u WHERE 1 = 1"
	var args []any
	if !currentUser.HasRole("system_admin") {
		query += `
 AND EXISTS (
   SELECT 1 FROM user_scope_assignments usa
   WHERE usa.user_id = ?
     AND u.institution_id = usa.institution_id
     AND (usa.department_id IS NULL OR u.department_id = usa.department_id)
     AND (usa.team_id IS NULL OR u.team_id = usa.team_id)
 )`
		args = append(args, currentUser.ID)
	}
	var count int
	if err := s.db.SQL.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (s *Service) countScopedRecruiters(ctx context.Context, currentUser *auth.SessionUser) (int, error) {
	query := `
SELECT COUNT(DISTINCT u.id)
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE r.code = 'recruitment_specialist'`
	var args []any
	if !currentUser.HasRole("system_admin") {
		query += `
 AND EXISTS (
   SELECT 1 FROM user_scope_assignments usa
   WHERE usa.user_id = ?
     AND u.institution_id = usa.institution_id
     AND (usa.department_id IS NULL OR u.department_id = usa.department_id)
     AND (usa.team_id IS NULL OR u.team_id = usa.team_id)
 )`
		args = append(args, currentUser.ID)
	}
	var count int
	if err := s.db.SQL.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func appendScopeFilter(query string, currentUser *auth.SessionUser, alias string) (string, []any) {
	if currentUser.HasRole("system_admin") {
		return query, nil
	}
	query += fmt.Sprintf(`
 AND EXISTS (
   SELECT 1 FROM user_scope_assignments usa
   WHERE usa.user_id = ?
     AND %s.institution_id = usa.institution_id
     AND (usa.department_id IS NULL OR %s.department_id = usa.department_id)
     AND (usa.team_id IS NULL OR %s.team_id = usa.team_id)
 )`, alias, alias, alias)
	return query, []any{currentUser.ID}
}

func decodeStringSlice(raw string, target *[]string) {
	if raw == "" {
		*target = []string{}
		return
	}
	_ = json.Unmarshal([]byte(raw), target)
}

func decodeMap(raw string, target *map[string]string) {
	if raw == "" {
		*target = map[string]string{}
		return
	}
	_ = json.Unmarshal([]byte(raw), target)
	if *target == nil {
		*target = map[string]string{}
	}
}

func maskValue(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 4 {
		return value
	}
	return value[:3] + strings.Repeat("*", len(value)-5) + value[len(value)-2:]
}

func hashValue(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(normalized))
	return fmt.Sprintf("%x", sum[:])
}

func canManageRecruitment(currentUser *auth.SessionUser) bool {
	return currentUser.HasPermission("recruitment.view") || currentUser.HasPermission("admin.manage")
}

func errOrDuplicate(err error, duplicate *DuplicateCandidate) error {
	if err != nil {
		return err
	}
	if duplicate != nil {
		return ErrDuplicateCandidate
	}
	return nil
}

func (s *Service) canAccessScope(currentUser *auth.SessionUser, institutionID, departmentID, teamID int64) bool {
	if currentUser.HasRole("system_admin") {
		return true
	}

	for _, assignment := range currentUser.Scopes {
		if assignment.InstitutionID != institutionID {
			continue
		}
		if assignment.DepartmentID != nil && *assignment.DepartmentID != departmentID {
			continue
		}
		if assignment.TeamID != nil && *assignment.TeamID != teamID {
			continue
		}
		return true
	}

	return false
}

func scoreCandidateAgainstPosition(candidate Candidate, position Position) (int, []string, []string, []string, int) {
	matchedSkills, missingSkills := compareSkills(candidate.Skills, position.RequiredSkills)
	skillsScore := 0.0
	if len(position.RequiredSkills) == 0 {
		skillsScore = 50
	} else {
		skillsScore = (float64(len(matchedSkills)) / float64(len(position.RequiredSkills))) * 50
	}

	experienceGap := candidate.YearsExperience - position.MinYearsExperience
	experienceScore := 0.0
	switch {
	case position.MinYearsExperience <= 0:
		experienceScore = 30
	case experienceGap >= 0:
		experienceScore = 30
	default:
		penalty := math.Min(math.Abs(float64(experienceGap))/float64(max(position.MinYearsExperience, 1)), 1)
		experienceScore = 30 * (1 - penalty)
	}

	educationScore := 0.0
	if educationRank(candidate.EducationLevel) >= educationRank(position.EducationLevel) {
		educationScore = 20
	} else if position.EducationLevel == "" {
		educationScore = 20
	} else {
		educationScore = 10
	}

	score := int(math.Round(skillsScore + experienceScore + educationScore))
	reasons := []string{
		fmt.Sprintf("%d of %d required skills matched", len(matchedSkills), len(position.RequiredSkills)),
	}
	if experienceGap >= 0 {
		reasons = append(reasons, fmt.Sprintf("Experience requirement met with %d years", candidate.YearsExperience))
	} else {
		reasons = append(reasons, fmt.Sprintf("Experience is %d years below target", int(math.Abs(float64(experienceGap)))))
	}

	if educationRank(candidate.EducationLevel) >= educationRank(position.EducationLevel) {
		reasons = append(reasons, fmt.Sprintf("Education requirement met at %s level", candidate.EducationLevel))
	} else {
		reasons = append(reasons, fmt.Sprintf("Education target is %s, current level is %s", position.EducationLevel, candidate.EducationLevel))
	}

	if len(missingSkills) > 0 {
		reasons = append(reasons, fmt.Sprintf("Missing skills: %s", strings.Join(missingSkills, ", ")))
	}

	return clamp(score, 0, 100), reasons, matchedSkills, missingSkills, experienceGap
}

func (s *Service) similarCandidates(ctx context.Context, currentUser *auth.SessionUser, base Candidate, excludedID int64, limit int) []Candidate {
	if limit <= 0 {
		return []Candidate{}
	}

	candidates, err := s.ListCandidates(ctx, currentUser)
	if err != nil {
		return []Candidate{}
	}

	type similarity struct {
		candidate Candidate
		score     float64
	}

	var scored []similarity
	for _, candidate := range candidates {
		if candidate.ID == excludedID {
			continue
		}
		scored = append(scored, similarity{
			candidate: candidate,
			score:     profileSimilarity(base.Skills, candidate.Skills, base.EducationLevel, candidate.EducationLevel, base.YearsExperience, candidate.YearsExperience),
		})
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].candidate.FullName < scored[j].candidate.FullName
		}
		return scored[i].score > scored[j].score
	})

	var results []Candidate
	for i := 0; i < len(scored) && i < limit; i++ {
		results = append(results, scored[i].candidate)
	}

	return results
}

func (s *Service) similarPositions(positions []Position, base Position, excludedID int64, limit int) []Position {
	if limit <= 0 {
		return []Position{}
	}

	type similarity struct {
		position Position
		score    float64
	}

	var scored []similarity
	for _, position := range positions {
		if position.ID == excludedID {
			continue
		}
		scored = append(scored, similarity{
			position: position,
			score:    profileSimilarity(base.RequiredSkills, position.RequiredSkills, base.EducationLevel, position.EducationLevel, base.MinYearsExperience, position.MinYearsExperience),
		})
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].position.Title < scored[j].position.Title
		}
		return scored[i].score > scored[j].score
	})

	var results []Position
	for i := 0; i < len(scored) && i < limit; i++ {
		results = append(results, scored[i].position)
	}

	return results
}

func compareSkills(candidateSkills, requiredSkills []string) ([]string, []string) {
	requiredSet := make(map[string]struct{}, len(requiredSkills))
	candidateSet := make(map[string]struct{}, len(candidateSkills))

	for _, skill := range requiredSkills {
		requiredSet[strings.ToLower(strings.TrimSpace(skill))] = struct{}{}
	}
	for _, skill := range candidateSkills {
		candidateSet[strings.ToLower(strings.TrimSpace(skill))] = struct{}{}
	}

	var matched []string
	var missing []string
	for _, skill := range requiredSkills {
		normalized := strings.ToLower(strings.TrimSpace(skill))
		if _, ok := candidateSet[normalized]; ok {
			matched = append(matched, skill)
		} else {
			missing = append(missing, skill)
		}
	}

	return matched, missing
}

func profileSimilarity(skillsA, skillsB []string, educationA, educationB string, experienceA, experienceB int) float64 {
	setA := make(map[string]struct{}, len(skillsA))
	setB := make(map[string]struct{}, len(skillsB))
	for _, skill := range skillsA {
		setA[strings.ToLower(strings.TrimSpace(skill))] = struct{}{}
	}
	for _, skill := range skillsB {
		setB[strings.ToLower(strings.TrimSpace(skill))] = struct{}{}
	}

	union := make(map[string]struct{}, len(setA)+len(setB))
	intersection := 0.0
	for skill := range setA {
		union[skill] = struct{}{}
		if _, ok := setB[skill]; ok {
			intersection++
		}
	}
	for skill := range setB {
		union[skill] = struct{}{}
	}

	skillScore := 0.0
	if len(union) > 0 {
		skillScore = intersection / float64(len(union))
	}

	educationScore := 0.0
	if educationRank(educationA) == educationRank(educationB) {
		educationScore = 1
	} else {
		diff := math.Abs(float64(educationRank(educationA) - educationRank(educationB)))
		educationScore = math.Max(0, 1-(diff/4))
	}

	experienceDiff := math.Abs(float64(experienceA - experienceB))
	experienceScore := math.Max(0, 1-(experienceDiff/10))

	return (skillScore * 0.6) + (educationScore * 0.2) + (experienceScore * 0.2)
}

func educationRank(level string) int {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "doctorate", "phd":
		return 5
	case "master", "masters":
		return 4
	case "bachelor", "bachelors":
		return 3
	case "diploma":
		return 2
	case "certificate":
		return 1
	default:
		return 0
	}
}

func clamp(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
