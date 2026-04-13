package files

import (
	"database/sql"
	"fmt"
	"strings"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// File Blob Operations
func (r *Repository) CreateFileBlob(blob *FileBlob) error {
	query := `
		INSERT INTO file_blobs (sha256_hash, file_size, mime_type, original_filename, 
			storage_path, uploaded_by, is_encrypted, encryption_key_id, virus_scan_status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, blob.SHA256Hash, blob.FileSize, blob.MimeType,
		blob.OriginalFilename, blob.StoragePath, blob.UploadedBy, blob.IsEncrypted,
		blob.EncryptionKeyID, blob.VirusScanStatus)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	blob.ID = uint64(id)
	return nil
}

func (r *Repository) GetFileBlob(id uint64) (*FileBlob, error) {
	query := `
		SELECT id, sha256_hash, file_size, mime_type, original_filename, storage_path,
			upload_date, uploaded_by, is_encrypted, encryption_key_id, virus_scan_status,
			virus_scan_date, quarantine, access_count, last_accessed, created_at
		FROM file_blobs 
		WHERE id = ?
	`
	
	blob := &FileBlob{}
	err := r.db.QueryRow(query, id).Scan(
		&blob.ID, &blob.SHA256Hash, &blob.FileSize, &blob.MimeType, &blob.OriginalFilename,
		&blob.StoragePath, &blob.UploadDate, &blob.UploadedBy, &blob.IsEncrypted,
		&blob.EncryptionKeyID, &blob.VirusScanStatus, &blob.VirusScanDate, &blob.Quarantine,
		&blob.AccessCount, &blob.LastAccessed, &blob.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return blob, nil
}

func (r *Repository) GetFileBlobByHash(hash string) (*FileBlob, error) {
	query := `
		SELECT id, sha256_hash, file_size, mime_type, original_filename, storage_path,
			upload_date, uploaded_by, is_encrypted, encryption_key_id, virus_scan_status,
			virus_scan_date, quarantine, access_count, last_accessed, created_at
		FROM file_blobs 
		WHERE sha256_hash = ?
	`
	
	blob := &FileBlob{}
	err := r.db.QueryRow(query, hash).Scan(
		&blob.ID, &blob.SHA256Hash, &blob.FileSize, &blob.MimeType, &blob.OriginalFilename,
		&blob.StoragePath, &blob.UploadDate, &blob.UploadedBy, &blob.IsEncrypted,
		&blob.EncryptionKeyID, &blob.VirusScanStatus, &blob.VirusScanDate, &blob.Quarantine,
		&blob.AccessCount, &blob.LastAccessed, &blob.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return blob, nil
}

func (r *Repository) UpdateFileBlobAccess(id uint64) error {
	query := `
		UPDATE file_blobs 
		SET access_count = access_count + 1, last_accessed = CURRENT_TIMESTAMP 
		WHERE id = ?
	`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *Repository) UpdateVirusScanStatus(id uint64, status string, threatName string) error {
	query := `
		UPDATE file_blobs 
		SET virus_scan_status = ?, virus_scan_date = CURRENT_TIMESTAMP, quarantine = ?
		WHERE id = ?
	`
	quarantine := status == "infected"
	_, err := r.db.Exec(query, status, quarantine, id)
	return err
}

// File Reference Operations
func (r *Repository) CreateFileReference(ref *FileReference) error {
	query := `
		INSERT INTO file_references (blob_id, entity_type, entity_id, reference_type,
			reference_name, description, is_public, expires_at, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, ref.BlobID, ref.EntityType, ref.EntityID,
		ref.ReferenceType, ref.ReferenceName, ref.Description, ref.IsPublic,
		ref.ExpiresAt, ref.CreatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	ref.ID = uint64(id)
	return nil
}

func (r *Repository) GetFileReference(id uint64) (*FileReference, error) {
	query := `
		SELECT id, blob_id, entity_type, entity_id, reference_type, reference_name,
			description, is_public, download_count, last_downloaded, expires_at,
			created_by, created_at
		FROM file_references 
		WHERE id = ?
	`
	
	ref := &FileReference{}
	err := r.db.QueryRow(query, id).Scan(
		&ref.ID, &ref.BlobID, &ref.EntityType, &ref.EntityID, &ref.ReferenceType,
		&ref.ReferenceName, &ref.Description, &ref.IsPublic, &ref.DownloadCount,
		&ref.LastDownloaded, &ref.ExpiresAt, &ref.CreatedBy, &ref.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return ref, nil
}

func (r *Repository) UpdateFileReferenceDownload(id uint64) error {
	query := `
		UPDATE file_references 
		SET download_count = download_count + 1, last_downloaded = CURRENT_TIMESTAMP 
		WHERE id = ?
	`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *Repository) SearchFileReferences(req *FileSearchRequest, limit, offset int) ([]*FileSummary, int64, error) {
	whereConditions := []string{}
	args := []interface{}{}
	
	if req.EntityType != "" {
		whereConditions = append(whereConditions, "fr.entity_type = ?")
		args = append(args, req.EntityType)
	}
	if req.EntityID != nil {
		whereConditions = append(whereConditions, "fr.entity_id = ?")
		args = append(args, *req.EntityID)
	}
	if req.AttachmentType != "" {
		whereConditions = append(whereConditions, "ai.attachment_type = ?")
		args = append(args, req.AttachmentType)
	}
	if req.MimeType != "" {
		whereConditions = append(whereConditions, "fb.mime_type = ?")
		args = append(args, req.MimeType)
	}
	if req.Tags != "" {
		whereConditions = append(whereConditions, "ai.tags LIKE ?")
		args = append(args, "%"+req.Tags+"%")
	}
	if req.CreatedAfter != nil {
		whereConditions = append(whereConditions, "ai.created_at >= ?")
		args = append(args, *req.CreatedAfter)
	}
	if req.CreatedBefore != nil {
		whereConditions = append(whereConditions, "ai.created_at <= ?")
		args = append(args, *req.CreatedBefore)
	}
	if req.MinSize != nil {
		whereConditions = append(whereConditions, "fb.file_size >= ?")
		args = append(args, *req.MinSize)
	}
	if req.MaxSize != nil {
		whereConditions = append(whereConditions, "fb.file_size <= ?")
		args = append(args, *req.MaxSize)
	}
	if req.SearchText != "" {
		whereConditions = append(whereConditions, "(fb.original_filename LIKE ? OR ai.display_name LIKE ? OR ai.description LIKE ?)")
		args = append(args, "%"+req.SearchText+"%", "%"+req.SearchText+"%", "%"+req.SearchText+"%")
	}
	if req.IsPublic != nil {
		whereConditions = append(whereConditions, "fr.is_public = ?")
		args = append(args, *req.IsPublic)
	}
	
	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + strings.Join(whereConditions, " AND ")
	}
	
	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM file_references fr
		LEFT JOIN file_blobs fb ON fr.blob_id = fb.id
		LEFT JOIN attachment_indexes ai ON fr.id = ai.file_reference_id
		%s
	`, whereClause)
	
	var totalCount int64
	err := r.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}
	
	// Get files
	query := fmt.Sprintf(`
		SELECT 
			fr.id as reference_id, fb.id as blob_id, fr.entity_type, fr.entity_id,
			fb.sha256_hash, fb.original_filename, fb.file_size, fb.mime_type,
			ai.attachment_type, ai.display_name, ai.description, ai.tags, ai.is_primary,
			fr.is_public, fr.download_count, fr.last_downloaded, fb.upload_date,
			ai.created_at
		FROM file_references fr
		LEFT JOIN file_blobs fb ON fr.blob_id = fb.id
		LEFT JOIN attachment_indexes ai ON fr.id = ai.file_reference_id
		%s
		ORDER BY ai.created_at DESC, fr.created_at DESC
		LIMIT ? OFFSET ?
	`, whereClause)
	
	args = append(args, limit, offset)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var summaries []*FileSummary
	for rows.Next() {
		summary := &FileSummary{}
		err := rows.Scan(
			&summary.ReferenceID, &summary.BlobID, &summary.EntityType, &summary.EntityID,
			&summary.SHA256Hash, &summary.OriginalFilename, &summary.FileSize, &summary.MimeType,
			&summary.AttachmentType, &summary.DisplayName, &summary.Description, &summary.Tags,
			&summary.IsPrimary, &summary.IsPublic, &summary.DownloadCount, &summary.LastDownloaded,
			&summary.UploadDate, &summary.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		summaries = append(summaries, summary)
	}
	
	return summaries, totalCount, nil
}

// Upload Session Operations
func (r *Repository) CreateUploadSession(session *UploadSession) error {
	query := `
		INSERT INTO upload_sessions (session_token, institution_id, user_id, original_filename,
			file_size, mime_type, chunk_size, total_chunks, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, session.SessionToken, session.InstitutionID, session.UserID,
		session.OriginalFilename, session.FileSize, session.MimeType, session.ChunkSize,
		session.TotalChunks, session.ExpiresAt)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	session.ID = uint64(id)
	return nil
}

func (r *Repository) GetUploadSession(token string) (*UploadSession, error) {
	query := `
		SELECT id, session_token, institution_id, user_id, original_filename, file_size,
			mime_type, chunk_size, total_chunks, uploaded_chunks, sha256_hash, status,
			error_message, blob_id, created_at, updated_at, expires_at
		FROM upload_sessions 
		WHERE session_token = ? AND expires_at > NOW()
	`
	
	session := &UploadSession{}
	err := r.db.QueryRow(query, token).Scan(
		&session.ID, &session.SessionToken, &session.InstitutionID, &session.UserID,
		&session.OriginalFilename, &session.FileSize, &session.MimeType, &session.ChunkSize,
		&session.TotalChunks, &session.UploadedChunks, &session.SHA256Hash, &session.Status,
		&session.ErrorMessage, &session.BlobID, &session.CreatedAt, &session.UpdatedAt,
		&session.ExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (r *Repository) UpdateUploadSessionProgress(sessionID uint64, uploadedChunks uint32) error {
	query := `
		UPDATE upload_sessions 
		SET uploaded_chunks = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`
	_, err := r.db.Exec(query, uploadedChunks, sessionID)
	return err
}

func (r *Repository) CompleteUploadSession(sessionID uint64, blobID uint64, hash string) error {
	query := `
		UPDATE upload_sessions 
		SET status = 'completed', blob_id = ?, sha256_hash = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`
	_, err := r.db.Exec(query, blobID, hash, sessionID)
	return err
}

func (r *Repository) FailUploadSession(sessionID uint64, errorMessage string) error {
	query := `
		UPDATE upload_sessions 
		SET status = 'failed', error_message = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`
	_, err := r.db.Exec(query, errorMessage, sessionID)
	return err
}

// Upload Chunk Operations
func (r *Repository) CreateUploadChunk(chunk *UploadChunk) error {
	query := `
		INSERT INTO upload_chunks (session_id, chunk_number, chunk_hash, chunk_size, temp_path)
		VALUES (?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, chunk.SessionID, chunk.ChunkNumber, chunk.ChunkHash,
		chunk.ChunkSize, chunk.TempPath)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	chunk.ID = uint64(id)
	return nil
}

func (r *Repository) GetUploadChunk(sessionID uint64, chunkNumber uint32) (*UploadChunk, error) {
	query := `
		SELECT id, session_id, chunk_number, chunk_hash, chunk_size, temp_path, uploaded_at
		FROM upload_chunks 
		WHERE session_id = ? AND chunk_number = ?
	`
	
	chunk := &UploadChunk{}
	err := r.db.QueryRow(query, sessionID, chunkNumber).Scan(
		&chunk.ID, &chunk.SessionID, &chunk.ChunkNumber, &chunk.ChunkHash,
		&chunk.ChunkSize, &chunk.TempPath, &chunk.UploadedAt,
	)
	if err != nil {
		return nil, err
	}
	return chunk, nil
}

func (r *Repository) GetUploadSessionChunks(sessionID uint64) ([]*UploadChunk, error) {
	query := `
		SELECT id, session_id, chunk_number, chunk_hash, chunk_size, temp_path, uploaded_at
		FROM upload_chunks 
		WHERE session_id = ? 
		ORDER BY chunk_number
	`
	
	rows, err := r.db.Query(query, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var chunks []*UploadChunk
	for rows.Next() {
		chunk := &UploadChunk{}
		err := rows.Scan(
			&chunk.ID, &chunk.SessionID, &chunk.ChunkNumber, &chunk.ChunkHash,
			&chunk.ChunkSize, &chunk.TempPath, &chunk.UploadedAt,
		)
		if err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}
	
	return chunks, nil
}

// Attachment Index Operations
func (r *Repository) CreateAttachmentIndex(index *AttachmentIndex) error {
	query := `
		INSERT INTO attachment_indexes (file_reference_id, attachment_type, entity_type,
			entity_id, display_name, description, tags, metadata, is_primary, sort_order, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, index.FileReferenceID, index.AttachmentType, index.EntityType,
		index.EntityID, index.DisplayName, index.Description, index.Tags, index.Metadata,
		index.IsPrimary, index.SortOrder, index.CreatedBy)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	index.ID = uint64(id)
	return nil
}

func (r *Repository) GetEntityAttachments(entityType string, entityID uint64, attachmentType string) ([]*AttachmentIndex, error) {
	query := `
		SELECT id, file_reference_id, attachment_type, entity_type, entity_id, display_name,
			description, tags, metadata, is_primary, sort_order, created_by, created_at, updated_at
		FROM attachment_indexes 
		WHERE entity_type = ? AND entity_id = ?
	`
	args := []interface{}{entityType, entityID}
	
	if attachmentType != "" {
		query += " AND attachment_type = ?"
		args = append(args, attachmentType)
	}
	
	query += " ORDER BY sort_order ASC, created_at DESC"
	
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var attachments []*AttachmentIndex
	for rows.Next() {
		attachment := &AttachmentIndex{}
		err := rows.Scan(
			&attachment.ID, &attachment.FileReferenceID, &attachment.AttachmentType,
			&attachment.EntityType, &attachment.EntityID, &attachment.DisplayName,
			&attachment.Description, &attachment.Tags, &attachment.Metadata,
			&attachment.IsPrimary, &attachment.SortOrder, &attachment.CreatedBy,
			&attachment.CreatedAt, &attachment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		attachments = append(attachments, attachment)
	}
	
	return attachments, nil
}

// File Whitelist Operations
func (r *Repository) GetFileWhitelist(institutionID *uint64, extension string) (*FileWhitelist, error) {
	query := `
		SELECT id, institution_id, extension, mime_type, category, max_size, is_active, description
		FROM file_whitelist 
		WHERE (institution_id = ? OR institution_id IS NULL) AND extension = ? AND is_active = true
		ORDER BY institution_id DESC
		LIMIT 1
	`
	
	whitelist := &FileWhitelist{}
	err := r.db.QueryRow(query, institutionID, extension).Scan(
		&whitelist.ID, &whitelist.InstitutionID, &whitelist.Extension, &whitelist.MimeType,
		&whitelist.Category, &whitelist.MaxSize, &whitelist.IsActive, &whitelist.Description,
	)
	if err != nil {
		return nil, err
	}
	return whitelist, nil
}

func (r *Repository) GetAllFileWhitelist(institutionID *uint64) ([]*FileWhitelist, error) {
	query := `
		SELECT id, institution_id, extension, mime_type, category, max_size, is_active, description
		FROM file_whitelist 
		WHERE (institution_id = ? OR institution_id IS NULL) AND is_active = true
		ORDER BY institution_id DESC, extension
	`
	
	var args []interface{}
	if institutionID != nil {
		args = append(args, *institutionID)
	} else {
		args = append(args, nil)
	}
	
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var whitelists []*FileWhitelist
	for rows.Next() {
		wl := &FileWhitelist{}
		err := rows.Scan(
			&wl.ID, &wl.InstitutionID, &wl.Extension, &wl.MimeType,
			&wl.Category, &wl.MaxSize, &wl.IsActive, &wl.Description,
		)
		if err != nil {
			return nil, err
		}
		whitelists = append(whitelists, wl)
	}
	
	return whitelists, nil
}

// File Access Log Operations
func (r *Repository) CreateFileAccessLog(log *FileAccessLog) error {
	query := `
		INSERT INTO file_access_logs (blob_id, reference_id, user_id, action, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, log.BlobID, log.ReferenceID, log.UserID, log.Action,
		log.IPAddress, log.UserAgent)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	log.ID = uint64(id)
	return nil
}

// File Quarantine Operations
func (r *Repository) CreateFileQuarantine(quarantine *FileQuarantine) error {
	query := `
		INSERT INTO file_quarantine (blob_id, quarantine_reason, quarantined_by, notes)
		VALUES (?, ?, ?, ?)
	`
	
	result, err := r.db.Exec(query, quarantine.BlobID, quarantine.QuarantineReason,
		quarantine.QuarantinedBy, quarantine.Notes)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	quarantine.ID = uint64(id)
	return nil
}

func (r *Repository) GetFileQuarantine(blobID uint64) (*FileQuarantine, error) {
	query := `
		SELECT id, blob_id, quarantine_reason, quarantine_date, quarantined_by,
			release_date, released_by, notes
		FROM file_quarantine 
		WHERE blob_id = ?
	`
	
	quarantine := &FileQuarantine{}
	err := r.db.QueryRow(query, blobID).Scan(
		&quarantine.ID, &quarantine.BlobID, &quarantine.QuarantineReason,
		&quarantine.QuarantineDate, &quarantine.QuarantinedBy, &quarantine.ReleaseDate,
		&quarantine.ReleasedBy, &quarantine.Notes,
	)
	if err != nil {
		return nil, err
	}
	return quarantine, nil
}

// Statistics Operations
func (r *Repository) GetFileStatistics(institutionID uint64) (*FileStatisticsResponse, error) {
	stats := &FileStatisticsResponse{
		FilesByType:     make(map[string]uint64),
		FilesByCategory: make(map[string]uint64),
	}
	
	// Total files and size
	err := r.db.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(file_size), 0) 
		FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fr.entity_type IN ('candidate', 'client', 'supplier', 'case') 
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
	`, institutionID).Scan(&stats.TotalFiles, &stats.TotalSize)
	if err != nil {
		return nil, err
	}
	
	// Duplicate files (same hash)
	err = r.db.QueryRow(`
		SELECT COUNT(*) - COUNT(DISTINCT fb.sha256_hash)
		FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
	`, institutionID).Scan(&stats.DuplicateFiles)
	if err != nil {
		return nil, err
	}
	
	// Space saved by deduplication
	err = r.db.QueryRow(`
		SELECT COALESCE(SUM(file_size - MIN(file_size)), 0)
		FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
		GROUP BY sha256_hash
		HAVING COUNT(*) > 1
	`, institutionID).Scan(&stats.SpaceSaved)
	if err != nil {
		stats.SpaceSaved = 0 // Handle case with no duplicates
	}
	
	// Files by type
	rows, err := r.db.Query(`
		SELECT fb.mime_type, COUNT(*)
		FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
		GROUP BY fb.mime_type
	`, institutionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var mimeType string
		var count uint64
		if err := rows.Scan(&mimeType, &count); err != nil {
			return nil, err
		}
		stats.FilesByType[mimeType] = count
	}
	
	// Files by category (using whitelist)
	rows, err = r.db.Query(`
		SELECT COALESCE(wl.category, 'other'), COUNT(*)
		FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		LEFT JOIN file_whitelist wl ON SUBSTRING_INDEX(fb.original_filename, '.', -1) = wl.extension
		WHERE fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
		GROUP BY COALESCE(wl.category, 'other')
	`, institutionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var category string
		var count uint64
		if err := rows.Scan(&category, &count); err != nil {
			return nil, err
		}
		stats.FilesByCategory[category] = count
	}
	
	// Recent uploads
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE DATE(fb.upload_date) = CURDATE()
		AND fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
	`, institutionID).Scan(&stats.UploadsToday)
	if err != nil {
		return nil, err
	}
	
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fb.upload_date >= DATE_SUB(NOW(), INTERVAL 7 DAY)
		AND fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
	`, institutionID).Scan(&stats.UploadsThisWeek)
	if err != nil {
		return nil, err
	}
	
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fb.upload_date >= DATE_SUB(NOW(), INTERVAL 30 DAY)
		AND fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
	`, institutionID).Scan(&stats.UploadsThisMonth)
	if err != nil {
		return nil, err
	}
	
	// Quarantined and pending scans
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fb.quarantine = true
		AND fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
	`, institutionID).Scan(&stats.QuarantinedFiles)
	if err != nil {
		return nil, err
	}
	
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM file_blobs fb
		JOIN file_references fr ON fb.id = fr.blob_id
		WHERE fb.virus_scan_status = 'pending'
		AND fr.entity_type IN ('candidate', 'client', 'supplier', 'case')
		AND fr.created_by IN (SELECT id FROM users WHERE institution_id = ?)
	`, institutionID).Scan(&stats.PendingScans)
	if err != nil {
		return nil, err
	}
	
	return stats, nil
}
