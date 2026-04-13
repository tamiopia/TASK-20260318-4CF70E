import { apiClient } from "./client";
import type { MatchResult } from "../modules/recruitment/types";

export async function getCandidateMatches(candidateId: number) {
  return apiClient<{ matches: MatchResult[] }>(`/api/recruitment/candidates/${candidateId}/matches`);
}

export async function getPositionMatches(positionId: number) {
  return apiClient<{ matches: MatchResult[] }>(`/api/recruitment/positions/${positionId}/matches`);
}
