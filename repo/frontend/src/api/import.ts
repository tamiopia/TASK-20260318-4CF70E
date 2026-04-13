import { apiClient } from "./client";

export type ImportItem = {
  id: number;
  blobId: number;
  fileName: string;
  status: string;
  parsedDataJson: string;
  errorMessage: string;
};

export type ImportJob = {
  id: number;
  status: string;
  totalResumes: number;
  parsedCount: number;
  failedCount: number;
  items?: ImportItem[];
};

export async function createImportJob(files: {blobId: number, fileName: string}[]) {
  return apiClient<{job: ImportJob}>("/api/recruitment/imports", {
    method: "POST",
    body: JSON.stringify({ files })
  });
}

export async function getImportJob(id: number) {
  return apiClient<{job: ImportJob}>(`/api/recruitment/imports/${id}`);
}

export async function commitImportItem(id: number, item: number, candidatePayload: any) {
  return apiClient<{candidate: any, status: string}>(`/api/recruitment/imports/${id}/items/${item}/commit`, {
    method: "POST",
    body: JSON.stringify(candidatePayload)
  });
}
