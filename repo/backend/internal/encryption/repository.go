package encryption

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type keyRepository struct {
	db *sql.DB
}

type dataRepository struct {
	db *sql.DB
}

func NewKeyRepository(db *sql.DB) KeyRepository {
	return keyRepository{db: db}
}

func NewDataRepository(db *sql.DB) DataRepository {
	return dataRepository{db: db}
}

// CreateKey creates a new encryption key
func (r *keyRepository) CreateKey(ctx context.Context, key *EncryptionKey) error {
	query := `
		INSERT INTO encryption_keys (
			key_id, algorithm, key_version, status, created_at, expires_at, 
			usage_count, institution_id, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.ExecContext(ctx, query,
		key.KeyID, key.Algorithm, key.KeyVersion, key.Status,
		key.CreatedAt, key.ExpiresAt, key.UsageCount,
		key.InstitutionID, key.CreatedBy,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create encryption key: %w", err)
	}
	
	return nil
}

// GetActiveKey retrieves the active encryption key for an institution
func (r *keyRepository) GetActiveKey(ctx context.Context, institutionID uint64) (*EncryptionKey, error) {
	query := `
		SELECT id, key_id, algorithm, key_version, status, created_at, expires_at,
			   usage_count, institution_id, created_by, last_used_at
		FROM encryption_keys 
		WHERE institution_id = ? AND status = 'ACTIVE'
		ORDER BY created_at DESC 
		LIMIT 1
	`
	
	var key EncryptionKey
	var lastUsedAt *time.Time
	
	err := r.db.QueryRowContext(ctx, query, institutionID).Scan(
		&key.ID, &key.KeyID, &key.Algorithm, &key.KeyVersion,
		&key.Status, &key.CreatedAt, &key.ExpiresAt, &key.UsageCount,
		&key.InstitutionID, &key.CreatedBy, &lastUsedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get active key: %w", err)
	}
	
	key.LastUsedAt = lastUsedAt
	return &key, nil
}

// UpdateKey updates an existing encryption key
func (r *keyRepository) UpdateKey(ctx context.Context, keyID uint64, key *EncryptionKey) error {
	query := `
		UPDATE encryption_keys 
		SET usage_count = ?, last_used_at = ?, status = ?
		WHERE id = ?
	`
	
	_, err := r.db.ExecContext(ctx, query, key.UsageCount, key.LastUsedAt, key.Status, keyID)
	if err != nil {
		return fmt.Errorf("failed to update encryption key: %w", err)
	}
	
	return nil
}

// RevokeKey revokes an encryption key
func (r *keyRepository) RevokeKey(ctx context.Context, keyID uint64) error {
	query := `
		UPDATE encryption_keys 
		SET status = 'REVOKED'
		WHERE id = ?
	`
	
	_, err := r.db.ExecContext(ctx, query, keyID)
	if err != nil {
		return fmt.Errorf("failed to revoke encryption key: %w", err)
	}
	
	return nil
}

// RotateKey creates a new key and revokes the old one
func (r *keyRepository) RotateKey(ctx context.Context, institutionID uint64, oldKeyID uint64) error {
	// Start transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	
	// Create new key
	newKeyID, newKeyBytes, err := generateKey()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to generate new key: %w", err)
	}
	
	newKey := &EncryptionKey{
		KeyID:           newKeyID,
		Algorithm:        "AES-256-GCM",
		KeyVersion:      1,
		Status:          "ACTIVE",
		CreatedAt:        time.Now(),
		UsageCount:      0,
		InstitutionID:    institutionID,
		CreatedBy:        1, // System user
	}
	
	if err := r.createKeyInTx(tx, newKey); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to create new key: %w", err)
	}
	
	// Revoke old key
	if err := r.revokeKeyInTx(tx, oldKeyID); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to revoke old key: %w", err)
	}
	
	return tx.Commit()
}

// createKeyInTx creates a key within a transaction
func (r *keyRepository) createKeyInTx(tx *sql.Tx, key *EncryptionKey) error {
	query := `
		INSERT INTO encryption_keys (
			key_id, algorithm, key_version, status, created_at, expires_at, 
			usage_count, institution_id, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := tx.ExecContext(context.Background(), query,
		key.KeyID, key.Algorithm, key.KeyVersion, key.Status,
		key.CreatedAt, key.ExpiresAt, key.UsageCount,
		key.InstitutionID, key.CreatedBy,
	)
	
	return err
}

// revokeKeyInTx revokes a key within a transaction
func (r *keyRepository) revokeKeyInTx(tx *sql.Tx, keyID uint64) error {
	query := `
		UPDATE encryption_keys 
		SET status = 'REVOKED'
		WHERE id = ?
	`
	
	_, err := tx.ExecContext(context.Background(), query, keyID)
	return err
}

// EncryptData stores encrypted data
func (r *dataRepository) EncryptData(ctx context.Context, data *EncryptedData) error {
	query := `
		INSERT INTO encrypted_data (
			data_type, entity_id, entity_type, encrypted_value, iv, key_id, 
			algorithm, checksum, created_at, updated_at, expires_at, institution_id, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.ExecContext(ctx, query,
		data.DataType, data.EntityID, data.EntityType, data.EncryptedValue,
		data.IV, data.KeyID, data.Algorithm, data.Checksum,
		data.CreatedAt, data.UpdatedAt, data.ExpiresAt,
		data.InstitutionID, data.CreatedBy,
	)
	
	if err != nil {
		return fmt.Errorf("failed to store encrypted data: %w", err)
	}
	
	return nil
}

// GetEncryptedData retrieves encrypted data
func (r *dataRepository) GetEncryptedData(ctx context.Context, dataID uint64) (*EncryptedData, error) {
	query := `
		SELECT id, data_type, entity_id, entity_type, encrypted_value, iv, key_id,
			   algorithm, checksum, created_at, updated_at, expires_at, institution_id, created_by
		FROM encrypted_data 
		WHERE id = ?
	`
	
	var data EncryptedData
	err := r.db.QueryRowContext(ctx, query, dataID).Scan(
		&data.ID, &data.DataType, &data.EntityID, &data.EntityType,
		&data.EncryptedValue, &data.IV, &data.KeyID,
		&data.Algorithm, &data.Checksum,
		&data.CreatedAt, &data.UpdatedAt, &data.ExpiresAt,
		&data.InstitutionID, &data.CreatedBy,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get encrypted data: %w", err)
	}
	
	return &data, nil
}
