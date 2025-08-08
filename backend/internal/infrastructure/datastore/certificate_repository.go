package datastore

import (
	"database/sql"
	"errors"

	"academic-blockchain-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// certificateRepository implements domain.CertificateRepository interface
type certificateRepository struct {
	db *sqlx.DB
}

// NewCertificateRepository creates a new certificate repository implementation
func NewCertificateRepository(db *sqlx.DB) domain.CertificateRepository {
	return &certificateRepository{
		db: db,
	}
}

// Create inserts a new certificate into the database
func (r *certificateRepository) Create(cert *domain.Certificate) error {
	query := `
		INSERT INTO certificates (
			id, issuer_id, owner_id, type, content, issued_at, 
			blockchain_tx_id, block_height, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(
		query,
		cert.ID,
		cert.IssuerID,
		cert.OwnerID,
		cert.Type,
		cert.Content,
		cert.IssuedAt,
		cert.BlockchainTxID,
		cert.BlockHeight,
		cert.CreatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

// FindByIssuerID retrieves all certificates issued by a specific issuer
func (r *certificateRepository) FindByIssuerID(issuerID uuid.UUID) ([]*domain.Certificate, error) {
	var certificates []*domain.Certificate
	query := `
		SELECT 
			id, issuer_id, owner_id, type, content, issued_at,
			blockchain_tx_id, block_height, created_at
		FROM certificates
		WHERE issuer_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, issuerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		cert := &domain.Certificate{}
		err := rows.Scan(
			&cert.ID,
			&cert.IssuerID,
			&cert.OwnerID,
			&cert.Type,
			&cert.Content,
			&cert.IssuedAt,
			&cert.BlockchainTxID,
			&cert.BlockHeight,
			&cert.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		certificates = append(certificates, cert)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return certificates, nil
}

// FindByID retrieves a certificate by its ID
func (r *certificateRepository) FindByID(id uuid.UUID) (*domain.Certificate, error) {
	var cert domain.Certificate
	query := `
		SELECT 
			id, issuer_id, owner_id, type, content, issued_at,
			blockchain_tx_id, block_height, created_at
		FROM certificates
		WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&cert.ID,
		&cert.IssuerID,
		&cert.OwnerID,
		&cert.Type,
		&cert.Content,
		&cert.IssuedAt,
		&cert.BlockchainTxID,
		&cert.BlockHeight,
		&cert.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Certificate not found, return nil without error
			return nil, nil
		}
		// Database error
		return nil, err
	}

	return &cert, nil
}

// FindByOwnerID retrieves all certificates owned by a specific user
func (r *certificateRepository) FindByOwnerID(ownerID uuid.UUID) ([]*domain.Certificate, error) {
	var certificates []*domain.Certificate
	query := `
		SELECT 
			id, issuer_id, owner_id, type, content, issued_at,
			blockchain_tx_id, block_height, created_at
		FROM certificates
		WHERE owner_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		cert := &domain.Certificate{}
		err := rows.Scan(
			&cert.ID,
			&cert.IssuerID,
			&cert.OwnerID,
			&cert.Type,
			&cert.Content,
			&cert.IssuedAt,
			&cert.BlockchainTxID,
			&cert.BlockHeight,
			&cert.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		certificates = append(certificates, cert)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return certificates, nil
}