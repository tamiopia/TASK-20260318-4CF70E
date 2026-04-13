package auth

import "testing"

func TestBuildMenus_IncludesExpectedSectionsWithoutDuplicates(t *testing.T) {
	permissions := []string{
		"dashboard.view",
		"recruitment.view",
		"recruitment.view",
		"cases.view",
		"admin.manage",
		"audit.view",
	}

	menus := BuildMenus(permissions)

	expected := map[string]string{
		"dashboard":   "Dashboard",
		"recruitment": "Recruitment",
		"cases":       "Case Ledger",
		"admin":       "Administration",
		"audit":       "Audit Logs",
	}

	if len(menus) != len(expected) {
		t.Fatalf("expected %d menus, got %d", len(expected), len(menus))
	}

	seen := map[string]bool{}
	for _, menu := range menus {
		if seen[menu.Key] {
			t.Fatalf("menu key %q appears more than once", menu.Key)
		}
		seen[menu.Key] = true

		wantLabel, ok := expected[menu.Key]
		if !ok {
			t.Fatalf("unexpected menu key %q", menu.Key)
		}
		if menu.Label != wantLabel {
			t.Fatalf("menu %q label mismatch: want %q, got %q", menu.Key, wantLabel, menu.Label)
		}
	}
}

func TestBuildMenus_IncludesComplianceSection(t *testing.T) {
	menus := BuildMenus([]string{"dashboard.view", "compliance.view"})
	if len(menus) != 2 {
		t.Fatalf("expected 2 menus, got %d", len(menus))
	}
	if menus[1].Key != "compliance" {
		t.Fatalf("expected second menu to be compliance, got %q", menus[1].Key)
	}
}

func TestSessionUserPermissionAndRoleChecks(t *testing.T) {
	user := &SessionUser{
		Roles:       []string{"system_admin"},
		Permissions: []string{"admin.manage", "recruitment.view"},
	}

	if !user.HasRole("system_admin") {
		t.Fatal("expected HasRole to match role")
	}
	if user.HasRole("compliance_admin") {
		t.Fatal("expected HasRole to return false for missing role")
	}
	if !user.HasPermission("admin.manage") {
		t.Fatal("expected HasPermission to match permission")
	}
	if user.HasPermission("audit.view") {
		t.Fatal("expected HasPermission to return false for missing permission")
	}
}

func TestGenerateTokenAndHashToken(t *testing.T) {
	plain, hashed, err := generateToken()
	if err != nil {
		t.Fatalf("generateToken returned error: %v", err)
	}
	if plain == "" || hashed == "" {
		t.Fatal("expected non-empty plain and hashed tokens")
	}
	if got := hashToken(plain); got != hashed {
		t.Fatalf("expected hashToken(plain)=%q, got %q", hashed, got)
	}
	if hashToken("abc") == hashToken("abcd") {
		t.Fatal("expected different inputs to produce different hashes")
	}
}
