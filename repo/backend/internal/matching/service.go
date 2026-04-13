package matching

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

type Service struct {
	candidateRepo CandidateRepository
	positionRepo  PositionRepository
	matchRepo     MatchRepository
	config        MatchingConfig
}

type CandidateRepository interface {
	GetCandidateProfile(ctx context.Context, candidateID uint64) (*CandidateProfile, error)
	GetCandidatesBySkills(ctx context.Context, skills []string) ([]*CandidateProfile, error)
}

type PositionRepository interface {
	GetPositionProfile(ctx context.Context, positionID uint64) (*PositionProfile, error)
	GetOpenPositions(ctx context.Context) ([]*PositionProfile, error)
}

type MatchRepository interface {
	CreateMatch(ctx context.Context, match *Match) error
	GetMatches(ctx context.Context, candidateID, positionID uint64) ([]*Match, error)
	UpdateMatchStatus(ctx context.Context, matchID uint64, status string) error
}

func NewService(candidateRepo CandidateRepository, positionRepo PositionRepository, matchRepo MatchRepository, config MatchingConfig) *Service {
	return &Service{
		candidateRepo: candidateRepo,
		positionRepo:  positionRepo,
		matchRepo:     matchRepo,
		config:        config,
	}
}

// FindMatches finds matching candidates for a position
func (s *Service) FindMatches(ctx context.Context, positionID uint64, limit int) ([]*Match, error) {
	position, err := s.positionRepo.GetPositionProfile(ctx, positionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get position: %w", err)
	}

	// Get candidates with relevant skills
	candidates, err := s.getCandidatePool(ctx, position)
	if err != nil {
		return nil, fmt.Errorf("failed to get candidate pool: %w", err)
	}

	var matches []*Match
	for _, candidate := range candidates {
		match, err := s.calculateMatch(ctx, candidate, position)
		if err != nil {
			continue // Skip candidate on error
		}

		// Only include matches above minimum score
		if match.Score.OverallScore >= s.config.MinMatchScore {
			matches = append(matches, match)
		}
	}

	// Sort by overall score (highest first)
	s.sortMatchesByScore(matches)

	// Limit results
	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}

	// Save matches to database
	for _, match := range matches {
		if err := s.matchRepo.CreateMatch(ctx, match); err != nil {
			// Log error but continue
			continue
		}
	}

	return matches, nil
}

// FindPositions finds matching positions for a candidate
func (s *Service) FindPositions(ctx context.Context, candidateID uint64, limit int) ([]*Match, error) {
	candidate, err := s.candidateRepo.GetCandidateProfile(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get candidate: %w", err)
	}

	positions, err := s.positionRepo.GetOpenPositions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get positions: %w", err)
	}

	var matches []*Match
	for _, position := range positions {
		match, err := s.calculateMatch(ctx, candidate, position)
		if err != nil {
			continue // Skip position on error
		}

		// Only include matches above minimum score
		if match.Score.OverallScore >= s.config.MinMatchScore {
			matches = append(matches, match)
		}
	}

	// Sort by overall score (highest first)
	s.sortMatchesByScore(matches)

	// Limit results
	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}

	return matches, nil
}

// calculateMatch calculates match score between candidate and position
func (s *Service) calculateMatch(ctx context.Context, candidate *CandidateProfile, position *PositionProfile) (*Match, error) {
	match := &Match{
		CandidateID:   candidate.ID,
		PositionID:    position.ID,
		MatchType:     MatchTypeHybrid,
		Status:        "PENDING",
		MatchedBy:     1, // System user
		MatchedAt:     time.Now(),
		InstitutionID: 1, // Default institution
		CreatedAt:     time.Now(),
	}

	// Calculate individual scores
	skillScore := s.calculateSkillScore(candidate, position)
	experienceScore := s.calculateExperienceScore(candidate, position)
	qualificationScore := s.calculateQualificationScore(candidate, position)
	locationScore := s.calculateLocationScore(candidate, position)
	salaryScore := s.calculateSalaryScore(candidate, position)
	cultureScore := s.calculateCultureScore(candidate, position)
	availabilityScore := s.calculateAvailabilityScore(candidate, position)

	// Calculate weighted overall score
	overallScore := (skillScore * s.config.SkillWeight +
		experienceScore * s.config.ExperienceWeight +
		qualificationScore * s.config.QualificationWeight +
		locationScore * s.config.LocationWeight +
		salaryScore * s.config.SalaryWeight +
		cultureScore * s.config.CultureWeight +
		availabilityScore * s.config.AvailabilityWeight)

	// Set match scores
	match.Score = MatchScore{
		OverallScore:       overallScore,
		SkillScore:         skillScore,
		ExperienceScore:    experienceScore,
		QualificationScore: qualificationScore,
		LocationScore:      locationScore,
		SalaryScore:        salaryScore,
		CultureScore:       cultureScore,
		AvailabilityScore:  availabilityScore,
		Confidence:         s.calculateConfidence(match),
	}

	// Generate match factors and recommendations
	match.MatchFactors = s.generateMatchFactors(candidate, position, match.Score)
	match.Recommendations = s.generateRecommendations(candidate, position, match.Score)

	return match, nil
}

// calculateSkillScore calculates skill matching score
func (s *Service) calculateSkillScore(candidate *CandidateProfile, position *PositionProfile) float64 {
	if len(position.Requirements) == 0 && len(position.PreferredSkills) == 0 {
		return 50.0 // Neutral score if no requirements
	}

	var totalScore float64
	var totalWeight float64

	// Check required skills
	for _, req := range position.Requirements {
		if req.Type == "SKILL" {
			candidateSkill := s.findSkill(candidate.Skills, req.Name)
			if candidateSkill != nil {
				// Calculate skill match based on proficiency and years
				proficiencyMatch := math.Min(candidateSkill.Proficiency/req.Proficiency, 1.0)
				yearsMatch := math.Min(float64(candidateSkill.Years)/float64(req.Years), 1.0)
				skillMatch := (proficiencyMatch*0.6 + yearsMatch*0.4) * 100

				weight := req.Weight
				if weight == 0 {
					weight = 1.0
				}

				totalScore += skillMatch * weight
				totalWeight += weight
			} else {
				// Missing required skill
				weight := req.Weight
				if weight == 0 {
					weight = 1.0
				}
				totalWeight += weight
			}
		}
	}

	// Check preferred skills
	for _, prefSkill := range position.PreferredSkills {
		candidateSkill := s.findSkill(candidate.Skills, prefSkill.Name)
		if candidateSkill != nil {
			proficiencyMatch := math.Min(candidateSkill.Proficiency/prefSkill.Proficiency, 1.0)
			skillMatch := proficiencyMatch * 100

			totalScore += skillMatch * 0.5 // Preferred skills have lower weight
			totalWeight += 0.5
		}
	}

	if totalWeight == 0 {
		return 50.0
	}

	return totalScore / totalWeight
}

// calculateExperienceScore calculates experience matching score
func (s *Service) calculateExperienceScore(candidate *CandidateProfile, position *PositionProfile) float64 {
	var totalScore float64
	var count int

	// Check experience requirements
	for _, req := range position.Requirements {
		if req.Type == "EXPERIENCE" {
			candidateExp := s.findExperience(candidate.Experience, req.Name)
			if candidateExp != nil {
				// Match based on duration and level
				durationMatch := math.Min(float64(candidateExp.Duration)/float64(req.Years*12), 1.0) // Convert years to months
				levelMatch := s.levelMatch(candidateExp.Level, req.Description)
				expMatch := (durationMatch*0.6 + levelMatch*0.4) * 100

				totalScore += expMatch
				count++
			}
		}
	}

	if count == 0 {
		return 50.0 // Neutral score if no experience requirements
	}

	return totalScore / float64(count)
}

// calculateQualificationScore calculates qualification matching score
func (s *Service) calculateQualificationScore(candidate *CandidateProfile, position *PositionProfile) float64 {
	var totalScore float64
	var count int

	for _, reqQual := range position.Qualifications {
		candidateQual := s.findQualification(candidate.Qualifications, reqQual.Name, reqQual.Type)
		if candidateQual != nil {
			// Check level match
			levelMatch := s.qualificationLevelMatch(candidateQual.Level, reqQual.Level)
			fieldMatch := s.fieldMatch(candidateQual.Field, reqQual.Field)
			qualMatch := (levelMatch*0.6 + fieldMatch*0.4) * 100

			totalScore += qualMatch
			count++
		}
	}

	if count == 0 {
		return 50.0 // Neutral score if no qualification requirements
	}

	return totalScore / float64(count)
}

// calculateLocationScore calculates location matching score
func (s *Service) calculateLocationScore(candidate *CandidateProfile, position *PositionProfile) float64 {
	// Exact location match
	if strings.EqualFold(candidate.Location, position.Location) {
		return 100.0
	}

	// Check if location is in candidate's preferred locations
	for _, prefLoc := range candidate.Preferences.Locations {
		if strings.EqualFold(prefLoc, position.Location) {
			return 90.0
		}
	}

	// Check if candidate is willing to relocate
	if candidate.Availability.WillingToRelocate {
		return 70.0
	}

	// Check for nearby locations (simplified)
	if s.isNearbyLocation(candidate.Location, position.Location) {
		return 60.0
	}

	return 20.0 // Poor location match
}

// calculateSalaryScore calculates salary matching score
func (s *Service) calculateSalaryScore(candidate *CandidateProfile, position *PositionProfile) float64 {
	candidateMin := candidate.Preferences.MinSalary
	candidateMax := candidate.Preferences.MaxSalary
	positionMin := position.Offer.Salary.Min
	positionMax := position.Offer.Salary.Max

	// If ranges overlap significantly
	if candidateMin <= positionMax && candidateMax >= positionMin {
		// Calculate overlap percentage
		overlapStart := math.Max(candidateMin, positionMin)
		overlapEnd := math.Min(candidateMax, positionMax)
		overlap := overlapEnd - overlapStart

		candidateRange := candidateMax - candidateMin
		if candidateRange > 0 {
			return math.Min((overlap/candidateRange)*100, 100.0)
		}
	}

	// If position offer is above candidate's minimum
	if positionMin >= candidateMin {
		return 80.0
	}

	// If position offer is close to candidate's minimum
	if positionMin >= candidateMin*0.9 {
		return 60.0
	}

	return 30.0 // Poor salary match
}

// calculateCultureScore calculates culture matching score
func (s *Service) calculateCultureScore(candidate *CandidateProfile, position *PositionProfile) float64 {
	candidateCulture := candidate.CultureFit
	positionCulture := position.CultureFit

	// Compare cultural dimensions
	workLifeBalanceDiff := math.Abs(candidateCulture.WorkLifeBalance - positionCulture.WorkLifeBalance)
	innovationDiff := math.Abs(candidateCulture.Innovation - positionCulture.Innovation)
	collaborationDiff := math.Abs(candidateCulture.Collaboration - positionCulture.Collaboration)

	// Calculate similarity score (lower difference = higher score)
	workLifeScore := math.Max(0, 100-workLifeBalanceDiff*20)
	innovationScore := math.Max(0, 100-innovationDiff*20)
	collaborationScore := math.Max(0, 100-collaborationDiff*20)

	// Check values alignment
	valuesScore := s.calculateValuesAlignment(candidate.Preferences.CultureValues, positionCulture.Values)

	// Weighted average
	return (workLifeScore*0.3 + innovationScore*0.2 + collaborationScore*0.3 + valuesScore*0.2)
}

// calculateAvailabilityScore calculates availability matching score
func (s *Service) calculateAvailabilityScore(candidate *CandidateProfile, position *PositionProfile) float64 {
	now := time.Now()

	// Check if candidate is available
	if candidate.Availability.AvailableFrom.After(now) {
		// Candidate not available yet
		daysUntilAvailable := candidate.Availability.AvailableFrom.Sub(now).Hours() / 24
		if daysUntilAvailable > 30 {
			return 20.0 // Not available for a long time
		}
		return 60.0 - daysUntilAvailable // Penalty for waiting time
	}

	// Check work type compatibility
	workTypeScore := s.calculateWorkTypeCompatibility(candidate.Availability.WorkTypes, position.Requirements)
	workHoursScore := s.calculateWorkHoursCompatibility(candidate.Availability.WorkHours, position.Requirements)

	return (workTypeScore + workHoursScore) / 2
}

// Helper functions
func (s *Service) findSkill(skills []Skill, skillName string) *Skill {
	for _, skill := range skills {
		if strings.EqualFold(skill.Name, skillName) {
			return &skill
		}
	}
	return nil
}

func (s *Service) findExperience(experience []Experience, positionName string) *Experience {
	for _, exp := range experience {
		if strings.Contains(strings.ToLower(exp.Position), strings.ToLower(positionName)) {
			return &exp
		}
	}
	return nil
}

func (s *Service) findQualification(quals []Qualification, name, qualType string) *Qualification {
	for _, qual := range quals {
		if strings.EqualFold(qual.Name, name) && strings.EqualFold(qual.Type, qualType) {
			return &qual
		}
	}
	return nil
}

func (s *Service) levelMatch(candidateLevel, requiredLevel string) float64 {
	levels := map[string]int{
		"JUNIOR": 1, "MID": 2, "SENIOR": 3, "LEAD": 4,
		"ENTRY": 1, "INTERMEDIATE": 2, "ADVANCED": 3,
	}

	candidateLevelVal, candidateExists := levels[strings.ToUpper(candidateLevel)]
	requiredLevelVal, requiredExists := levels[strings.ToUpper(requiredLevel)]

	if !candidateExists || !requiredExists {
		return 0.5
	}

	if candidateLevelVal >= requiredLevelVal {
		return 1.0
	}

	return float64(candidateLevelVal) / float64(requiredLevelVal)
}

func (s *Service) qualificationLevelMatch(candidateLevel, requiredLevel string) float64 {
	levels := map[string]int{
		"ASSOCIATE": 1, "BACHELOR": 2, "MASTER": 3, "PHD": 4,
		"DIPLOMA": 1, "CERTIFICATE": 2, "LICENSE": 3,
	}

	candidateLevelVal, candidateExists := levels[strings.ToUpper(candidateLevel)]
	requiredLevelVal, requiredExists := levels[strings.ToUpper(requiredLevel)]

	if !candidateExists || !requiredExists {
		return 0.5
	}

	if candidateLevelVal >= requiredLevelVal {
		return 1.0
	}

	return float64(candidateLevelVal) / float64(requiredLevelVal)
}

func (s *Service) fieldMatch(candidateField, requiredField string) float64 {
	if strings.EqualFold(candidateField, requiredField) {
		return 1.0
	}

	// Check for related fields
	relatedFields := map[string][]string{
		"COMPUTER SCIENCE": {"SOFTWARE ENGINEERING", "INFORMATION TECHNOLOGY", "COMPUTER ENGINEERING"},
		"BUSINESS": {"MANAGEMENT", "FINANCE", "MARKETING", "ADMINISTRATION"},
		"HEALTHCARE": {"MEDICINE", "NURSING", "PHARMACY", "HEALTH SCIENCES"},
	}

	for required, related := range relatedFields {
		if strings.EqualFold(requiredField, required) {
			for _, relatedField := range related {
				if strings.EqualFold(candidateField, relatedField) {
					return 0.8
				}
			}
		}
	}

	return 0.3
}

func (s *Service) isNearbyLocation(candidateLoc, positionLoc string) bool {
	// Simplified location proximity check
	// In a real implementation, this would use geolocation APIs
	return false
}

func (s *Service) calculateValuesAlignment(candidateValues, positionValues []string) float64 {
	if len(candidateValues) == 0 || len(positionValues) == 0 {
		return 50.0
	}

	var matches int
	for _, posVal := range positionValues {
		for _, candVal := range candidateValues {
			if strings.EqualFold(candVal, posVal) {
				matches++
				break
			}
		}
	}

	return (float64(matches) / float64(len(positionValues))) * 100
}

func (s *Service) calculateWorkTypeCompatibility(candidateWorkTypes []string, requirements []Requirement) float64 {
	// Simplified implementation
	return 80.0
}

func (s *Service) calculateWorkHoursCompatibility(candidateWorkHours []string, requirements []Requirement) float64 {
	// Simplified implementation
	return 80.0
}

func (s *Service) calculateConfidence(match *Match) float64 {
	// Calculate confidence based on data completeness and score consistency
	dataCompleteness := 0.8 // Simplified
	scoreConsistency := 1.0 - math.Abs(match.Score.SkillScore-match.Score.ExperienceScore)/100
	
	return (dataCompleteness + scoreConsistency) / 2
}

func (s *Service) generateMatchFactors(candidate *CandidateProfile, position *PositionProfile, score MatchScore) []MatchFactor {
	factors := []MatchFactor{
		{
			FactorName:     "Skills",
			FactorWeight:   s.config.SkillWeight,
			CandidateValue: score.SkillScore,
			PositionValue:  100.0, // Ideal score
			Score:          score.SkillScore,
			Importance:     "HIGH",
		},
		{
			FactorName:     "Experience",
			FactorWeight:   s.config.ExperienceWeight,
			CandidateValue: score.ExperienceScore,
			PositionValue:  100.0,
			Score:          score.ExperienceScore,
			Importance:     "HIGH",
		},
		{
			FactorName:     "Qualifications",
			FactorWeight:   s.config.QualificationWeight,
			CandidateValue: score.QualificationScore,
			PositionValue:  100.0,
			Score:          score.QualificationScore,
			Importance:     "MEDIUM",
		},
		{
			FactorName:     "Location",
			FactorWeight:   s.config.LocationWeight,
			CandidateValue: score.LocationScore,
			PositionValue:  100.0,
			Score:          score.LocationScore,
			Importance:     "MEDIUM",
		},
		{
			FactorName:     "Salary",
			FactorWeight:   s.config.SalaryWeight,
			CandidateValue: score.SalaryScore,
			PositionValue:  100.0,
			Score:          score.SalaryScore,
			Importance:     "MEDIUM",
		},
		{
			FactorName:     "Culture",
			FactorWeight:   s.config.CultureWeight,
			CandidateValue: score.CultureScore,
			PositionValue:  100.0,
			Score:          score.CultureScore,
			Importance:     "LOW",
		},
		{
			FactorName:     "Availability",
			FactorWeight:   s.config.AvailabilityWeight,
			CandidateValue: score.AvailabilityScore,
			PositionValue:  100.0,
			Score:          score.AvailabilityScore,
			Importance:     "MEDIUM",
		},
	}

	return factors
}

func (s *Service) generateRecommendations(candidate *CandidateProfile, position *PositionProfile, score MatchScore) []string {
	var recommendations []string

	// Generate recommendations based on scores
	if score.SkillScore < 70 {
		recommendations = append(recommendations, "Consider additional training or certification for required skills")
	}

	if score.ExperienceScore < 70 {
		recommendations = append(recommendations, "Candidate may need mentorship or gradual responsibility increase")
	}

	if score.LocationScore < 60 {
		if candidate.Availability.WillingToRelocate {
			recommendations = append(recommendations, "Discuss relocation package and support")
		} else {
			recommendations = append(recommendations, "Consider remote work options if available")
		}
	}

	if score.SalaryScore < 60 {
		recommendations = append(recommendations, "Review compensation package and consider negotiation")
	}

	if score.CultureScore < 70 {
		recommendations = append(recommendations, "Conduct cultural fit interview to assess alignment")
	}

	if score.OverallScore > 85 {
		recommendations = append(recommendations, "Strong match - consider fast-tracking to interview stage")
	}

	return recommendations
}

func (s *Service) getCandidatePool(ctx context.Context, position *PositionProfile) ([]*CandidateProfile, error) {
	// Extract required skills from position
	var requiredSkills []string
	for _, req := range position.Requirements {
		if req.Type == "SKILL" {
			requiredSkills = append(requiredSkills, req.Name)
		}
	}

	// Add preferred skills
	for _, skill := range position.PreferredSkills {
		requiredSkills = append(requiredSkills, skill.Name)
	}

	// Get candidates with relevant skills
	if len(requiredSkills) > 0 {
		return s.candidateRepo.GetCandidatesBySkills(ctx, requiredSkills)
	}

	// If no specific skills required, return empty pool (would need different strategy)
	return []*CandidateProfile{}, nil
}

func (s *Service) sortMatchesByScore(matches []*Match) {
	// Sort by overall score (highest first)
	for i := 0; i < len(matches)-1; i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[i].Score.OverallScore < matches[j].Score.OverallScore {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}
}
