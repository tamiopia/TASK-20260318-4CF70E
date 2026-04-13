import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { login as loginApi, fetchMe as fetchMeApi, logout as logoutApi } from "../api/auth";
import { setAuthToken, clearAuthToken, getAuthToken } from "../api/client";

export type MenuItem = { key: string; label: string; };

export type ScopeAssignment = {
  institutionId: number;
  departmentId?: number | null;
  teamId?: number | null;
};

export type UserProfile = {
  id: number;
  username: string;
  displayName: string;
  institution: { id: number; name: string };
  department: { id: number; name: string };
  team: { id: number; name: string };
  scopes: ScopeAssignment[];
  roles: string[];
  permissions: string[];
  menus: MenuItem[];
};

export type RoleOption = {
  code: string;
  name: string;
  description: string;
};

export type ScopeOption = {
  label: string;
  institutionId: number;
  departmentId?: number | null;
  teamId?: number | null;
};

export type InstitutionNode = {
  id: number;
  code: string;
  name: string;
  departments: Array<{
    id: number;
    code: string;
    name: string;
    teams: Array<{ id: number; code: string; name: string }>;
  }>;
};

export const useAuthStore = defineStore("auth", () => {
  const user = ref<UserProfile | null>(null);
  const loading = ref(false);

  const isAuthenticated = computed(() => Boolean(user.value));
  const menuItems = computed(() => user.value?.menus ?? []);
  const canManageAdmin = computed(() => user.value?.permissions.includes("admin.manage") ?? false);
  const canViewRecruitment = computed(() => user.value?.permissions.includes("recruitment.view") ?? false);

  async function login(form: Record<string, string>) {
    loading.value = true;
    try {
      const response = await loginApi(form);
      setAuthToken(response.token);
      user.value = response.user;
      return true;
    } finally {
      loading.value = false;
    }
  }

  async function fetchMe() {
    if (!getAuthToken()) {
      return false;
    }
    
    loading.value = true;
    try {
      const response = await fetchMeApi();
      user.value = response.user;
      return true;
    } catch (e) {
      clearAuthToken();
      user.value = null;
      return false;
    } finally {
      loading.value = false;
    }
  }

  async function logout() {
    loading.value = true;
    try {
      if (getAuthToken()) {
        await logoutApi();
      }
    } finally {
      clearAuthToken();
      user.value = null;
      loading.value = false;
    }
  }

  return { user, loading, isAuthenticated, menuItems, canManageAdmin, canViewRecruitment, login, fetchMe, logout };
});
