package tests

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yoni/pharma-compliance-platform/internal/files"
)

func setupFilesTestDB(t *testing.T) *sql.DB {
	db := setupTestDB(t)
	
	// Run files migrations
	migrations := []string{
		"0008_phase8_files.sql",
	}
	
	for _, migration := range migrations {
		migrationSQL := readMigrationFile(t, migration)
		_, err := db.Exec(migrationSQL)
		require.NoError(t, err)
	}
	
	return db
}

func setupTempDirs(t *testing.T) (string, string) {
	tempDir := t.TempDir()
	storagePath := filepath.Join(tempDir, "storage")
	tempPath := filepath.Join(tempDir, "temp")
	
	err := os.MkdirAll(storagePath, 0755)
	require.NoError(t, err)
	
	err = os.MkdirAll(tempPath, 0755)
	require.NoError(t, err)
	
	return storagePath, tempPath
}

func TestFilesService_ValidateFile(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Test valid file
	req := &files.FileValidationRequest{
		Filename: "test.pdf",
		FileSize: 1024 * 1024, // 1MB
		MimeType: "application/pdf",
	}
	
	response, err := service.ValidateFile(req, 1)
	require.NoError(t, err)
	assert.True(t, response.IsValid)
	assert.Equal(t, "document", response.Category)
	assert.Greater(t, response.MaxSize, uint64(0))
	
	// Test invalid file type
	req.Filename = "test.exe"
	req.MimeType = "application/octet-stream"
	
	response, err = service.ValidateFile(req, 1)
	require.NoError(t, err)
	assert.False(t, response.IsValid)
	assert.Contains(t, response.Reason, "not allowed")
	
	// Test file too large
	req.Filename = "test.pdf"
	req.MimeType = "application/pdf"
	req.FileSize = 100 * 1024 * 1024 // 100MB
	
	response, err = service.ValidateFile(req, 1)
	require.NoError(t, err)
	assert.False(t, response.IsValid)
	assert.Contains(t, response.Reason, "exceeds maximum")
}

func TestFilesService_InitiateUpload(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	storagePath, tempPath := setupTempDirs(t)
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, storagePath, tempPath)
	
	req := &files.InitiateUploadRequest{
		OriginalFilename: "test.pdf",
		FileSize:         1024 * 1024, // 1MB
		MimeType:         "application/pdf",
		ChunkSize:        64 * 1024,   // 64KB chunks
	}
	
	response, err := service.InitiateUpload(req, 1, 1)
	require.NoError(t, err)
	assert.NotEmpty(t, response.SessionToken)
	assert.Equal(t, uint32(16), response.TotalChunks) // 1MB / 64KB = 16 chunks
	assert.Equal(t, uint32(64*1024), response.ChunkSize)
	assert.True(t, response.ExpiresAt.After(time.Now()))
}

func TestFilesService_UploadChunk(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	storagePath, tempPath := setupTempDirs(t)
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, storagePath, tempPath)
	
	// Initiate upload
	initReq := &files.InitiateUploadRequest{
		OriginalFilename: "test.pdf",
		FileSize:         1024, // 1KB
		MimeType:         "application/pdf",
		ChunkSize:        512,  // 512B chunks
	}
	
	initResp, err := service.InitiateUpload(initReq, 1, 1)
	require.NoError(t, err)
	
	// Create test chunk data
	chunkData := make([]byte, 512)
	for i := range chunkData {
		chunkData[i] = byte(i % 256)
	}
	chunkHash := fmt.Sprintf("%x", sha256.Sum256(chunkData))
	
	// Upload chunk
	req := &files.UploadChunkRequest{
		SessionToken: initResp.SessionToken,
		ChunkNumber: 1,
		ChunkHash:   chunkHash,
	}
	
	response, err := service.UploadChunk(req, chunkData)
	require.NoError(t, err)
	assert.Equal(t, uint32(1), response.ChunkNumber)
	assert.Equal(t, uint32(1), response.UploadedChunks)
	assert.Equal(t, uint32(2), response.TotalChunks)
	assert.False(t, response.IsComplete)
	
	// Upload second chunk
	chunkData2 := make([]byte, 512)
	for i := range chunkData2 {
		chunkData2[i] = byte((i + 128) % 256)
	}
	chunkHash2 := fmt.Sprintf("%x", sha256.Sum256(chunkData2))
	
	req.ChunkNumber = 2
	req.ChunkHash = chunkHash2
	response, err = service.UploadChunk(req, chunkData2)
	require.NoError(t, err)
	assert.Equal(t, uint32(2), response.UploadedChunks)
	assert.True(t, response.IsComplete)
}

func TestFilesService_CompleteUpload(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	storagePath, tempPath := setupTempDirs(t)
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, storagePath, tempPath)
	
	// Initiate and complete a small upload
	initReq := &files.InitiateUploadRequest{
		OriginalFilename: "test.txt",
		FileSize:         32,
		MimeType:         "text/plain",
		ChunkSize:        32,
	}
	
	initResp, err := service.InitiateUpload(initReq, 1, 1)
	require.NoError(t, err)
	
	// Upload single chunk
	chunkData := []byte("This is test file content")
	chunkHash := fmt.Sprintf("%x", sha256.Sum256(chunkData))
	
	chunkReq := &files.UploadChunkRequest{
		SessionToken: initResp.SessionToken,
		ChunkNumber: 1,
		ChunkHash:   chunkHash,
	}
	
	_, err = service.UploadChunk(chunkReq, chunkData)
	require.NoError(t, err)
	
	// Complete upload
	completeReq := &files.CompleteUploadRequest{
		SessionToken: initResp.SessionToken,
		SHA256Hash:  chunkHash,
	}
	
	response, err := service.CompleteUpload(completeReq)
	require.NoError(t, err)
	assert.NotZero(t, response.BlobID)
	assert.NotZero(t, response.FileReferenceID)
	assert.Equal(t, chunkHash, response.SHA256Hash)
	assert.Equal(t, uint64(32), response.FileSize)
	assert.False(t, response.IsDuplicate)
}

func TestFilesService_Deduplication(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	storagePath, tempPath := setupTempDirs(t)
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, storagePath, tempPath)
	
	// Upload first file
	initReq := &files.InitiateUploadRequest{
		OriginalFilename: "test1.txt",
		FileSize:         32,
		MimeType:         "text/plain",
		ChunkSize:        32,
	}
	
	initResp, err := service.InitiateUpload(initReq, 1, 1)
	require.NoError(t, err)
	
	chunkData := []byte("Deduplication test content")
	chunkHash := fmt.Sprintf("%x", sha256.Sum256(chunkData))
	
	chunkReq := &files.UploadChunkRequest{
		SessionToken: initResp.SessionToken,
		ChunkNumber: 1,
		ChunkHash:   chunkHash,
	}
	
	_, err = service.UploadChunk(chunkReq, chunkData)
	require.NoError(t, err)
	
	completeReq := &files.CompleteUploadRequest{
		SessionToken: initResp.SessionToken,
		SHA256Hash:  chunkHash,
	}
	
	response1, err := service.CompleteUpload(completeReq)
	require.NoError(t, err)
	assert.False(t, response1.IsDuplicate)
	
	// Upload second identical file
	initReq2 := &files.InitiateUploadRequest{
		OriginalFilename: "test2.txt",
		FileSize:         32,
		MimeType:         "text/plain",
		ChunkSize:        32,
	}
	
	initResp2, err := service.InitiateUpload(initReq2, 1, 1)
	require.NoError(t, err)
	
	chunkReq2 := &files.UploadChunkRequest{
		SessionToken: initResp2.SessionToken,
		ChunkNumber: 1,
		ChunkHash:   chunkHash,
	}
	
	_, err = service.UploadChunk(chunkReq2, chunkData)
	require.NoError(t, err)
	
	completeReq2 := &files.CompleteUploadRequest{
		SessionToken: initResp2.SessionToken,
		SHA256Hash:  chunkHash,
	}
	
	response2, err := service.CompleteUpload(completeReq2)
	require.NoError(t, err)
	assert.True(t, response2.IsDuplicate)
	assert.Equal(t, response1.BlobID, response2.BlobID) // Same blob ID due to deduplication
}

func TestFilesService_CreateFileReference(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Create a blob first
	blob := &files.FileBlob{
		SHA256Hash:       "testhash123",
		FileSize:         1024,
		MimeType:         "application/pdf",
		OriginalFilename: "test.pdf",
		StoragePath:      "test/path.pdf",
		UploadedBy:       1,
		VirusScanStatus:  "clean",
	}
	
	err := repo.CreateFileBlob(blob)
	require.NoError(t, err)
	
	// Create file reference
	req := &files.CreateFileReferenceRequest{
		BlobID:        blob.ID,
		EntityType:    "candidate",
		EntityID:      1,
		ReferenceType: "resume",
		ReferenceName: "John Doe Resume",
		Description:   "Resume for John Doe",
		IsPublic:      false,
	}
	
	ref, err := service.CreateFileReference(req, 1)
	require.NoError(t, err)
	assert.NotZero(t, ref.ID)
	assert.Equal(t, blob.ID, ref.BlobID)
	assert.Equal(t, req.EntityType, ref.EntityType)
	assert.Equal(t, req.EntityID, ref.EntityID)
	assert.Equal(t, req.ReferenceType, ref.ReferenceType)
}

func TestFilesService_CreateAttachmentIndex(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Create blob and reference
	blob := &files.FileBlob{
		SHA256Hash:       "testhash123",
		FileSize:         1024,
		MimeType:         "application/pdf",
		OriginalFilename: "test.pdf",
		StoragePath:      "test/path.pdf",
		UploadedBy:       1,
		VirusScanStatus:  "clean",
	}
	
	err := repo.CreateFileBlob(blob)
	require.NoError(t, err)
	
	ref := &files.FileReference{
		BlobID:        blob.ID,
		EntityType:    "candidate",
		EntityID:      1,
		ReferenceType: "resume",
		CreatedBy:     1,
	}
	
	err = repo.CreateFileReference(ref)
	require.NoError(t, err)
	
	// Create attachment index
	req := &files.CreateAttachmentIndexRequest{
		FileReferenceID: ref.ID,
		AttachmentType:  "resume",
		EntityType:      "candidate",
		EntityID:        1,
		DisplayName:     "Resume - John Doe",
		Description:     "Professional resume",
		Tags:            "resume,professional",
		Metadata:        `{"pages": 3, "format": "PDF"}`,
		IsPrimary:       true,
		SortOrder:       1,
	}
	
	index, err := service.CreateAttachmentIndex(req, 1)
	require.NoError(t, err)
	assert.NotZero(t, index.ID)
	assert.Equal(t, ref.ID, index.FileReferenceID)
	assert.Equal(t, req.AttachmentType, index.AttachmentType)
	assert.Equal(t, req.IsPrimary, index.IsPrimary)
}

func TestFilesService_SearchFiles(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Create test data
	for i := 0; i < 10; i++ {
		blob := &files.FileBlob{
			SHA256Hash:       fmt.Sprintf("hash%d", i),
			FileSize:         uint64(1024 * (i + 1)),
			MimeType:         "application/pdf",
			OriginalFilename: fmt.Sprintf("test%d.pdf", i),
			StoragePath:      fmt.Sprintf("test/path%d.pdf", i),
			UploadedBy:       1,
			VirusScanStatus:  "clean",
		}
		
		err := repo.CreateFileBlob(blob)
		require.NoError(t, err)
		
		ref := &files.FileReference{
			BlobID:        blob.ID,
			EntityType:    "candidate",
			EntityID:      1,
			ReferenceType: "resume",
			CreatedBy:     1,
		}
		
		err = repo.CreateFileReference(ref)
		require.NoError(t, err)
		
		index := &files.AttachmentIndex{
			FileReferenceID: ref.ID,
			AttachmentType:  "resume",
			EntityType:      "candidate",
			EntityID:        1,
			DisplayName:     fmt.Sprintf("Resume %d", i),
			CreatedBy:       1,
		}
		
		err = repo.CreateAttachmentIndex(index)
		require.NoError(t, err)
	}
	
	// Search files
	req := &files.FileSearchRequest{
		EntityType: "candidate",
		EntityID:   uint64Ptr(1),
	}
	
	response, err := service.SearchFiles(req, 5, 0)
	require.NoError(t, err)
	assert.Len(t, response.Files, 5)
	assert.Equal(t, int64(10), response.TotalCount)
	assert.True(t, response.HasMore)
	assert.Equal(t, 5, response.NextOffset)
	
	// Search with text filter
	req.SearchText = "Resume 1"
	response, err = service.SearchFiles(req, 10, 0)
	require.NoError(t, err)
	assert.Greater(t, len(response.Files), 0)
}

func TestFilesService_GetEntityAttachments(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Create test data
	blob := &files.FileBlob{
		SHA256Hash:       "testhash123",
		FileSize:         1024,
		MimeType:         "application/pdf",
		OriginalFilename: "test.pdf",
		StoragePath:      "test/path.pdf",
		UploadedBy:       1,
		VirusScanStatus:  "clean",
	}
	
	err := repo.CreateFileBlob(blob)
	require.NoError(t, err)
	
	ref := &files.FileReference{
		BlobID:        blob.ID,
		EntityType:    "candidate",
		EntityID:      1,
		ReferenceType: "resume",
		CreatedBy:     1,
	}
	
	err = repo.CreateFileReference(ref)
	require.NoError(t, err)
	
	// Create multiple attachments
	for i := 0; i < 3; i++ {
		index := &files.AttachmentIndex{
			FileReferenceID: ref.ID,
			AttachmentType:  fmt.Sprintf("type%d", i),
			EntityType:      "candidate",
			EntityID:        1,
			DisplayName:     fmt.Sprintf("Attachment %d", i),
			CreatedBy:       1,
			SortOrder:       i,
		}
		
		err = repo.CreateAttachmentIndex(index)
		require.NoError(t, err)
	}
	
	// Get attachments
	attachments, err := service.GetEntityAttachments("candidate", 1, "")
	require.NoError(t, err)
	assert.Len(t, attachments, 3)
	
	// Get attachments by type
	attachments, err = service.GetEntityAttachments("candidate", 1, "type1")
	require.NoError(t, err)
	assert.Len(t, attachments, 1)
	assert.Equal(t, "type1", attachments[0].AttachmentType)
}

func TestFilesService_ScanFile(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Create a blob
	blob := &files.FileBlob{
		SHA256Hash:       "testhash123",
		FileSize:         1024,
		MimeType:         "application/pdf",
		OriginalFilename: "test.pdf",
		StoragePath:      "test/path.pdf",
		UploadedBy:       1,
		VirusScanStatus:  "pending",
	}
	
	err := repo.CreateFileBlob(blob)
	require.NoError(t, err)
	
	// Scan file
	response, err := service.ScanFile(blob.ID)
	require.NoError(t, err)
	assert.Equal(t, "clean", response.Status)
	assert.False(t, response.Quarantined)
	assert.Empty(t, response.ThreatName)
	
	// Check blob was updated
	updatedBlob, err := repo.GetFileBlob(blob.ID)
	require.NoError(t, err)
	assert.Equal(t, "clean", updatedBlob.VirusScanStatus)
	assert.NotNil(t, updatedBlob.VirusScanDate)
}

func TestFilesService_QuarantineFile(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Create a blob
	blob := &files.FileBlob{
		SHA256Hash:       "testhash123",
		FileSize:         1024,
		MimeType:         "application/pdf",
		OriginalFilename: "test.pdf",
		StoragePath:      "test/path.pdf",
		UploadedBy:       1,
		VirusScanStatus:  "clean",
	}
	
	err := repo.CreateFileBlob(blob)
	require.NoError(t, err)
	
	// Quarantine file
	req := &files.QuarantineRequest{
		BlobID:           blob.ID,
		QuarantineReason: "Suspicious content detected",
		Notes:            "Manual quarantine for testing",
	}
	
	response, err := service.QuarantineFile(req, 1)
	require.NoError(t, err)
	assert.NotZero(t, response.QuarantineID)
	assert.NotNil(t, response.QuarantineDate)
	
	// Check blob was quarantined
	updatedBlob, err := repo.GetFileBlob(blob.ID)
	require.NoError(t, err)
	assert.Equal(t, "infected", updatedBlob.VirusScanStatus)
	assert.True(t, updatedBlob.Quarantine)
	
	// Check quarantine record
	quarantine, err := repo.GetFileQuarantine(blob.ID)
	require.NoError(t, err)
	assert.Equal(t, blob.ID, quarantine.BlobID)
	assert.Equal(t, req.QuarantineReason, quarantine.QuarantineReason)
	assert.Equal(t, uint64(1), quarantine.QuarantinedBy)
}

func TestFilesService_GetFileStatistics(t *testing.T) {
	db := setupFilesTestDB(t)
	defer db.Close()
	
	repo := files.NewRepository(db)
	service := files.NewEnhancedService(repo, "", "")
	
	// Create test data
	for i := 0; i < 5; i++ {
		blob := &files.FileBlob{
			SHA256Hash:       fmt.Sprintf("hash%d", i),
			FileSize:         uint64(1024 * (i + 1)),
			MimeType:         "application/pdf",
			OriginalFilename: fmt.Sprintf("test%d.pdf", i),
			StoragePath:      fmt.Sprintf("test/path%d.pdf", i),
			UploadedBy:       1,
			VirusScanStatus:  "clean",
		}
		
		err := repo.CreateFileBlob(blob)
		require.NoError(t, err)
		
		ref := &files.FileReference{
			BlobID:        blob.ID,
			EntityType:    "candidate",
			EntityID:      1,
			ReferenceType: "resume",
			CreatedBy:     1,
		}
		
		err = repo.CreateFileReference(ref)
		require.NoError(t, err)
	}
	
	// Get statistics
	stats, err := service.GetFileStatistics(1)
	require.NoError(t, err)
	assert.Greater(t, stats.TotalFiles, uint64(0))
	assert.Greater(t, stats.TotalSize, uint64(0))
	assert.NotNil(t, stats.FilesByType)
	assert.NotNil(t, stats.FilesByCategory)
}

// Helper functions
func uint64Ptr(u uint64) *uint64 {
	return &u
}
