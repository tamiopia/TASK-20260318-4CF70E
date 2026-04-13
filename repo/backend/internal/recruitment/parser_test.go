package recruitment

import "testing"

func TestExtractData_ParsesEmailPhoneAndSkills(t *testing.T) {
	text := `
Jane Doe
Email: jane.doe@example.com
Phone: +1 (202) 555-0147
Experience with Go, Docker, SQL and compliance workflows.
`

	parsed := extractData(text, "Jane Doe Resume.pdf")

	if parsed.Email != "jane.doe@example.com" {
		t.Fatalf("expected email to be parsed, got %q", parsed.Email)
	}
	if parsed.Phone == "" {
		t.Fatal("expected phone to be parsed")
	}
	if parsed.FirstName != "Jane" || parsed.LastName != "Doe Resume" {
		t.Fatalf("expected filename-based name parsing, got %q %q", parsed.FirstName, parsed.LastName)
	}
	if len(parsed.Skills) < 3 {
		t.Fatalf("expected at least 3 detected skills, got %#v", parsed.Skills)
	}
}

func TestExtractData_HandlesSparseInput(t *testing.T) {
	parsed := extractData("No contact details available", "Cher.pdf")

	if parsed.Email != "" {
		t.Fatalf("expected empty email, got %q", parsed.Email)
	}
	if parsed.Phone != "" {
		t.Fatalf("expected empty phone, got %q", parsed.Phone)
	}
	if parsed.FirstName != "Cher" {
		t.Fatalf("expected filename fallback first name Cher, got %q", parsed.FirstName)
	}
	if parsed.LastName != "" {
		t.Fatalf("expected empty last name, got %q", parsed.LastName)
	}
	if len(parsed.Skills) != 0 {
		t.Fatalf("expected no skills, got %#v", parsed.Skills)
	}
}
