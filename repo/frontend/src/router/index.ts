import { createRouter, createWebHistory } from "vue-router";

import { getAuthToken } from "../api/client";
import { useAuthStore } from "../stores/auth";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/login",
      name: "login",
      component: () => import("../layouts/AuthLayout.vue"),
      meta: { guestOnly: true },
      children: [
        {
          path: "",
          name: "login-form",
          component: () => import("../modules/auth/LoginView.vue")
        }
      ]
    },
    {
      path: "/",
      component: () => import("../layouts/AppLayout.vue"),
      meta: { requiresAuth: true },
      children: [
        { path: "", redirect: { name: "dashboard" } },
        { path: "dashboard", name: "dashboard", component: () => import("../modules/dashboard/DashboardView.vue"), meta: { title: "Dashboard" } },
        {
          path: "recruitment",
          name: "recruitment",
          component: () => import("../modules/recruitment/RecruitmentView.vue"),
          meta: { permission: "recruitment.view", title: "Recruitment" }
        },
        {
          path: "recruitment/import",
          name: "recruitment-import",
          component: () => import("../modules/recruitment/ResumeImportWizard.vue"),
          meta: { permission: "recruitment.view", title: "Bulk Resume Import" }
        },
        {
          path: "recruitment/matches",
          name: "recruitment-matches",
          component: () => import("../modules/recruitment/MatchingView.vue"),
          meta: { permission: "recruitment.view", title: "Match Center" }
        },
        {
          path: "admin",
          name: "admin",
          component: () => import("../modules/admin/AdminView.vue"),
          meta: { permission: "admin.manage", title: "Administration" }
        },
        {
          path: "compliance",
          name: "compliance",
          component: () => import("../modules/compliance/ComplianceView.vue"),
          meta: { permission: "compliance.view", title: "Compliance" }
        },
        {
          path: "cases",
          name: "cases",
          component: () => import("../modules/cases/CasesView.vue"),
          meta: { permission: "cases.view", title: "Case Ledger" }
        },
        {
          path: "audit",
          name: "audit",
          component: () => import("../modules/audit/AuditView.vue"),
          meta: { permission: "audit.view", title: "Audit" }
        }
      ]
    }
  ]
});

router.beforeEach(async (to) => {
  const authStore = useAuthStore();
  const token = getAuthToken();

  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    if (!token) {
      return { name: "login" };
    }

    const ok = await authStore.fetchMe();
    if (!ok) {
      return { name: "login" };
    }
  }

  if (to.meta.guestOnly && (authStore.isAuthenticated || token)) {
    return { name: "dashboard" };
  }

  const requiredPermission = to.meta.permission;
  if (requiredPermission && !authStore.user?.permissions.includes(String(requiredPermission))) {
    return { name: "dashboard" };
  }

  return true;
});

export default router;
