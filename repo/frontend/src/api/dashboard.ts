import { apiClient } from "./client";
import type { Summary, UserProfile } from "../stores/workspace";

export async function getDashboardSummary() {
  return apiClient<{ summary: Summary }>("/api/dashboard/summary");
}

export async function getVisibleUsers() {
  return apiClient<{ users: UserProfile[] }>("/api/users/visible");
}
