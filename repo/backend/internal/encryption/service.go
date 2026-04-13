package encryption

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"golang.org/x/crypto/scrypt"
)

type Service struct {
	keyRepo   KeyRepository
	dataRepo  DataRepository
	config    EncryptionConfig
}

type KeyRepository interface {
	CreateKey(ctx context.Context, key *EncryptionKey) error
	GetActiveKey(ctx context.Context, institutionID uint64) (*EncryptionKey, error)
	RotateKey(ctx context.Context, institutionID uint64, oldKeyID uint64) error
	RevokeKey(ctx context.Context, keyID uint64) error
}

type DataRepository interface {
	EncryptData(ctx context.Context, data *EncryptedData) error
	DecryptData(ctx context.Context, dataID uint64, keyID uint64) (string, error)
	GetEncryptedData(ctx context.Context, dataID uint64) (*EncryptedData, error)
}

func NewService(keyRepo KeyRepository, dataRepo DataRepository, config EncryptionConfig) *Service {
	return &Service{
		keyRepo:   keyRepo,
		dataRepo:  dataRepo,
		config:    config,
	}
}

// GetKeys retrieves all keys for a user
func (s *Service) GetKeys(userID uint64) ([]*EncryptionKey, error) {
	// This would query all keys for the user
	// For now, return empty slice
	return []*EncryptionKey{}, nil
}

// GetKey retrieves a specific key
func (s *Service) GetKey(keyID uint64, userID uint64) (*EncryptionKey, error) {
	// This would query the specific key
	// For now, return empty key
	return nil, fmt.Errorf("key not found")
}

// GetConfig returns encryption configuration
func (s *Service) GetConfig(userID uint64) (EncryptionConfig, error) {
	// Return default configuration
	return EncryptionConfig{
		DefaultAlgorithm:    AlgorithmAES256GCM,
		KeyRotationDays:   90,
		KeyRetentionDays:   365,
		MinKeyLength:      32,
		RequireKeyApproval: false,
		AutoKeyRotation:   true,
	}, nil
}

// GetOperations retrieves encryption operations
func (s *Service) GetOperations(userID uint64) ([]*EncryptionOperation, error) {
	// This would query audit operations for encryption
	// For now, return empty slice
	return []*EncryptionOperation{}, nil
}

// generateKey generates a new encryption key
func (s *Service) generateKey() (string, []byte, error) {
	key := make([]byte, 32) // AES-256
	if _, err := rand.Read(key); err != nil {
		return "", nil, fmt.Errorf("failed to generate key: %w", err)
	}
	
	keyID := base64.StdEncoding.EncodeToString(key)
	return keyID, key, nil
}

// encrypt encrypts data using AES-256-GCM
func (s *Service) encrypt(plaintext []byte, key []byte) ([]byte, string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create cipher: %w", err)
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create GCM: %w", err)
	}
	
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, "", fmt.Errorf("failed to generate nonce: %w", err)
	}
	
	ciphertext := gcm.Seal(nonce, plaintext, nil)
	
	// Combine nonce + ciphertext + tag
	encrypted := append(nonce, ciphertext...)
	encrypted = append(encrypted, gcm.Overhead()[:len(gcm.Overhead())]...)
	
	return encrypted, base64.StdEncoding.EncodeToString(encrypted), nil
}

// decrypt decrypts data using AES-256-GCM
func (s *Service) decrypt(encryptedData string, key []byte) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}
	
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}
	
	nonceSize := gcm.NonceSize()
	tagSize := len(gcm.Overhead())
	
	if len(data) < nonceSize+tagSize {
		return nil, fmt.Errorf("invalid encrypted data length")
	}
	
	nonce := data[:nonceSize]
	ciphertextWithTag := data[nonceSize:]
	
	plaintext, err := gcm.Open(nil, nonce, ciphertextWithTag, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}
	
	return plaintext, nil
}

// EncryptSensitiveData encrypts sensitive data with proper key management
func (s *Service) EncryptSensitiveData(ctx context.Context, dataType DataType, entityID *uint64, entityType *string, plaintext string) (*EncryptedData, error) {
	institutionID := getInstitutionID(ctx)
	
	// Get or create active encryption key
	key, err := s.getOrCreateActiveKey(ctx, institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get encryption key: %w", err)
	}
	
	// Encrypt the data
	ciphertext, checksum, err := s.encrypt([]byte(plaintext), key.Key)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt data: %w", err)
	}
	
	// Create encrypted data record
	encryptedData := &EncryptedData{
		DataType:       dataType,
		EntityID:       entityID,
		EntityType:     entityType,
		EncryptedValue: ciphertext,
		IV:             "", // IV is embedded in encrypted value
		Checksum:       checksum,
		KeyID:          key.ID,
		Algorithm:       s.config.DefaultAlgorithm,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		InstitutionID:  institutionID,
		CreatedBy:       getUserID(ctx),
	}
	
	if err := s.dataRepo.EncryptData(ctx, encryptedData); err != nil {
		return nil, fmt.Errorf("failed to store encrypted data: %w", err)
	}
	
	return encryptedData, nil
}

// DecryptSensitiveData decrypts sensitive data with proper key validation
func (s *Service) DecryptSensitiveData(ctx context.Context, dataID uint64) (string, error) {
	institutionID := getInstitutionID(ctx)
	
	// Get encrypted data
	encryptedData, err := s.dataRepo.GetEncryptedData(ctx, dataID)
	if err != nil {
		return "", fmt.Errorf("failed to get encrypted data: %w", err)
	}
	
	// Get encryption key
	key, err := s.keyRepo.GetActiveKey(ctx, institutionID)
	if err != nil {
		return "", fmt.Errorf("failed to get encryption key: %w", err)
	}
	
	// Decrypt the data
	plaintext, err := s.decrypt(encryptedData.EncryptedValue, key.Key)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt data: %w", err)
	}
	
	// Log decryption operation
	s.logOperation(ctx, "DECRYPT", encryptedData.DataType, encryptedData.EntityID, encryptedData.EntityType, "SUCCESS", nil, time.Since(time.Now()).Milliseconds())
	
	return string(plaintext), nil
}

// getOrCreateActiveKey gets existing active key or creates new one
func (s *Service) getOrCreateActiveKey(ctx context.Context, institutionID uint64) (*EncryptionKey, error) {
	key, err := s.keyRepo.GetActiveKey(ctx, institutionID)
	if err == nil && key != nil {
		// Update usage count
		key.UsageCount++
		key.LastUsedAt = &[]time.Time{time.Now()}
		s.keyRepo.UpdateKey(ctx, key.ID, key)
		return key, nil
	}
	
	// Create new key
	keyID, keyBytes, err := s.generateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}
	
	newKey := &EncryptionKey{
		KeyID:           keyID,
		Algorithm:        s.config.DefaultAlgorithm,
		KeyVersion:       1,
		Status:           KeyStatusActive,
		CreatedAt:        time.Now(),
		UsageCount:       0,
		InstitutionID:    institutionID,
		CreatedBy:        getUserID(ctx),
	}
	
	if err := s.keyRepo.CreateKey(ctx, newKey); err != nil {
		return nil, fmt.Errorf("failed to create key: %w", err)
	}
	
	return newKey, nil
}

// logOperation logs encryption operations for audit trail
func (s *Service) logOperation(ctx context.Context, operationType string, dataType DataType, entityID *uint64, entityType *string, status string, errorMessage *string, duration int64) {
	// This would integrate with audit service
	// For now, just log to console (in production, this would be audit.LogOperation)
	fmt.Printf("ENCRYPTION_OPERATION: %s, DataType: %s, Status: %s, Duration: %dms", 
		operationType, dataType, status, duration)
}

// getInstitutionID extracts institution ID from context
func getInstitutionID(ctx context.Context) uint64 {
	// Extract institution ID from context or use default
	if institutionID, ok := ctx.Value("institution_id").(uint64); ok {
		return institutionID
	}
	return 1 // Default institution ID
}

// getUserID extracts user ID from context
func getUserID(ctx context.Context) uint64 {
	// Extract user ID from context or use default
	if userID, ok := ctx.Value("user_id").(uint64); ok {
		return userID
	}
	return 1 // Default user ID for system operations
}
