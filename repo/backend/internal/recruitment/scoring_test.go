package recruitment

import (
	"strings"
	"testing"
)

func TestScoreCandidateAgainstPosition_WeightingAndReasons(t *testing.T) {
	candidate := Candidate{
		FullName:        "Jane Candidate",
		EducationLevel:  "Master",
		YearsExperience: 8,
		Skills:          []string{"Go", "Compliance", "SQL"},
	}
	position := Position{
		Title:              "Compliance Engineer",
		EducationLevel:     "Bachelor",
		MinYearsExperience: 6,
		RequiredSkills:     []string{"Go", "Compliance", "Docker", "SQL"},
	}

	score, reasons, matched, missing, gap := scoreCandidateAgainstPosition(candidate, position)

	if score != 88 {
		t.Fatalf("expected score 88, got %d", score)
	}
	if gap != 2 {
		t.Fatalf("expected experience gap 2, got %d", gap)
	}
	if len(matched) != 3 {
		t.Fatalf("expected 3 matched skills, got %d", len(matched))
	}
	if len(missing) != 1 || missing[0] != "Docker" {
		t.Fatalf("expected missing skill Docker, got %#v", missing)
	}
	if len(reasons) == 0 || !strings.Contains(strings.ToLower(strings.Join(reasons, " ")), "missing skills") {
		t.Fatalf("expected reasons to include missing skills explanation, got %#v", reasons)
	}
}

func TestCompareSkills_IsCaseInsensitive(t *testing.T) {
	matched, missing := compareSkills(
		[]string{"Go", "sql", "Vue"},
		[]string{"go", "SQL", "Docker"},
	)

	if len(matched) != 2 {
		t.Fatalf("expected 2 matched skills, got %d (%#v)", len(matched), matched)
	}
	if len(missing) != 1 || strings.ToLower(missing[0]) != "docker" {
		t.Fatalf("expected Docker to be missing, got %#v", missing)
	}
}

func TestClamp_RespectsBounds(t *testing.T) {
	if got := clamp(120, 0, 100); got != 100 {
		t.Fatalf("expected upper bound 100, got %d", got)
	}
	if got := clamp(-5, 0, 100); got != 0 {
		t.Fatalf("expected lower bound 0, got %d", got)
	}
	if got := clamp(42, 0, 100); got != 42 {
		t.Fatalf("expected unchanged value 42, got %d", got)
	}
}

func TestScoreCandidateAgainstPosition_CoversAdditionalBranches(t *testing.T) {
	tests := []struct {
		name          string
		candidate     Candidate
		position      Position
		wantScoreMin  int
		wantScoreMax  int
		wantGap       int
		wantReasonSub string
	}{
		{
			name: "no required skills and no min experience",
			candidate: Candidate{
				EducationLevel:  "Bachelor",
				YearsExperience: 0,
				Skills:          []string{},
			},
			position: Position{
				EducationLevel:     "",
				MinYearsExperience: 0,
				RequiredSkills:     []string{},
			},
			wantScoreMin:  95,
			wantScoreMax:  100,
			wantGap:       0,
			wantReasonSub: "0 of 0 required skills",
		},
		{
			name: "underqualified education and experience penalty",
			candidate: Candidate{
				EducationLevel:  "Certificate",
				YearsExperience: 1,
				Skills:          []string{"Go"},
			},
			position: Position{
				EducationLevel:     "Master",
				MinYearsExperience: 5,
				RequiredSkills:     []string{"Go", "SQL"},
			},
			wantScoreMin:  30,
			wantScoreMax:  60,
			wantGap:       -4,
			wantReasonSub: "education target is master",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			score, reasons, _, _, gap := scoreCandidateAgainstPosition(tc.candidate, tc.position)
			if score < tc.wantScoreMin || score > tc.wantScoreMax {
				t.Fatalf("score out of expected range [%d,%d], got %d", tc.wantScoreMin, tc.wantScoreMax, score)
			}
			if gap != tc.wantGap {
				t.Fatalf("expected gap %d, got %d", tc.wantGap, gap)
			}

			reasonsText := strings.ToLower(strings.Join(reasons, " "))
			if !strings.Contains(reasonsText, strings.ToLower(tc.wantReasonSub)) {
				t.Fatalf("expected reasons to include %q, got %#v", tc.wantReasonSub, reasons)
			}
		})
	}
}

func TestProfileSimilarity_AndEducationRank(t *testing.T) {
	if got := profileSimilarity([]string{"Go", "SQL"}, []string{"Go", "SQL"}, "Bachelor", "Bachelor", 5, 5); got < 0.99 {
		t.Fatalf("expected near-perfect similarity, got %f", got)
	}
	if got := profileSimilarity([]string{}, []string{}, "Certificate", "Doctorate", 0, 12); got >= 0.6 {
		t.Fatalf("expected low similarity for distant profiles, got %f", got)
	}

	ranks := map[string]int{
		"doctorate":   5,
		"master":      4,
		"bachelor":    3,
		"diploma":     2,
		"certificate": 1,
		"unknown":     0,
	}
	for input, want := range ranks {
		if got := educationRank(input); got != want {
			t.Fatalf("educationRank(%q): want %d, got %d", input, want, got)
		}
	}
}

func TestMaskHashAndMaxHelpers(t *testing.T) {
	if got := maskValue("123456789"); got != "123****89" {
		t.Fatalf("unexpected masked value: %q", got)
	}
	if got := maskValue("1234"); got != "1234" {
		t.Fatalf("short value should not mask: %q", got)
	}

	hashA := hashValue(" Value ")
	hashB := hashValue("value")
	if hashA == "" || hashA != hashB {
		t.Fatalf("expected normalized stable hash equality, got %q vs %q", hashA, hashB)
	}
	if hashValue("") != "" {
		t.Fatal("expected empty input hash to be empty string")
	}

	if got := max(8, 3); got != 8 {
		t.Fatalf("expected max(8,3)=8, got %d", got)
	}
	if got := max(2, 9); got != 9 {
		t.Fatalf("expected max(2,9)=9, got %d", got)
	}
}
