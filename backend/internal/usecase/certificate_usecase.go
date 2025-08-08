package usecase

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"academic-blockchain-service/internal/domain"

	"github.com/google/uuid"
)

var (
	// ErrCertificateNotFound is returned when a certificate is not found
	ErrCertificateNotFound = errors.New("certificate not found")
	// ErrUnauthorized is returned when user is not authorized to perform action
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden is returned when user tries to access a resource they don't own
	ErrForbidden = errors.New("forbidden")
)

// CertificateUsecase handles certificate related business logic
type CertificateUsecase struct {
	certificateRepo domain.CertificateRepository
	userRepo        domain.UserRepository
}

// NewCertificateUsecase creates a new CertificateUsecase instance
func NewCertificateUsecase(certificateRepo domain.CertificateRepository, userRepo domain.UserRepository) *CertificateUsecase {
	return &CertificateUsecase{
		certificateRepo: certificateRepo,
		userRepo:        userRepo,
	}
}

// CreateCertificateRequest represents the request to create a certificate
type CreateCertificateRequest struct {
	OwnerID   uuid.UUID       `json:"owner_id" validate:"required"`
	Type      string          `json:"type" validate:"required"`
	Content   json.RawMessage `json:"content" validate:"required"`
	IssuedAt  time.Time       `json:"issued_at"`
}

// CreateCertificate creates a new certificate
func (uc *CertificateUsecase) CreateCertificate(issuerID uuid.UUID, req CreateCertificateRequest) (*domain.Certificate, error) {
	// Validate issuer exists and is a school
	// TODO: Validate that issuer exists and has school role
	// For now, we'll skip the issuer validation since we need FindByID method in UserRepository
	
	// Validate owner exists
	// TODO: Validate that owner exists and is a student
	
	// Set issued date to now if not provided
	if req.IssuedAt.IsZero() {
		req.IssuedAt = time.Now()
	}

	// Mock blockchain interaction
	// In real implementation, this would interact with blockchain node
	blockchainTxID, blockHeight, err := uc.mockBlockchainSubmission(req.Content)
	if err != nil {
		return nil, fmt.Errorf("blockchain submission failed: %w", err)
	}

	// Create certificate instance
	certificate := domain.NewCertificate(
		issuerID,
		req.OwnerID,
		req.Type,
		req.Content,
		req.IssuedAt,
		blockchainTxID,
		blockHeight,
	)

	// Save to repository
	if err := uc.certificateRepo.Create(certificate); err != nil {
		return nil, fmt.Errorf("failed to save certificate: %w", err)
	}

	return certificate, nil
}

// GetCertificatesByIssuer retrieves all certificates issued by a specific issuer
func (uc *CertificateUsecase) GetCertificatesByIssuer(issuerID uuid.UUID) ([]*domain.Certificate, error) {
	certificates, err := uc.certificateRepo.FindByIssuerID(issuerID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve certificates: %w", err)
	}

	return certificates, nil
}

// GetCertificatesByOwner retrieves all certificates owned by a specific user
func (uc *CertificateUsecase) GetCertificatesByOwner(ownerID uuid.UUID) ([]*domain.Certificate, error) {
	certificates, err := uc.certificateRepo.FindByOwnerID(ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve certificates: %w", err)
	}

	return certificates, nil
}

// GetCertificateByID retrieves a certificate by its ID
func (uc *CertificateUsecase) GetCertificateByID(id uuid.UUID) (*domain.Certificate, error) {
	certificate, err := uc.certificateRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve certificate: %w", err)
	}

	if certificate == nil {
		return nil, ErrCertificateNotFound
	}

	return certificate, nil
}

// GetCertificateByIDForOwner retrieves a certificate by its ID and verifies ownership
func (uc *CertificateUsecase) GetCertificateByIDForOwner(certificateID uuid.UUID, ownerID uuid.UUID) (*domain.Certificate, error) {
	certificate, err := uc.certificateRepo.FindByID(certificateID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve certificate: %w", err)
	}

	if certificate == nil {
		return nil, ErrCertificateNotFound
	}

	// Verify that the certificate belongs to the requesting user
	if certificate.OwnerID != ownerID {
		return nil, ErrForbidden
	}

	return certificate, nil
}

// mockBlockchainSubmission simulates blockchain interaction
// In real implementation, this would:
// 1. Calculate hash of certificate content
// 2. Submit transaction to blockchain node
// 3. Wait for confirmation
// 4. Return transaction ID and block height
func (uc *CertificateUsecase) mockBlockchainSubmission(content json.RawMessage) (string, int64, error) {
	// Calculate content hash
	hash := sha256.Sum256(content)
	contentHash := hex.EncodeToString(hash[:])

	// Mock transaction ID (in real implementation, this would come from blockchain)
	txID := fmt.Sprintf("tx_%s", contentHash[:16])
	
	// Mock block height (in real implementation, this would come from blockchain)
	blockHeight := int64(1000 + time.Now().Unix()%1000) // Mock increasing block height

	// Simulate processing time
	time.Sleep(10 * time.Millisecond)

	return txID, blockHeight, nil
}