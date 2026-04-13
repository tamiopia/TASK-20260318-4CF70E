import { defineStore } from "pinia";
import { ref } from "vue";
import { getVisibleUsers, getRoles, getOrganization, applyRoles, applyScopes } from "../api/admin";
import type { UserProfile, RoleOption, InstitutionNode, ScopeOption } from "./auth";

export const useAdminStore = defineStore("admin", () => {
  const visibleUsers = ref<UserProfile[]>([]);
  const roles = ref<RoleOption[]>([]);
  const scopeOptions = ref<ScopeOption[]>([]);
  const institutions = ref<InstitutionNode[]>([]);
  const loading = ref(false);

  async function loadVisibleUsers() {
    loading.value = true;
    try {
      const response = await getVisibleUsers();
      visibleUsers.value = response.users;
    } finally {
      loading.value = false;
    }
  }

  async function loadRoles() {
    loading.value = true;
    try {
      const response = await getRoles();
      roles.value = response.roles;
    } finally {
      loading.value = false;
    }
  }

  async function loadOrganization() {
    loading.value = true;
    try {
      const response = await getOrganization();
      institutions.value = response.institutions;
      scopeOptions.value = response.scopeOptions;
    } finally {
      loading.value = false;
    }
  }

  return {
    visibleUsers,
    roles,
    scopeOptions,
    institutions,
    loading,
    loadVisibleUsers,
    loadRoles,
    loadOrganization,
    applyRoles,
    applyScopes
  };
});
