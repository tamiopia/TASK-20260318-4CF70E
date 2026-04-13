import { apiClient } from "./client";
import type { UserProfile } from "../stores/auth";

export async function login(form: Record<string, string>) {
  return apiClient<{ token: string; user: UserProfile }>("/api/auth/login", {
    method: "POST",
    body: JSON.stringify(form)
  });
}

export async function fetchMe() {
  return apiClient<{ user: UserProfile }>("/api/me");
}

export async function logout() {
  return apiClient("/api/auth/logout", {
    method: "POST"
  });
}
