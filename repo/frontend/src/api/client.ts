export const tokenKey = "pharma-platform-token";

export function getAuthToken(): string | null {
  return localStorage.getItem(tokenKey);
}

export function setAuthToken(token: string) {
  localStorage.setItem(tokenKey, token);
}

export function clearAuthToken() {
  localStorage.removeItem(tokenKey);
}

export function authHeaders(): HeadersInit {
  const token = getAuthToken();
  return token ? { Authorization: `Bearer ${token}` } : {};
}

export async function apiClient<T>(url: string, options: RequestInit = {}): Promise<T> {
  const headers = {
    ...options.headers,
    ...authHeaders()
  };

  if (options.body && typeof options.body === "string" && !(headers as Record<string, string>)["Content-Type"]) {
    (headers as Record<string, string>)["Content-Type"] = "application/json";
  }

  const response = await fetch(url, { ...options, headers });

  if (response.status === 401) {
    clearAuthToken();
    window.dispatchEvent(new Event("unauthorized"));
    throw new Error("Session expired");
  }

  let payload: unknown = null;
  try {
    payload = await response.json();
  } catch {
    payload = null;
  }

  if (!response.ok) {
    const err = new Error(
      typeof payload === "object" && payload && "error" in payload
        ? String((payload as { error?: string }).error ?? `Request failed with status ${response.status}`)
        : `Request failed with status ${response.status}`
    ) as Error & { payload?: unknown; status?: number };
    err.payload = payload;
    err.status = response.status;
    throw err;
  }

  return payload as T;
}
