questions.md
1. Multi-Tenant Data Isolation
Question: The prompt specifies data scopes (institution/department/team) but not the technical partitioning logic.
Assumption: The system uses logical multi-tenancy with institution_id as the top-level partition key. All core tables include institution_id, department_id, and team_id, and a Go middleware automatically injects these filters into every SQL query to ensure strict isolation.

2. RBAC vs. Data Scope Enforcement
Question: How do Roles (permissions) and Data Scopes (visibility) resolve during a conflict?
Assumption: A Hybrid RBAC-MAC (Mandatory Access Control) layer is used. Roles define the functional permissions (CRUD), while Data Scopes define the record ownership. The backend validates the permission first, then restricts the database transaction to the user's authorized scope.

3. Offline Intelligent Match Scoring
Question: How is "Intelligent Matching" performed without access to external Cloud AI/LLMs?
Assumption: The system utilizes a Deterministic Weighted Vector algorithm. Scores are calculated locally using weights: Skills (50%), Experience (30%), and Education (20%). The backend generates "explainable reasons" by mapping these weights to string templates returned in the JSON response.

4. Sensitive Data Encryption & Masking
Question: How are sensitive fields and encryption keys managed in an offline environment?
Assumption: We apply Application-Level AES-256-GCM encryption. Sensitive fields (ID, Phone) are encrypted before storage using a Master Key stored in a server-side environment variable. For security, the UI masks these values (e.g., 123****890) unless accessed by an authorized role.

5. Non-Repudiation of Audit Logs
Question: "Non-modifiable policy" is required, but how is this enforced against a database administrator?
Assumption: Integrity is guaranteed via Cryptographic Hash Chaining. Each log entry stores a SHA256 hash of the previous entry's hash plus current data. A break in this chain alerts administrators to manual database tampering via the integrity dashboard.

6. Duplicate Candidate Conflict Resolution
Question: When a duplicate phone/ID is detected, how are data conflicts handled?
Assumption: The system follows a Soft-Merge with Priority protocol. Non-conflicting fields are auto-merged using the latest import as the source of truth, while conflicting primary data triggers a "Conflict Resolution" UI for manual specialist intervention.

7. Global File Deduplication
Question: How is storage optimized for bulk imports and attachments?
Assumption: Storage is managed via Content-Addressable Indexing. Files are identified by their SHA256 hash; if a duplicate file is uploaded, the system creates a database reference pointer rather than consuming extra disk space in the /storage directory.

8. Resumable Upload Protocol
Question: How are large files handled on potentially unstable intranet/LAN connections?
Assumption: Server-Side Chunking handles network instability. Files are uploaded in 1MB chunks; the Go backend tracks these in a temporary folder and only moves them to permanent storage after verifying the final file's integrity and hash.

9. Controlled Medication Enforcement
Question: How is the "Once per 7 days per client" restriction enforced across institutions?
Assumption: Enforcement relies on a Global Transactional Lookback. Before a purchase is approved, the API scans the global ledger for matching client_id + medication_type within the last 168 hours and mandates a prescription attachment for specific medication classes.

10. Unique Case Numbering
Question: How do we guarantee unique serial numbers (YYYYMMDD-INST-000001) during high concurrency?
Assumption: We use Atomic Database-Level Sequences. The case number generation occurs within a strict DB transaction that locks the sequence record for that specific date/institution to prevent race conditions or duplicate IDs.

11. Duplicate Submission Blocking
Question: What defines a "duplicate" for the 5-minute blocking rule?
Assumption: A duplicate is a submission with the same Submitter_ID + Content_Hash within 300 seconds. This is enforced via an In-Memory LRU Cache in the Go service, allowing for instantaneous rejection without taxing the primary MySQL database.

12. Custom Fields & Extensibility
Question: How are dynamic pharmaceutical tags and custom fields stored without constant schema changes?
Assumption: The architecture uses a JSON-Relational Hybrid model. Core pharmaceutical data uses standard columns for indexing, while custom tags and specialist-defined fields are stored in a MySQL JSON column for maximum flexibility.

13. Session & Logout Management
Question: How is "Logout Invalidation" handled for 8-hour tokens in an offline system?
Assumption: The system uses Server-Side Session Tracking. Session tokens are stored in the database; upon logout, the record is deleted. The backend middleware verifies the token's existence in the database for every request, overriding the stateless nature of JWTs.

14. Offline Asset Distribution
Question: Since the system is fully offline, how are frontend assets and external libraries served?
Assumption: The system is entirely self-contained. All Vue.js dependencies, fonts, and icons are bundled locally using Vite and served directly by the Go/Gin backend to ensure zero reliance on external CDNs.

15. Data Backup & Disaster Recovery
Question: In an intranet deployment, how do we prevent data loss if the local server fails?
Assumption: The platform includes an Encrypted Backup Module. Administrators can trigger a manual or scheduled export of the MySQL database and the /storage directory to an external, hardware-encrypted drive or network-attached storage (NAS).

16. Resume Parsing Pipeline
Question: "Bulk import" is mentioned, but how is raw PDF text converted to structured fields?
Assumption: Integration of a local rule-based parser. Using Go-based PDF extraction and regex-based NLP, the system identifies standard fields (Contact, Skills, Experience) and presents them to the recruiter for validation before saving.

17. Async Operations, Notifications & Audit Log Performance
Question: Where do async tasks run, how are expiration reminders delivered, and how are large audit logs queried efficiently?
Assumption:
The system uses an embedded Go worker system (job_queue table or in-memory queue) for async tasks like resume parsing, file hashing, expiry scanning, and deduplication checks.
An offline notification engine utilizes a cron job inside the Go service to generate system alerts and dashboard banners (fully intranet, no email/SMS dependency).
For performance, the audit_log table is partitioned by month with indexed fields (operator_id, institution_id, entity_type), and cold logs are optionally archived to the filesystem as JSON.