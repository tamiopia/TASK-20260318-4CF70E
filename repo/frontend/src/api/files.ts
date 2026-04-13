import { apiClient, authHeaders } from "./client";

export const CHUNK_SIZE = 1024 * 1024; // 1 MB chunks

export type UploadSession = {
  id: string;
  totalSize: number;
  totalChunks: number;
  fileName: string;
  mimeType: string;
  status: string;
};

export async function createUploadSession(file: File) {
  const totalChunks = Math.ceil(file.size / CHUNK_SIZE);
  return apiClient<{ session: UploadSession }>("/api/files/sessions", {
    method: "POST",
    body: JSON.stringify({
      fileName: file.name,
      totalSize: file.size,
      totalChunks,
      mimeType: file.type || "application/octet-stream"
    })
  });
}

export async function uploadChunk(sessionId: string, index: number, chunk: Blob) {
  const headers = { ...authHeaders() } as Record<string, string>;
  headers["Content-Type"] = "application/octet-stream";

  const response = await fetch(`/api/files/sessions/${sessionId}/chunks/${index}`, {
    method: "PUT",
    headers,
    body: chunk
  });

  if (!response.ok) {
    throw new Error(`Failed to upload chunk ${index} (status ${response.status})`);
  }
}

export async function commitSession(sessionId: string) {
  return apiClient<{ blobId: number; status: string }>(`/api/files/sessions/${sessionId}/commit`, {
    method: "POST"
  });
}

export async function uploadFileChunked(
  file: File,
  onProgress?: (percent: number) => void
): Promise<number> {
  const { session } = await createUploadSession(file);

  let uploadedChunks = 0;
  const promises = [];

  // Concurrency limit: 3 active uploads at a time
  const maxConcurrent = 3;
  let active = 0;
  let chunkIndex = 0;

  return new Promise((resolve, reject) => {
    const processNext = async () => {
      if (chunkIndex >= session.totalChunks) {
        if (active === 0) {
          try {
            const commitRes = await commitSession(session.id);
            resolve(commitRes.blobId);
          } catch (e) {
            reject(e);
          }
        }
        return;
      }

      while (active < maxConcurrent && chunkIndex < session.totalChunks) {
        const i = chunkIndex++;
        active++;
        
        const start = i * CHUNK_SIZE;
        const end = Math.min(file.size, start + CHUNK_SIZE);
        const chunkBlob = file.slice(start, end);

        uploadChunk(session.id, i, chunkBlob)
          .then(() => {
            uploadedChunks++;
            if (onProgress) {
              onProgress(Math.floor((uploadedChunks / session.totalChunks) * 100));
            }
          })
          .catch(reject)
          .finally(() => {
            active--;
            processNext();
          });
      }
    };
    
    processNext();
  });
}
