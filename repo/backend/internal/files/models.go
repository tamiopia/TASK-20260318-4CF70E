package files

import (
	"time"
)

// FileBlob represents content-addressable file storage
type FileBlob struct {
	ID               uint64     `json:"id" db:"id"`
	SHA256Hash       string     `json:"sha256_hash" db:"sha256_hash"`
	FileSize         uint64     `json:"file_size" db:"file_size"`
	MimeType         string     `json:"mime_type" db:"mime_type"`
	OriginalFilename string     `json:"original_filename" db:"original_filename"`
	StoragePath      string     `json:"storage_path" db:"storage_path"`
	UploadDate       time.Time  `json:"upload_date" db:"upload_date"`
	UploadedBy       uint64     `json:"uploaded_by" db:"uploaded_by"`
	IsEncrypted      bool       `json:"is_encrypted" db:"is_encrypted"`
	EncryptionKeyID  string     `json:"encryption_key_id" db:"encryption_key_id"`
	VirusScanStatus  string     `json:"virus_scan_status" db:"virus_scan_status"` // pending, clean, infected, error
	VirusScanDate    *time.Time `json:"virus_scan_date" db:"virus_scan_date"`
	Quarantine       bool       `json:"quarantine" db:"quarantine"`
	AccessCount      uint64     `json:"access_count" db:"access_count"`
	LastAccessed     *time.Time `json:"last_accessed" db:"last_accessed"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
}

// FileReference links blobs to entities
type FileReference struct {
	ID             uint64     `json:"id" db:"id"`
	BlobID         uint64     `json:"blob_id" db:"blob_id"`
	EntityType     string     `json:"entity_type" db:"entity_type"`
	EntityID       uint64     `json:"entity_id" db:"entity_id"`
	ReferenceType  string     `json:"reference_type" db:"reference_type"`
	ReferenceName  string     `json:"reference_name" db:"reference_name"`
	Description    string     `json:"description" db:"description"`
	IsPublic       bool       `json:"is_public" db:"is_public"`
	DownloadCount  uint64     `json:"download_count" db:"download_count"`
	LastDownloaded *time.Time `json:"last_downloaded" db:"last_downloaded"`
	ExpiresAt      *time.Time `json:"expires_at" db:"expires_at"`
	CreatedBy      uint64     `json:"created_by" db:"created_by"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

// UploadSession manages chunked uploads
type UploadSession struct {
	ID             uint64     `json:"id" db:"id"`
	SessionToken   string     `json:"session_token" db:"session_token"`
	InstitutionID  uint64     `json:"institution_id" db:"institution_id"`
	UserID         uint64     `json:"user_id" db:"user_id"`
	OriginalFilename string   `json:"original_filename" db:"original_filename"`
	FileSize       uint64     `json:"file_size" db:"file_size"`
	MimeType       string     `json:"mime_type" db:"mime_type"`
	ChunkSize      uint32     `json:"chunk_size" db:"chunk_size"`
	TotalChunks    uint32     `json:"total_chunks" db:"total_chunks"`
	UploadedChunks uint32     `json:"uploaded_chunks" db:"uploaded_chunks"`
	SHA256Hash     string     `json:"sha256_hash" db:"sha256_hash"`
	Status         string     `json:"status" db:"status"` // initiated, uploading, completed, failed, expired
	ErrorMessage   string     `json:"error_message" db:"error_message"`
	BlobID         *uint64    `json:"blob_id" db:"blob_id"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
	ExpiresAt      time.Time  `json:"expires_at" db:"expires_at"`
}

// UploadChunk represents individual chunks
type UploadChunk struct {
	ID          uint64    `json:"id" db:"id"`
	SessionID   uint64    `json:"session_id" db:"session_id"`
	ChunkNumber uint32    `json:"chunk_number" db:"chunk_number"`
	ChunkHash   string    `json:"chunk_hash" db:"chunk_hash"`
	ChunkSize   uint32    `json:"chunk_size" db:"chunk_size"`
	TempPath    string    `json:"temp_path" db:"temp_path"`
	UploadedAt  time.Time `json:"uploaded_at" db:"uploaded_at"`
}

// AttachmentIndex provides enhanced attachment metadata
type AttachmentIndex struct {
	ID               uint64    `json:"id" db:"id"`
	FileReferenceID  uint64    `json:"file_reference_id" db:"file_reference_id"`
	AttachmentType   string    `json:"attachment_type" db:"attachment_type"`
	EntityType       string    `json:"entity_type" db:"entity_type"`
	EntityID         uint64    `json:"entity_id" db:"entity_id"`
	DisplayName      string    `json:"display_name" db:"display_name"`
	Description      string    `json:"description" db:"description"`
	Tags             string    `json:"tags" db:"tags"`
	Metadata         string    `json:"metadata" db:"metadata"` // JSON string
	IsPrimary        bool      `json:"is_primary" db:"is_primary"`
	SortOrder        int       `json:"sort_order" db:"sort_order"`
	CreatedBy        uint64    `json:"created_by" db:"created_by"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// FileAccessLog tracks file access
type FileAccessLog struct {
	ID          uint64    `json:"id" db:"id"`
	BlobID      uint64    `json:"blob_id" db:"blob_id"`
	ReferenceID *uint64   `json:"reference_id" db:"reference_id"`
	UserID      uint64    `json:"user_id" db:"user_id"`
	Action      string    `json:"action" db:"action"` // upload, download, view, delete
	IPAddress   string    `json:"ip_address" db:"ip_address"`
	UserAgent   string    `json:"user_agent" db:"user_agent"`
	AccessDate  time.Time `json:"access_date" db:"access_date"`
}

// FileWhitelist defines allowed file types
type FileWhitelist struct {
	ID          uint64    `json:"id" db:"id"`
	InstitutionID *uint64  `json:"institution_id" db:"institution_id"`
	Extension   string    `json:"extension" db:"extension"`
	MimeType    string    `json:"mime_type" db:"mime_type"`
	Category    string    `json:"category" db:"category"`
	MaxSize     uint64    `json:"max_size" db:"max_size"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// FileQuarantine manages quarantined files
type FileQuarantine struct {
	ID              uint64    `json:"id" db:"id"`
	BlobID          uint64    `json:"blob_id" db:"blob_id"`
	QuarantineReason string   `json:"quarantine_reason" db:"quarantine_reason"`
	QuarantineDate  time.Time `json:"quarantine_date" db:"quarantine_date"`
	QuarantinedBy   uint64    `json:"quarantined_by" db:"quarantined_by"`
	ReleaseDate     *time.Time `json:"release_date" db:"release_date"`
	ReleasedBy      *uint64   `json:"released_by" db:"released_by"`
	Notes           string    `json:"notes" db:"notes"`
}

// Request/Response DTOs

type InitiateUploadRequest struct {
	OriginalFilename string `json:"original_filename" binding:"required"`
	FileSize         uint64 `json:"file_size" binding:"required,min=1"`
	MimeType         string `json:"mime_type" binding:"required"`
	ChunkSize        uint32 `json:"chunk_size"`
}

type InitiateUploadResponse struct {
	SessionToken  string `json:"session_token"`
	TotalChunks   uint32 `json:"total_chunks"`
	ChunkSize     uint32 `json:"chunk_size"`
	ExpiresAt     time.Time `json:"expires_at"`
}

type UploadChunkRequest struct {
	SessionToken string `json:"session_token" binding:"required"`
	ChunkNumber uint32 `json:"chunk_number" binding:"required"`
	ChunkData   []byte `json:"-" binding:"required"` // Binary data from multipart
	ChunkHash   string `json:"chunk_hash" binding:"required"`
}

type UploadChunkResponse struct {
	ChunkNumber    uint32 `json:"chunk_number"`
	UploadedChunks uint32 `json:"uploaded_chunks"`
	TotalChunks    uint32 `json:"total_chunks"`
	IsComplete     bool   `json:"is_complete"`
}

type CompleteUploadRequest struct {
	SessionToken string `json:"session_token" binding:"required"`
	SHA256Hash  string `json:"sha256_hash" binding:"required"`
}

type CompleteUploadResponse struct {
	BlobID          uint64 `json:"blob_id"`
	FileReferenceID uint64 `json:"file_reference_id"`
	SHA256Hash      string `json:"sha256_hash"`
	FileSize        uint64 `json:"file_size"`
	IsDuplicate     bool   `json:"is_duplicate"`
}

type CreateFileReferenceRequest struct {
	BlobID        uint64 `json:"blob_id" binding:"required"`
	EntityType    string `json:"entity_type" binding:"required"`
	EntityID      uint64 `json:"entity_id" binding:"required"`
	ReferenceType string `json:"reference_type" binding:"required"`
	ReferenceName string `json:"reference_name"`
	Description   string `json:"description"`
	IsPublic      bool   `json:"is_public"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

type CreateAttachmentIndexRequest struct {
	FileReferenceID uint64 `json:"file_reference_id" binding:"required"`
	AttachmentType  string `json:"attachment_type" binding:"required"`
	EntityType      string `json:"entity_type" binding:"required"`
	EntityID        uint64 `json:"entity_id" binding:"required"`
	DisplayName     string `json:"display_name"`
	Description     string `json:"description"`
	Tags            string `json:"tags"`
	Metadata        string `json:"metadata"`
	IsPrimary       bool   `json:"is_primary"`
	SortOrder       int    `json:"sort_order"`
}

type FileSearchRequest struct {
	EntityType      string     `json:"entity_type"`
	EntityID        *uint64    `json:"entity_id"`
	AttachmentType  string     `json:"attachment_type"`
	MimeType        string     `json:"mime_type"`
	Tags            string     `json:"tags"`
	CreatedAfter    *time.Time `json:"created_after"`
	CreatedBefore   *time.Time `json:"created_before"`
	MinSize         *uint64    `json:"min_size"`
	MaxSize         *uint64    `json:"max_size"`
	SearchText      string     `json:"search_text"`
	IsPublic        *bool      `json:"is_public"`
}

type FileSearchResponse struct {
	Files      []*FileSummary `json:"files"`
	TotalCount int64          `json:"total_count"`
	HasMore    bool           `json:"has_more"`
	NextOffset int            `json:"next_offset"`
}

type FileSummary struct {
	ID               uint64     `json:"id"`
	BlobID           uint64     `json:"blob_id"`
	ReferenceID      uint64     `json:"reference_id"`
	SHA256Hash       string     `json:"sha256_hash"`
	OriginalFilename string     `json:"original_filename"`
	FileSize         uint64     `json:"file_size"`
	MimeType         string     `json:"mime_type"`
	EntityType       string     `json:"entity_type"`
	EntityID         uint64     `json:"entity_id"`
	AttachmentType   string     `json:"attachment_type"`
	DisplayName      string     `json:"display_name"`
	Description      string     `json:"description"`
	Tags             string     `json:"tags"`
	IsPublic         bool       `json:"is_public"`
	IsPrimary        bool       `json:"is_primary"`
	DownloadCount    uint64     `json:"download_count"`
	LastDownloaded   *time.Time `json:"last_downloaded"`
	UploadDate       time.Time  `json:"upload_date"`
	CreatedAt        time.Time  `json:"created_at"`
}

type FileValidationRequest struct {
	Filename string `json:"filename" binding:"required"`
	FileSize uint64 `json:"file_size" binding:"required,min=1"`
	MimeType string `json:"mime_type" binding:"required"`
}

type FileValidationResponse struct {
	IsValid     bool   `json:"is_valid"`
	MaxSize     uint64 `json:"max_size"`
	Category    string `json:"category"`
	Reason      string `json:"reason,omitempty"`
	AllowedTypes []string `json:"allowed_types,omitempty"`
}

type FileStatisticsResponse struct {
	TotalFiles       uint64            `json:"total_files"`
	TotalSize        uint64            `json:"total_size"`
	DuplicateFiles   uint64            `json:"duplicate_files"`
	SpaceSaved       uint64            `json:"space_saved"`
	FilesByType      map[string]uint64 `json:"files_by_type"`
	FilesByCategory  map[string]uint64 `json:"files_by_category"`
	UploadsToday     uint64            `json:"uploads_today"`
	UploadsThisWeek  uint64            `json:"uploads_this_week"`
	UploadsThisMonth uint64            `json:"uploads_this_month"`
	QuarantinedFiles uint64            `json:"quarantined_files"`
	PendingScans     uint64            `json:"pending_scans"`
}

type ArchiveBrowseRequest struct {
	EntityType     string     `json:"entity_type"`
	EntityID       *uint64    `json:"entity_id"`
	AttachmentType string     `json:"attachment_type"`
	CreatedAfter   *time.Time `json:"created_after"`
	CreatedBefore  *time.Time `json:"created_before"`
	Tags           string     `json:"tags"`
	SearchText     string     `json:"search_text"`
	Limit          int        `json:"limit"`
	Offset         int        `json:"offset"`
}

type ArchiveBrowseResponse struct {
	Attachments []*FileSummary `json:"attachments"`
	TotalCount  int64          `json:"total_count"`
	HasMore     bool           `json:"has_more"`
	NextOffset  int            `json:"next_offset"`
}

// Virus scanning related types
type VirusScanRequest struct {
	BlobID uint64 `json:"blob_id" binding:"required"`
}

type VirusScanResponse struct {
	Status       string    `json:"status"`
	ScanDate     time.Time `json:"scan_date"`
	ThreatName   string    `json:"threat_name,omitempty"`
	Quarantined  bool      `json:"quarantined"`
}

type QuarantineRequest struct {
	BlobID          uint64 `json:"blob_id" binding:"required"`
	QuarantineReason string `json:"quarantine_reason" binding:"required"`
	Notes           string `json:"notes"`
}

type QuarantineResponse struct {
	QuarantineID uint64    `json:"quarantine_id"`
	QuarantineDate time.Time `json:"quarantine_date"`
}
