import { apiClient } from "./client";
import type { UserProfile, RoleOption, InstitutionNode, ScopeOption } from "../stores/auth";

export async function getVisibleUsers() {
  return apiClient<{ users: UserProfile[] }>("/api/users/visible");
}

export async function getRoles() {
  return apiClient<{ roles: RoleOption[] }>("/api/admin/roles");
}

export async function getOrganization() {
  return apiClient<{ institutions: InstitutionNode[]; scopeOptions: ScopeOption[] }>("/api/admin/organization");
}

export async function applyRoles(userId: string | number, roleCodes: string[]) {
  return apiClient(`/api/admin/users/${userId}/roles`, {
    method: "PUT",
    body: JSON.stringify({ roleCodes })
  });
}

export async function applyScopes(userId: string | number, assignments: any[]) {
  return apiClient(`/api/admin/users/${userId}/scopes`, {
    method: "PUT",
    body: JSON.stringify({ assignments })
  });
}
