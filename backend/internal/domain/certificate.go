package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Certificate represents a certificate entity in the domain
type Certificate struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	IssuerID       uuid.UUID       `json:"issuer_id" db:"issuer_id"`
	OwnerID        uuid.UUID       `json:"owner_id" db:"owner_id"`
	Type           string          `json:"type" db:"type"`
	Content        json.RawMessage `json:"content" db:"content"`
	IssuedAt       time.Time       `json:"issued_at" db:"issued_at"`
	BlockchainTxID string          `json:"blockchain_tx_id" db:"blockchain_tx_id"`
	BlockHeight    int64           `json:"block_height" db:"block_height"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

// CertificateRepository defines the interface for certificate data operations
type CertificateRepository interface {
	// Create saves a new certificate to the repository
	Create(cert *Certificate) error
	// FindByIssuerID retrieves all certificates issued by a specific issuer
	FindByIssuerID(issuerID uuid.UUID) ([]*Certificate, error)
	// FindByID retrieves a certificate by its ID
	FindByID(id uuid.UUID) (*Certificate, error)
	// FindByOwnerID retrieves all certificates owned by a specific user
	FindByOwnerID(ownerID uuid.UUID) ([]*Certificate, error)
}

// NewCertificate creates a new Certificate instance
func NewCertificate(issuerID, ownerID uuid.UUID, certType string, content json.RawMessage, issuedAt time.Time, blockchainTxID string, blockHeight int64) *Certificate {
	return &Certificate{
		ID:             uuid.New(),
		IssuerID:       issuerID,
		OwnerID:        ownerID,
		Type:           certType,
		Content:        content,
		IssuedAt:       issuedAt,
		BlockchainTxID: blockchainTxID,
		BlockHeight:    blockHeight,
		CreatedAt:      time.Now(),
	}
}

// CertificateWithIssuer represents a certificate with issuer information
type CertificateWithIssuer struct {
	*Certificate
	IssuerName string `json:"issuer_name"`
}

// CertificateWithOwner represents a certificate with owner information
type CertificateWithOwner struct {
	*Certificate
	OwnerName string `json:"owner_name"`
}
