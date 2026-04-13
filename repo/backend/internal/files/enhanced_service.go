package files

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type EnhancedService struct {
	repo *Repository
	storagePath string
	tempPath string
}

func NewEnhancedService(repo *Repository, storagePath, tempPath string) *EnhancedService {
	return &EnhancedService{
		repo: repo,
		storagePath: storagePath,
		tempPath: tempPath,
	}
}

// File Validation
func (s *EnhancedService) ValidateFile(req *FileValidationRequest, institutionID uint64) (*FileValidationResponse, error) {
	// Extract file extension
	extension := strings.ToLower(filepath.Ext(req.Filename))
	if extension != "" {
		extension = extension[1:] // Remove the dot
	}
	
	// Check whitelist
	whitelist, err := s.repo.GetFileWhitelist(&institutionID, extension)
	if err != nil {
		return &FileValidationResponse{
			IsValid: false,
			Reason:  "File type not allowed",
		}, nil
	}
	
	// Check file size
	if req.FileSize > whitelist.MaxSize {
		return &FileValidationResponse{
			IsValid: false,
			MaxSize: whitelist.MaxSize,
			Reason:  fmt.Sprintf("File size exceeds maximum allowed size of %d bytes", whitelist.MaxSize),
		}, nil
	}
	
	// Check MIME type
	if req.MimeType != whitelist.MimeType {
		return &FileValidationResponse{
			IsValid: false,
			Reason:  fmt.Sprintf("MIME type %s does not match expected type %s", req.MimeType, whitelist.MimeType),
		}, nil
	}
	
	return &FileValidationResponse{
		IsValid:   true,
		MaxSize:   whitelist.MaxSize,
		Category:  whitelist.Category,
	}, nil
}

// Upload Session Management
func (s *EnhancedService) InitiateUpload(req *InitiateUploadRequest, institutionID, userID uint64) (*InitiateUploadResponse, error) {
	// Validate file first
	validationReq := &FileValidationRequest{
		Filename: req.OriginalFilename,
		FileSize: req.FileSize,
		MimeType: req.MimeType,
	}
	
	validationResp, err := s.ValidateFile(validationReq, institutionID)
	if err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}
	
	if !validationResp.IsValid {
		return nil, fmt.Errorf("file validation failed: %s", validationResp.Reason)
	}
	
	// Set default chunk size if not provided
	chunkSize := req.ChunkSize
	if chunkSize == 0 {
		chunkSize = 1024 * 1024 // 1MB default
	}
	
	// Calculate total chunks
	totalChunks := uint32((req.FileSize + uint64(chunkSize) - 1) / uint64(chunkSize))
	
	// Generate session token
	sessionToken := s.generateSessionToken(userID, req.OriginalFilename)
	
	// Create upload session
	session := &UploadSession{
		SessionToken:     sessionToken,
		InstitutionID:    institutionID,
		UserID:           userID,
		OriginalFilename: req.OriginalFilename,
		FileSize:         req.FileSize,
		MimeType:         req.MimeType,
		ChunkSize:        chunkSize,
		TotalChunks:      totalChunks,
		Status:           "initiated",
		ExpiresAt:        time.Now().Add(24 * time.Hour), // 24 hour expiry
	}
	
	if err := s.repo.CreateUploadSession(session); err != nil {
		return nil, fmt.Errorf("failed to create upload session: %w", err)
	}
	
	return &InitiateUploadResponse{
		SessionToken: sessionToken,
		TotalChunks: totalChunks,
		ChunkSize:   chunkSize,
		ExpiresAt:   session.ExpiresAt,
	}, nil
}

func (s *EnhancedService) UploadChunk(req *UploadChunkRequest, chunkData []byte) (*UploadChunkResponse, error) {
	// Get upload session
	session, err := s.repo.GetUploadSession(req.SessionToken)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired upload session: %w", err)
	}
	
	// Validate chunk number
	if req.ChunkNumber < 1 || req.ChunkNumber > session.TotalChunks {
		return nil, fmt.Errorf("invalid chunk number: %d", req.ChunkNumber)
	}
	
	// Check if chunk already exists
	existingChunk, err := s.repo.GetUploadChunk(session.ID, req.ChunkNumber)
	if err == nil {
		// Chunk already exists, verify hash
		if existingChunk.ChunkHash != req.ChunkHash {
			return nil, fmt.Errorf("chunk hash mismatch")
		}
		return &UploadChunkResponse{
			ChunkNumber:    req.ChunkNumber,
			UploadedChunks: session.UploadedChunks,
			TotalChunks:    session.TotalChunks,
			IsComplete:     session.UploadedChunks == session.TotalChunks,
		}, nil
	}
	
	// Verify chunk hash
	calculatedHash := fmt.Sprintf("%x", sha256.Sum256(chunkData))
	if calculatedHash != req.ChunkHash {
		return nil, fmt.Errorf("chunk hash verification failed")
	}
	
	// Create temporary file path
	tempPath := filepath.Join(s.tempPath, fmt.Sprintf("chunk_%d_%d", session.ID, req.ChunkNumber))
	
	// Write chunk to temporary storage
	if err := os.WriteFile(tempPath, chunkData, 0644); err != nil {
		return nil, fmt.Errorf("failed to write chunk: %w", err)
	}
	
	// Create chunk record
	chunk := &UploadChunk{
		SessionID:   session.ID,
		ChunkNumber: req.ChunkNumber,
		ChunkHash:   req.ChunkHash,
		ChunkSize:   uint32(len(chunkData)),
		TempPath:    tempPath,
	}
	
	if err := s.repo.CreateUploadChunk(chunk); err != nil {
		// Clean up temp file on error
		os.Remove(tempPath)
		return nil, fmt.Errorf("failed to create chunk record: %w", err)
	}
	
	// Update session progress
	session.UploadedChunks++
	if err := s.repo.UpdateUploadSessionProgress(session.ID, session.UploadedChunks); err != nil {
		return nil, fmt.Errorf("failed to update session progress: %w", err)
	}
	
	isComplete := session.UploadedChunks == session.TotalChunks
	
	return &UploadChunkResponse{
		ChunkNumber:    req.ChunkNumber,
		UploadedChunks: session.UploadedChunks,
		TotalChunks:    session.TotalChunks,
		IsComplete:     isComplete,
	}, nil
}

func (s *EnhancedService) CompleteUpload(req *CompleteUploadRequest) (*CompleteUploadResponse, error) {
	// Get upload session
	session, err := s.repo.GetUploadSession(req.SessionToken)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired upload session: %w", err)
	}
	
	if session.Status != "uploading" && session.UploadedChunks < session.TotalChunks {
		return nil, fmt.Errorf("upload not complete")
	}
	
	// Get all chunks
	chunks, err := s.repo.GetUploadSessionChunks(session.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get upload chunks: %w", err)
	}
	
	// Verify all chunks are present
	if len(chunks) != int(session.TotalChunks) {
		return nil, fmt.Errorf("missing chunks")
	}
	
	// Assemble file and calculate hash
	tempFilePath := filepath.Join(s.tempPath, fmt.Sprintf("complete_%d", session.ID))
	file, err := os.Create(tempFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer file.Close()
	defer os.Remove(tempFilePath)
	
	hasher := sha256.New()
	for _, chunk := range chunks {
		chunkFile, err := os.Open(chunk.TempPath)
		if err != nil {
			return nil, fmt.Errorf("failed to open chunk file: %w", err)
		}
		
		if _, err := io.Copy(io.MultiWriter(file, hasher), chunkFile); err != nil {
			chunkFile.Close()
			return nil, fmt.Errorf("failed to write chunk: %w", err)
		}
		chunkFile.Close()
		
		// Clean up chunk file
		os.Remove(chunk.TempPath)
	}
	
	// Verify final hash
	calculatedHash := fmt.Sprintf("%x", hasher.Sum(nil))
	if calculatedHash != req.SHA256Hash {
		return nil, fmt.Errorf("file hash verification failed")
	}
	
	// Check for existing blob (deduplication)
	existingBlob, err := s.repo.GetFileBlobByHash(calculatedHash)
	isDuplicate := err == nil
	
	var blob *FileBlob
	if isDuplicate {
		blob = existingBlob
	} else {
		// Create storage path
		storagePath := s.generateStoragePath(calculatedHash, session.OriginalFilename)
		
		// Move temporary file to final storage
		finalPath := filepath.Join(s.storagePath, storagePath)
		if err := os.MkdirAll(filepath.Dir(finalPath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create storage directory: %w", err)
		}
		
		if err := os.Rename(tempFilePath, finalPath); err != nil {
			return nil, fmt.Errorf("failed to move file to storage: %w", err)
		}
		
		// Create blob record
		blob = &FileBlob{
			SHA256Hash:       calculatedHash,
			FileSize:         session.FileSize,
			MimeType:         session.MimeType,
			OriginalFilename: session.OriginalFilename,
			StoragePath:      storagePath,
			UploadedBy:       session.UserID,
			IsEncrypted:      false,
			VirusScanStatus:  "pending",
		}
		
		if err := s.repo.CreateFileBlob(blob); err != nil {
			// Try to move file back to temp for cleanup
			os.Rename(finalPath, tempFilePath)
			return nil, fmt.Errorf("failed to create file blob: %w", err)
		}
	}
	
	// Create file reference
	ref := &FileReference{
		BlobID:        blob.ID,
		EntityType:    "upload_session", // Will be updated when attached to entity
		EntityID:      session.ID,
		ReferenceType: "upload",
		ReferenceName: session.OriginalFilename,
		CreatedBy:     session.UserID,
	}
	
	if err := s.repo.CreateFileReference(ref); err != nil {
		return nil, fmt.Errorf("failed to create file reference: %w", err)
	}
	
	// Complete upload session
	if err := s.repo.CompleteUploadSession(session.ID, blob.ID, calculatedHash); err != nil {
		return nil, fmt.Errorf("failed to complete upload session: %w", err)
	}
	
	return &CompleteUploadResponse{
		BlobID:          blob.ID,
		FileReferenceID: ref.ID,
		SHA256Hash:      calculatedHash,
		FileSize:        session.FileSize,
		IsDuplicate:     isDuplicate,
	}, nil
}

// File Reference Management
func (s *EnhancedService) CreateFileReference(req *CreateFileReferenceRequest, userID uint64) (*FileReference, error) {
	// Verify blob exists
	_, err := s.repo.GetFileBlob(req.BlobID)
	if err != nil {
		return nil, fmt.Errorf("file blob not found: %w", err)
	}
	
	ref := &FileReference{
		BlobID:        req.BlobID,
		EntityType:    req.EntityType,
		EntityID:      req.EntityID,
		ReferenceType: req.ReferenceType,
		ReferenceName: req.ReferenceName,
		Description:   req.Description,
		IsPublic:      req.IsPublic,
		ExpiresAt:     req.ExpiresAt,
		CreatedBy:     userID,
	}
	
	if err := s.repo.CreateFileReference(ref); err != nil {
		return nil, fmt.Errorf("failed to create file reference: %w", err)
	}
	
	return ref, nil
}

// Attachment Index Management
func (s *EnhancedService) CreateAttachmentIndex(req *CreateAttachmentIndexRequest, userID uint64) (*AttachmentIndex, error) {
	// Verify file reference exists
	_, err := s.repo.GetFileReference(req.FileReferenceID)
	if err != nil {
		return nil, fmt.Errorf("file reference not found: %w", err)
	}
	
	// If this is marked as primary, unmark other primary attachments
	if req.IsPrimary {
		// This would require additional repository method to update primary status
	}
	
	index := &AttachmentIndex{
		FileReferenceID: req.FileReferenceID,
		AttachmentType:  req.AttachmentType,
		EntityType:      req.EntityType,
		EntityID:        req.EntityID,
		DisplayName:     req.DisplayName,
		Description:     req.Description,
		Tags:            req.Tags,
		Metadata:        req.Metadata,
		IsPrimary:       req.IsPrimary,
		SortOrder:       req.SortOrder,
		CreatedBy:       userID,
	}
	
	if err := s.repo.CreateAttachmentIndex(index); err != nil {
		return nil, fmt.Errorf("failed to create attachment index: %w", err)
	}
	
	return index, nil
}

// File Search and Browsing
func (s *EnhancedService) SearchFiles(req *FileSearchRequest, limit, offset int) (*FileSearchResponse, error) {
	summaries, totalCount, err := s.repo.SearchFileReferences(req, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search files: %w", err)
	}
	
	hasMore := int64(offset+limit) < totalCount
	nextOffset := offset + limit
	
	return &FileSearchResponse{
		Files:      summaries,
		TotalCount: totalCount,
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}, nil
}

func (s *EnhancedService) BrowseArchive(req *ArchiveBrowseRequest) (*ArchiveBrowseResponse, error) {
	searchReq := &FileSearchRequest{
		EntityType:     req.EntityType,
		EntityID:       req.EntityID,
		AttachmentType: req.AttachmentType,
		CreatedAfter:   req.CreatedAfter,
		CreatedBefore:  req.CreatedBefore,
		Tags:           req.Tags,
		SearchText:     req.SearchText,
	}
	
	limit := req.Limit
	if limit == 0 {
		limit = 50
	}
	
	response, err := s.SearchFiles(searchReq, limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to browse archive: %w", err)
	}
	
	return &ArchiveBrowseResponse{
		Attachments: response.Files,
		TotalCount:  response.TotalCount,
		HasMore:     response.HasMore,
		NextOffset:  response.NextOffset,
	}, nil
}

func (s *EnhancedService) GetEntityAttachments(entityType string, entityID uint64, attachmentType string) ([]*AttachmentIndex, error) {
	return s.repo.GetEntityAttachments(entityType, entityID, attachmentType)
}

// File Access and Download
func (s *EnhancedService) GetFileForDownload(referenceID uint64, userID uint64) (*FileBlob, *FileReference, error) {
	// Get file reference
	ref, err := s.repo.GetFileReference(referenceID)
	if err != nil {
		return nil, nil, fmt.Errorf("file reference not found: %w", err)
	}
	
	// Check if file is quarantined
	blob, err := s.repo.GetFileBlob(ref.BlobID)
	if err != nil {
		return nil, nil, fmt.Errorf("file blob not found: %w", err)
	}
	
	if blob.Quarantine {
		return nil, nil, fmt.Errorf("file is quarantined")
	}
	
	// Check expiry
	if ref.ExpiresAt != nil && ref.ExpiresAt.Before(time.Now()) {
		return nil, nil, fmt.Errorf("file has expired")
	}
	
	// Update access counts
	s.repo.UpdateFileBlobAccess(blob.ID)
	s.repo.UpdateFileReferenceDownload(referenceID)
	
	// Log access
	log := &FileAccessLog{
		BlobID:      blob.ID,
		ReferenceID: &referenceID,
		UserID:      userID,
		Action:      "download",
	}
	s.repo.CreateFileAccessLog(log)
	
	return blob, ref, nil
}

// Virus Scanning
func (s *EnhancedService) ScanFile(blobID uint64) (*VirusScanResponse, error) {
	_, err := s.repo.GetFileBlob(blobID)
	if err != nil {
		return nil, fmt.Errorf("file blob not found: %w", err)
	}
	
	// In a real implementation, this would integrate with antivirus software
	// For now, we'll simulate a clean scan
	status := "clean"
	scanDate := time.Now()
	threatName := ""
	quarantined := false
	
	// Update blob status
	if err := s.repo.UpdateVirusScanStatus(blobID, status, threatName); err != nil {
		return nil, fmt.Errorf("failed to update virus scan status: %w", err)
	}
	
	return &VirusScanResponse{
		Status:      status,
		ScanDate:    scanDate,
		ThreatName:  threatName,
		Quarantined: quarantined,
	}, nil
}

func (s *EnhancedService) QuarantineFile(req *QuarantineRequest, userID uint64) (*QuarantineResponse, error) {
	// Verify blob exists
	_, err := s.repo.GetFileBlob(req.BlobID)
	if err != nil {
		return nil, fmt.Errorf("file blob not found: %w", err)
	}
	
	// Create quarantine record
	quarantine := &FileQuarantine{
		BlobID:           req.BlobID,
		QuarantineReason: req.QuarantineReason,
		QuarantinedBy:    userID,
		Notes:            req.Notes,
	}
	
	if err := s.repo.CreateFileQuarantine(quarantine); err != nil {
		return nil, fmt.Errorf("failed to create quarantine record: %w", err)
	}
	
	// Update blob status
	if err := s.repo.UpdateVirusScanStatus(req.BlobID, "infected", req.QuarantineReason); err != nil {
		return nil, fmt.Errorf("failed to update blob quarantine status: %w", err)
	}
	
	return &QuarantineResponse{
		QuarantineID:   quarantine.ID,
		QuarantineDate: quarantine.QuarantineDate,
	}, nil
}

// Statistics
func (s *EnhancedService) GetFileStatistics(institutionID uint64) (*FileStatisticsResponse, error) {
	return s.repo.GetFileStatistics(institutionID)
}

// Helper functions
func (s *EnhancedService) generateSessionToken(userID uint64, filename string) string {
	data := fmt.Sprintf("%d_%s_%d", userID, filename, time.Now().UnixNano())
	return fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
}

func (s *EnhancedService) generateStoragePath(hash string, filename string) string {
	// Use first 2 characters of hash for directory structure
	dir1 := hash[:2]
	dir2 := hash[2:4]
	ext := filepath.Ext(filename)
	return filepath.Join(dir1, dir2, hash+ext)
}
