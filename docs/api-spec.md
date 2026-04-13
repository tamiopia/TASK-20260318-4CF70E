# API Specification & Operation Catalog

## Source of Truth Used
- **Service implementations:** `backend/internal/*/service.go`
- **HTTP Handlers:** `backend/internal/*/http.go`
- **Domain models:** Mapped internally to database tables (`file_blobs`, `upload_sessions`, `candidates`, `positions`, `resume_import_jobs`).

## Contract Conventions
- IDs are numeric (`bigint` in MySQL layout) or UUIDs (for upload sessions).
- Data Scope Context: Most REST endpoints filter boundaries intrinsically via the user's `Institution -> Department -> Team` RBAC injection.
- Authorization: HTTP endpoints employ `Bearer <token>` inside the `Authorization` header. Secondary router constraints validate `Permission` keys (e.g., `admin.manage`, `recruitment.view`).
- Status Codes: Standard mapping (200 OK, 201 Created, 400 Bad Request, 401 Unauthorized, 403 Forbidden, 409 Conflict, 500 Internal Error).

---

## Canonical DTO/Model Types
Primary shared contract types mapped directly by frontend and backend JSON responses:

- **Identity and auth:** `SessionUser`, `Institution`, `Department`, `Team`, `Role`
- **Recruitment domain:** `Candidate`, `CandidateInput`, `Position`, `PositionInput`, `MergeEvent`
- **File & Import domain:** `UploadSession`, `ImportJob`, `ImportItem`, `ParsedData`
- **Compliance/Cases domain:** TBD (Phase X)

### Core Request Contracts
```typescript
CandidateInput {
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
}

SessionInput {
  fileName: string;
  totalSize: number;
  totalChunks: number;
  mimeType: string;
}
```

---

## Simulated Operation Catalog (REST Endpoint Contracts)
All signatures below correspond directly to HTTP routes handled via Gin server abstractions.

### Auth (AuthService)
**Operations:**
- `POST /api/auth/login (LoginInput) -> Promise<TokenResponse>`
- `POST /api/auth/logout () -> Promise<void>`
- `GET /api/me () -> Promise<{user: SessionUser, permissions: string[]}>`

**Typed errors (HTTP mappings):**
- `401 INVALID_CREDENTIALS`
- `401 UNAUTHORIZED` (Missing or expired session token)
- `403 FORBIDDEN`

### Admin (AdminService)
**Operations:**
- `GET /api/users/visible () -> Promise<User[]>` *(Limited by Data Scope)*
- `GET /api/admin/roles () -> Promise<Role[]>`
- `GET /api/admin/organization () -> Promise<OrganizationTree>`
- `PUT /api/admin/users/:id/roles (RoleIds) -> Promise<void>`
- `PUT /api/admin/users/:id/scopes (ScopeMap) -> Promise<void>`

### Files (FilesService)
**Operations:**
- `POST /api/files/sessions (SessionInput) -> Promise<UploadSession>`
- `PUT /api/files/sessions/:id/chunks/:index (BlobData) -> Promise<{status: "uploaded"}>`
- `POST /api/files/sessions/:id/commit () -> Promise<{blobId: number, status: "committed"}>`

**Typed errors (HTTP mappings):**
- `400 SESSION_NOT_FOUND`
- `400 MISSING_CHUNKS`
- `500 DISK_WRITE_FAILED`

### Recruitment - Core (RecruitmentService)
**Operations:**
- `GET /api/dashboard/summary () -> Promise<DashboardMetrics>`
- `GET /api/recruitment/candidates () -> Promise<Candidate[]>`
- `POST /api/recruitment/candidates (CandidateInput) -> Promise<Candidate>`
- `PUT /api/recruitment/candidates/:id (CandidateInput) -> Promise<Candidate>`
- `POST /api/recruitment/candidates/:id/merge (MergeInput) -> Promise<{status: "merged"}>`
- `GET /api/recruitment/positions () -> Promise<Position[]>`
- `POST /api/recruitment/positions (PositionInput) -> Promise<Position>`
- `PUT /api/recruitment/positions/:id (PositionInput) -> Promise<Position>`
- `GET /api/recruitment/merge-events () -> Promise<MergeEvent[]>`

**Typed Errors / Lifecycle Constraints:**
- `409 DUPLICATE_CANDIDATE`: Blocked on exact-match for Phone or ID within the target Institution. Payload returns `{ duplicate: { fullName, reason } }`.
- `403 FORBIDDEN`: Insufficient access role (`recruitment.view` missing or cross-scope boundary hit).

### Recruitment - Imports (RecruitmentImportsService)
**Operations:**
- `POST /api/recruitment/imports (files: ImportBlobRef[]) -> Promise<ImportJob>`
- `GET /api/recruitment/imports/:id () -> Promise<ImportJob & {items: ImportItem[]}>`
- `POST /api/recruitment/imports/:id/items/:item_id/commit (CandidateInput) -> Promise<Candidate>`

**Worker & Lifecycle behavior:**
The `POST /imports` spins off a local Go asynchronous queue. Polling `GET /imports/:id` is required to assess chunk completion via `parsedCount` and `failedCount`. Staged successful outputs sit temporarily until `CommitImportItem` is executed securely finalizing the record map to the core Candidate database tables.
