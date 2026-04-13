import { apiClient } from "./client";
import type {
  Candidate,
  CandidateInput,
  MergeEvent,
  MergeInput,
  Position,
  PositionInput
} from "../stores/workspace";

export async function getCandidates() {
  return apiClient<{ candidates: Candidate[] }>("/api/recruitment/candidates");
}

export async function createCandidate(payload: CandidateInput) {
  return apiClient<{ candidate: Candidate }>("/api/recruitment/candidates", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export async function updateCandidate(id: number, payload: CandidateInput) {
  return apiClient<{ candidate: Candidate }>(`/api/recruitment/candidates/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload)
  });
}

export async function getPositions() {
  return apiClient<{ positions: Position[] }>("/api/recruitment/positions");
}

export async function createPosition(payload: PositionInput) {
  return apiClient<{ position: Position }>("/api/recruitment/positions", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export async function updatePosition(id: number, payload: PositionInput) {
  return apiClient<{ position: Position }>(`/api/recruitment/positions/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload)
  });
}

export async function getMergeEvents() {
  return apiClient<{ mergeEvents: MergeEvent[] }>("/api/recruitment/merge-events");
}

export async function mergeCandidate(id: number, payload: MergeInput) {
  return apiClient<{ status: string }>(`/api/recruitment/candidates/${id}/merge`, {
    method: "POST",
    body: JSON.stringify(payload)
  });
}
