import { computed, ref } from "vue";
import { defineStore } from "pinia";

import { getRoles, getOrganization, applyRoles, applyScopes } from "../api/admin";
import { getDashboardSummary, getVisibleUsers } from "../api/dashboard";
import {
  createCandidate,
  createPosition,
  getCandidates,
  getMergeEvents,
  getPositions,
  mergeCandidate,
  updateCandidate,
  updatePosition
} from "../api/recruitment";
import { useAuthStore } from "./auth";

export type ScopeAssignment = { institutionId: number; departmentId?: number | null; teamId?: number | null };
export type ScopeEntity = { id: number; name: string };
export type MenuItem = { key: string; label: string };

export type UserProfile = {
  id: number;
  username: string;
  displayName: string;
  institution: ScopeEntity;
  department: ScopeEntity;
  team: ScopeEntity;
  scopes: ScopeAssignment[];
  roles: string[];
  permissions: string[];
  menus: MenuItem[];
};

export type RoleOption = { code: string; name: string; description: string };
export type ScopeOption = { label: string; institutionId: number; departmentId?: number | null; teamId?: number | null };
export type InstitutionNode = {
  id: number;
  code: string;
  name: string;
  departments: Array<{ id: number; code: string; name: string; teams: Array<{ id: number; code: string; name: string }> }>;
};

export type Summary = {
  visibleUsers: number;
  candidates: number;
  positions: number;
  openPositions: number;
  recruiterInScope: number;
};

export type Candidate = {
  id: number;
  fullName: string;
  email: string;
  phoneMasked: string;
  idNumberMasked: string;
  educationLevel: string;
  yearsExperience: number;
  status: string;
  skills: string[];
  tags: string[];
  customFields: Record<string, string>;
  institution: ScopeEntity;
  department: ScopeEntity;
  team: ScopeEntity;
};

export type Position = {
  id: number;
  title: string;
  educationLevel: string;
  minYearsExperience: number;
  status: string;
  requiredSkills: string[];
  tags: string[];
  customFields: Record<string, string>;
  institution: ScopeEntity;
  department: ScopeEntity;
  team: ScopeEntity;
};

export type MergeEvent = {
  id: number;
  sourceCandidateId: number;
  targetCandidateId: number;
  sourceName: string;
  targetName: string;
  reason: string;
  mergedBy: string;
  createdAt: string;
};

export type CandidateInput = {
  fullName: string;
  email: string;
  phone: string;
  idNumber: string;
  educationLevel: string;
  yearsExperience: number;
  skills: string[];
  tags: string[];
  customFields: Record<string, string>;
  institutionId: number;
  departmentId: number;
  teamId: number;
};

export type PositionInput = {
  title: string;
  educationLevel: string;
  minYearsExperience: number;
  requiredSkills: string[];
  tags: string[];
  customFields: Record<string, string>;
  institutionId: number;
  departmentId: number;
  teamId: number;
};

export type MergeInput = {
  targetCandidateId: number;
  reason: string;
};

export const useWorkspaceStore = defineStore("workspace", () => {
  const authStore = useAuthStore();

  const loading = ref(false);
  const summary = ref<Summary | null>(null);
  const visibleUsers = ref<UserProfile[]>([]);
  const roles = ref<RoleOption[]>([]);
  const scopeOptions = ref<ScopeOption[]>([]);
  const institutions = ref<InstitutionNode[]>([]);
  const candidates = ref<Candidate[]>([]);
  const positions = ref<Position[]>([]);
  const mergeEvents = ref<MergeEvent[]>([]);

  const dashboardCards = computed(() => [
    { label: "Visible users", value: summary.value?.visibleUsers ?? 0 },
    { label: "Candidates", value: summary.value?.candidates ?? 0 },
    { label: "Positions", value: summary.value?.positions ?? 0 },
    { label: "Open positions", value: summary.value?.openPositions ?? 0 }
  ]);

  async function loadDashboard() {
    const [summaryPayload, visiblePayload] = await Promise.all([
      getDashboardSummary(),
      getVisibleUsers()
    ]);
    summary.value = summaryPayload.summary;
    visibleUsers.value = visiblePayload.users;
  }

  async function loadRecruitment() {
    if (!authStore.canViewRecruitment) {
      candidates.value = [];
      positions.value = [];
      mergeEvents.value = [];
      return;
    }

    const [candidatePayload, positionPayload, mergePayload] = await Promise.all([
      getCandidates(),
      getPositions(),
      getMergeEvents()
    ]);

    candidates.value = candidatePayload.candidates;
    positions.value = positionPayload.positions;
    mergeEvents.value = mergePayload.mergeEvents;
  }

  async function loadAdmin() {
    if (!authStore.canManageAdmin) {
      roles.value = [];
      scopeOptions.value = [];
      institutions.value = [];
      return;
    }

    const [rolePayload, orgPayload] = await Promise.all([
      getRoles(),
      getOrganization()
    ]);

    roles.value = rolePayload.roles;
    scopeOptions.value = orgPayload.scopeOptions;
    institutions.value = orgPayload.institutions;
  }

  async function refreshAll() {
    loading.value = true;
    try {
      await authStore.fetchMe();
      await loadDashboard();
      await Promise.all([loadRecruitment(), loadAdmin()]);
    } finally {
      loading.value = false;
    }
  }

  async function saveCandidateRecord(id: number | null, payload: CandidateInput) {
    if (id) {
      await updateCandidate(id, payload);
    } else {
      await createCandidate(payload);
    }
    await Promise.all([loadDashboard(), loadRecruitment()]);
  }

  async function savePositionRecord(id: number | null, payload: PositionInput) {
    if (id) {
      await updatePosition(id, payload);
    } else {
      await createPosition(payload);
    }
    await Promise.all([loadDashboard(), loadRecruitment()]);
  }

  async function recordMerge(id: number, payload: MergeInput) {
    await mergeCandidate(id, payload);
    await Promise.all([loadDashboard(), loadRecruitment()]);
  }

  async function assignRoleAndScope(userId: string, roleCode: string, scopeIndex: string) {
    const selectedScope = scopeOptions.value[Number(scopeIndex)];
    if (!selectedScope) {
      throw new Error("Select a valid scope before saving.");
    }

    await applyRoles(userId, [roleCode]);
    await applyScopes(userId, [{
      institutionId: selectedScope.institutionId,
      departmentId: selectedScope.departmentId ?? null,
      teamId: selectedScope.teamId ?? null
    }]);

    await Promise.all([loadDashboard(), loadAdmin()]);
  }

  function scopeLabel(scope: ScopeAssignment) {
    return scopeOptions.value.find((option) =>
      option.institutionId === scope.institutionId &&
      (option.departmentId ?? null) === (scope.departmentId ?? null) &&
      (option.teamId ?? null) === (scope.teamId ?? null)
    )?.label ?? `Institution ${scope.institutionId}`;
  }

  return {
    loading,
    summary,
    visibleUsers,
    roles,
    scopeOptions,
    institutions,
    candidates,
    positions,
    mergeEvents,
    dashboardCards,
    refreshAll,
    loadDashboard,
    loadRecruitment,
    loadAdmin,
    saveCandidateRecord,
    savePositionRecord,
    recordMerge,
    assignRoleAndScope,
    scopeLabel
  };
});
