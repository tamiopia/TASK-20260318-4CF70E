package matching

import (
	"time"
)

// MatchType represents different types of matching algorithms
type MatchType string

const (
	MatchTypeSkillBased      MatchType = "SKILL_BASED"
	MatchTypeExperienceBased MatchType = "EXPERIENCE_BASED"
	MatchTypeQualificationBased MatchType = "QUALIFICATION_BASED"
	MatchTypeLocationBased   MatchType = "LOCATION_BASED"
	MatchTypeSalaryBased     MatchType = "SALARY_BASED"
	MatchTypeCultureBased    MatchType = "CULTURE_BASED"
	MatchTypeAvailabilityBased MatchType = "AVAILABILITY_BASED"
	MatchTypeHybrid         MatchType = "HYBRID"
)

// MatchScore represents the scoring components for a match
type MatchScore struct {
	OverallScore     float64 `json:"overall_score"`     // 0-100
	SkillScore       float64 `json:"skill_score"`       // 0-100
	ExperienceScore  float64 `json:"experience_score"`  // 0-100
	QualificationScore float64 `json:"qualification_score"` // 0-100
	LocationScore    float64 `json:"location_score"`    // 0-100
	SalaryScore      float64 `json:"salary_score"`      // 0-100
	CultureScore     float64 `json:"culture_score"`     // 0-100
	AvailabilityScore float64 `json:"availability_score"` // 0-100
	Confidence       float64 `json:"confidence"`        // 0-1
}

// Match represents a candidate-position match
type Match struct {
	ID            uint64      `json:"id" db:"id"`
	CandidateID    uint64      `json:"candidate_id" db:"candidate_id"`
	PositionID     uint64      `json:"position_id" db:"position_id"`
	MatchType      MatchType   `json:"match_type" db:"match_type"`
	Score          MatchScore  `json:"score" db:"score"`
	Status         string      `json:"status" db:"status"` // PENDING, REVIEWED, SHORTLISTED, REJECTED, HIRED
	MatchFactors   []MatchFactor `json:"match_factors" db:"match_factors"`
	Recommendations []string    `json:"recommendations" db:"recommendations"`
	MatchedBy      uint64      `json:"matched_by" db:"matched_by"`
	MatchedAt      time.Time   `json:"matched_at" db:"matched_at"`
	ExpiresAt      *time.Time  `json:"expires_at" db:"expires_at"`
	InstitutionID uint64      `json:"institution_id" db:"institution_id"`
	CreatedAt      time.Time   `json:"created_at" db:"created_at"`
}

// MatchFactor represents individual matching factors
type MatchFactor struct {
	FactorName     string  `json:"factor_name"`
	FactorWeight   float64 `json:"factor_weight"`   // 0-1
	CandidateValue float64 `json:"candidate_value"`
	PositionValue  float64 `json:"position_value"`
	Score          float64 `json:"score"`           // 0-100
	Importance     string  `json:"importance"`      // LOW, MEDIUM, HIGH, CRITICAL
}

// CandidateProfile represents a candidate's profile for matching
type CandidateProfile struct {
	ID              uint64    `json:"id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Phone           string    `json:"phone"`
	Location        string    `json:"location"`
	Experience      []Experience `json:"experience"`
	Skills          []Skill   `json:"skills"`
	Qualifications  []Qualification `json:"qualifications"`
	Preferences     CandidatePreferences `json:"preferences"`
	Availability    Availability `json:"availability"`
	SalaryExpectation SalaryRange `json:"salary_expectation"`
	CultureFit      CultureProfile `json:"culture_fit"`
	LastUpdated     time.Time `json:"last_updated"`
}

// PositionProfile represents a position's requirements for matching
type PositionProfile struct {
	ID              uint64    `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Department      string    `json:"department"`
	Location        string    `json:"location"`
	Requirements    []Requirement `json:"requirements"`
	PreferredSkills []Skill   `json:"preferred_skills"`
	Qualifications  []Qualification `json:"qualifications"`
	Offer           PositionOffer `json:"offer"`
	CultureFit      CultureProfile `json:"culture_fit"`
	Deadline        *time.Time `json:"deadline"`
	Priority        string    `json:"priority"` // LOW, MEDIUM, HIGH, URGENT
	CreatedAt       time.Time `json:"created_at"`
}

// Experience represents work experience
type Experience struct {
	Company         string    `json:"company"`
	Position        string    `json:"position"`
	Duration        int       `json:"duration"` // in months
	Description     string    `json:"description"`
	StartDate       time.Time `json:"start_date"`
	EndDate         *time.Time `json:"end_date"`
	Industry        string    `json:"industry"`
	Level           string    `json:"level"` // JUNIOR, MID, SENIOR, LEAD
}

// Skill represents a skill with proficiency
type Skill struct {
	Name         string  `json:"name"`
	Category     string  `json:"category"` // TECHNICAL, SOFT, DOMAIN, CERTIFICATION
	Proficiency  float64 `json:"proficiency"` // 0-5
	Years        int     `json:"years"`
	LastUsed     *time.Time `json:"last_used"`
	Certified    bool    `json:"certified"`
}

// Qualification represents educational or professional qualifications
type Qualification {
	Type         string    `json:"type"` // DEGREE, CERTIFICATE, LICENSE, TRAINING
	Name         string    `json:"name"`
	Institution  string    `json:"institution"`
	Level        string    `json:"level"` // BACHELOR, MASTER, PHD, ASSOCIATE, DIPLOMA
	Field        string    `json:"field"`
	StartDate    time.Time `json:"start_date"`
	EndDate      *time.Time `json:"end_date"`
	GPA          *float64  `json:"gpa"`
	IsVerified   bool      `json:"is_verified"`
}

// Requirement represents position requirements
type Requirement struct {
	Type         string  `json:"type"` // SKILL, EXPERIENCE, QUALIFICATION, PREFERENCE
	Name         string  `json:"name"`
	Level        string  `json:"level"` // REQUIRED, PREFERRED, BONUS
	Proficiency  float64 `json:"proficiency"` // 0-5
	Years        int     `json:"years"`
	Description  string  `json:"description"`
	Weight       float64 `json:"weight"` // 0-1
}

// CandidatePreferences represents candidate preferences
type CandidatePreferences struct {
	WorkTypes      []string `json:"work_types"`      // REMOTE, HYBRID, ONSITE
	WorkHours      []string `json:"work_hours"`      // FULL_TIME, PART_TIME, FLEXIBLE
	Industries     []string `json:"industries"`
	Locations      []string `json:"locations"`
	CompanySizes   []string `json:"company_sizes"`   // STARTUP, SMALL, MEDIUM, LARGE, ENTERPRISE
	CultureValues  []string `json:"culture_values"`
	CareerGoals    []string `json:"career_goals"`
	MinSalary      float64  `json:"min_salary"`
	MaxSalary      float64  `json:"max_salary"`
}

// Availability represents candidate availability
type Availability struct {
	AvailableFrom    time.Time `json:"available_from"`
	AvailableUntil   *time.Time `json:"available_until"`
	WorkTypes        []string  `json:"work_types"`
	WorkHours        []string  `json:"work_hours"`
	NoticePeriod     int       `json:"notice_period"` // in days
	WillingToRelocate bool     `json:"willing_to_relocate"`
}

// SalaryRange represents salary expectations/offers
type SalaryRange struct {
	Min        float64  `json:"min"`
	Max        float64  `json:"max"`
	Currency   string   `json:"currency"`
	Period     string   `json:"period"` // HOURLY, MONTHLY, YEARLY
	Includes   []string `json:"includes"` // BENEFITS, BONUS, EQUITY
}

// PositionOffer represents what the position offers
type PositionOffer struct {
	Salary      SalaryRange `json:"salary"`
	Benefits    []string    `json:"benefits"`
	Bonus       *float64    `json:"bonus"`
	Equity      *float64    `json:"equity"`
	Perks       []string    `json:"perks"`
	Growth      []string    `json:"growth"`
}

// CultureProfile represents cultural fit profile
type CultureProfile struct {
	WorkLifeBalance    float64 `json:"work_life_balance"`    // 0-5
	Innovation         float64 `json:"innovation"`           // 0-5
	Collaboration      float64 `json:"collaboration"`        // 0-5
	LeadershipStyle    string  `json:"leadership_style"`     // AUTOCRATIC, DEMOCRATIC, TRANSFORMATIONAL
	CommunicationStyle string  `json:"communication_style"`  // DIRECT, INDIRECT, FORMAL, INFORMAL
	DecisionMaking     string  `json:"decision_making"`      // DATA_DRIVEN, INTUITION_BASED, COLLABORATIVE
	Values             []string `json:"values"`
}

// MatchingConfig represents configuration for matching algorithms
type MatchingConfig struct {
	AlgorithmWeights map[MatchType]float64 `json:"algorithm_weights"`
	SkillWeight      float64               `json:"skill_weight"`
	ExperienceWeight float64               `json:"experience_weight"`
	QualificationWeight float64            `json:"qualification_weight"`
	LocationWeight   float64               `json:"location_weight"`
	SalaryWeight      float64               `json:"salary_weight"`
	CultureWeight     float64               `json:"culture_weight"`
	AvailabilityWeight float64             `json:"availability_weight"`
	MinMatchScore    float64               `json:"min_match_score"`
	MaxMatchesPerPosition int              `json:"max_matches_per_position"`
	EnableMachineLearning bool            `json:"enable_machine_learning"`
}
