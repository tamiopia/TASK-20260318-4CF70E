package files

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/yoni/pharma-compliance-platform/internal/auth"
)

var (
	ErrSessionNotFound = errors.New("upload session not found")
	ErrChunkMissing    = errors.New("missing chunks before commit")
)

type Service struct {
	db          *sql.DB
	storageRoot string
}

func NewService(db *sql.DB, storageRoot string) *Service {
	if storageRoot == "" {
		storageRoot = "./storage"
	}
	os.MkdirAll(filepath.Join(storageRoot, "temp"), 0755)
	os.MkdirAll(filepath.Join(storageRoot, "uploads"), 0755)

	return &Service{db: db, storageRoot: storageRoot}
}


func (s *Service) CreateSession(ctx context.Context, user *auth.SessionUser, fileName string, totalSize int64, totalChunks int, mimeType string) (*UploadSession, error) {
	sessionToken := uuid.New().String()
	query := `INSERT INTO upload_sessions (session_token, institution_id, user_id, original_filename, file_size, mime_type, total_chunks, status, created_by) VALUES (?, 1, ?, ?, ?, ?, ?, 'initiated', ?)`
	_, err := s.db.ExecContext(ctx, query, sessionToken, user.ID, fileName, totalSize, mimeType, totalChunks, user.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to create upload session: %w", err)
	}

	return &UploadSession{
		SessionToken:    sessionToken,
		InstitutionID:   1,
		UserID:          uint64(user.ID),
		OriginalFilename: fileName,
		FileSize:        uint64(totalSize),
		MimeType:        mimeType,
		TotalChunks:     uint32(totalChunks),
		UploadedChunks:  0,
		Status:          "initiated",
	}, nil
}

func (s *Service) SaveChunk(ctx context.Context, sessionID string, chunkIndex int, data []byte) error {
	chunkPath := filepath.Join(s.storageRoot, "temp", fmt.Sprintf("%s_%d", sessionID, chunkIndex))
	if err := os.WriteFile(chunkPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write chunk to disk: %w", err)
	}

	query := `INSERT INTO upload_chunks (session_id, chunk_index, chunk_size) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE chunk_size = ?`
	_, err := s.db.ExecContext(ctx, query, sessionID, chunkIndex, len(data), len(data))
	if err != nil {
		return fmt.Errorf("failed to log chunk in db: %w", err)
	}

	return nil
}

func (s *Service) CommitSession(ctx context.Context, user *auth.SessionUser, sessionID string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var totalChunks int
	var expectedSize int64
	var mimeType string
	err = tx.QueryRowContext(ctx, "SELECT total_chunks, total_size, mime_type FROM upload_sessions WHERE id = ?", sessionID).Scan(&totalChunks, &expectedSize, &mimeType)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrSessionNotFound
		}
		return 0, err
	}

	var savedChunks int
	err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM upload_chunks WHERE session_id = ?", sessionID).Scan(&savedChunks)
	if err != nil {
		return 0, err
	}
	if savedChunks < totalChunks {
		return 0, ErrChunkMissing
	}

	mergedPath := filepath.Join(s.storageRoot, "temp", fmt.Sprintf("%s_merged", sessionID))
	outFile, err := os.Create(mergedPath)
	if err != nil {
		return 0, fmt.Errorf("failed to create merged file: %w", err)
	}
	defer outFile.Close()

	hasher := sha256.New()
	multiWriter := io.MultiWriter(outFile, hasher)

	for i := 0; i < totalChunks; i++ {
		chunkPath := filepath.Join(s.storageRoot, "temp", fmt.Sprintf("%s_%d", sessionID, i))
		chunkData, err := os.ReadFile(chunkPath)
		if err != nil {
			return 0, fmt.Errorf("missing chunk file %d: %w", i, err)
		}
		if _, err := multiWriter.Write(chunkData); err != nil {
			return 0, fmt.Errorf("failed to append chunk: %w", err)
		}
	}
	outFile.Close()

	hashHex := hex.EncodeToString(hasher.Sum(nil))

	var existingBlobID int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM file_blobs WHERE hash = ?", hashHex).Scan(&existingBlobID)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}

	if existingBlobID > 0 {
		os.Remove(mergedPath)
		_, _ = tx.ExecContext(ctx, "UPDATE upload_sessions SET status = 'committed' WHERE id = ?", sessionID)
		if err := tx.Commit(); err != nil {
			return 0, err
		}
		s.cleanupTempChunks(sessionID, totalChunks)
		return existingBlobID, nil
	}

	finalPath := filepath.Join(s.storageRoot, "uploads", hashHex)
	if err := os.Rename(mergedPath, finalPath); err != nil {
		return 0, fmt.Errorf("failed to move merged file to uploads: %w", err)
	}

	res, err := tx.ExecContext(ctx, "INSERT INTO file_blobs (hash, size, mime_type) VALUES (?, ?, ?)", hashHex, expectedSize, mimeType)
	if err != nil {
		return 0, err
	}
	newBlobID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	_, _ = tx.ExecContext(ctx, "UPDATE upload_sessions SET status = 'committed' WHERE id = ?", sessionID)

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	s.cleanupTempChunks(sessionID, totalChunks)
	return newBlobID, nil
}

func (s *Service) cleanupTempChunks(sessionID string, totalChunks int) {
	for i := 0; i < totalChunks; i++ {
		os.Remove(filepath.Join(s.storageRoot, "temp", fmt.Sprintf("%s_%d", sessionID, i)))
	}
}

func (s *Service) CreateReference(ctx context.Context, user *auth.SessionUser, blobID int64, entityType string, entityID int64, fileName string) (int64, error) {
	query := `INSERT INTO file_references (blob_id, entity_type, entity_id, file_name, created_by) VALUES (?, ?, ?, ?, ?)`
	res, err := s.db.ExecContext(ctx, query, blobID, entityType, entityID, fileName, user.Username)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
