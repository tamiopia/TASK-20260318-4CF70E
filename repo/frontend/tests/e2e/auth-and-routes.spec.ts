import { expect, test, type Page } from "@playwright/test";

type ApiUser = {
  id: number;
  username: string;
  displayName: string;
  institution: { id: number; name: string };
  department: { id: number; name: string };
  team: { id: number; name: string };
  scopes: Array<{ institutionId: number; departmentId?: number | null; teamId?: number | null }>;
  roles: string[];
  permissions: string[];
  menus: Array<{ key: string; label: string }>;
};

const adminUser: ApiUser = {
  id: 1,
  username: "admin",
  displayName: "System Administrator",
  institution: { id: 1, name: "Default Institution" },
  department: { id: 1, name: "Recruitment Operations" },
  team: { id: 1, name: "North Hiring Team" },
  scopes: [{ institutionId: 1 }],
  roles: ["system_admin"],
  permissions: ["dashboard.view", "admin.manage", "recruitment.view", "cases.view", "compliance.view", "audit.view"],
  menus: [
    { key: "dashboard", label: "Dashboard" },
    { key: "recruitment", label: "Recruitment" },
    { key: "compliance", label: "Compliance" },
    { key: "cases", label: "Case Ledger" },
    { key: "audit", label: "Audit Logs" },
    { key: "admin", label: "Administration" }
  ]
};

const recruiterUser: ApiUser = {
  ...adminUser,
  id: 2,
  username: "recruiter.north",
  displayName: "North Recruitment Specialist",
  roles: ["recruitment_specialist"],
  permissions: ["dashboard.view", "recruitment.view", "cases.view"],
  menus: [
    { key: "dashboard", label: "Dashboard" },
    { key: "recruitment", label: "Recruitment" },
    { key: "cases", label: "Case Ledger" }
  ]
};

async function mockCommonApi(page: Page, user: ApiUser) {
  await page.route("**/api/auth/login", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ token: "pw-token", user })
    });
  });

  await page.route("**/api/auth/logout", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ status: "logged_out" })
    });
  });

  await page.route("**/api/me", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ user })
    });
  });

  await page.route("**/api/dashboard/summary", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        summary: {
          visibleUsers: 4,
          candidates: 6,
          positions: 3,
          openPositions: 2,
          recruiterInScope: 2
        }
      })
    });
  });

  await page.route("**/api/users/visible", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        users: [{ ...user }]
      })
    });
  });

  await page.route("**/api/recruitment/candidates", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ candidates: [] })
    });
  });

  await page.route("**/api/recruitment/positions", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ positions: [] })
    });
  });

  await page.route("**/api/recruitment/merge-events", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ mergeEvents: [] })
    });
  });

  await page.route("**/api/admin/roles", async (route) => {
    if (!user.permissions.includes("admin.manage")) {
      await route.fulfill({
        status: 403,
        contentType: "application/json",
        body: JSON.stringify({ error: "forbidden" })
      });
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        roles: [{ code: "system_admin", name: "System Administrator", description: "Full access" }]
      })
    });
  });

  await page.route("**/api/admin/organization", async (route) => {
    if (!user.permissions.includes("admin.manage")) {
      await route.fulfill({
        status: 403,
        contentType: "application/json",
        body: JSON.stringify({ error: "forbidden" })
      });
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ institutions: [], scopeOptions: [] })
    });
  });
}

test("user can log in and reach dashboard", async ({ page }) => {
  await mockCommonApi(page, adminUser);

  await page.goto("/login");
  await page.getByLabel("Username").fill("admin");
  await page.getByLabel("Password").fill("admin1234");
  await page.getByRole("button", { name: "Sign in" }).click();

  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(page.getByText("Operations snapshot")).toBeVisible();
  await expect(page.locator(".card-head span", { hasText: "Visible users" })).toBeVisible();
});

test("route guard blocks admin page for non-admin user", async ({ page }) => {
  await mockCommonApi(page, recruiterUser);

  await page.addInitScript(() => {
    localStorage.setItem("pharma-platform-token", "pw-token");
  });

  await page.goto("/admin");

  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(page.getByText("Operations snapshot")).toBeVisible();
});
