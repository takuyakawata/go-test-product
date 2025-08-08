package datastore

import (
	"database/sql"
	"errors"

	"academic-blockchain-service/internal/domain"

	"github.com/jmoiron/sqlx"
)

// userRepository implements domain.UserRepository interface
type userRepository struct {
	db *sqlx.DB
}

// NewUserRepository creates a new user repository implementation
func NewUserRepository(db *sqlx.DB) domain.UserRepository {
	return &userRepository{
		db: db,
	}
}

// Create inserts a new user into the database
func (r *userRepository) Create(user *domain.User) error {
	query := `
		INSERT INTO users (id, name, email, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.Exec(
		query,
		user.ID,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

// FindByEmail retrieves a user by email address
func (r *userRepository) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	query := `
		SELECT id, name, email, password_hash, role, created_at, updated_at
		FROM users
		WHERE email = $1`

	err := r.db.Get(&user, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// User not found, return nil without error
			return nil, nil
		}
		// Database error
		return nil, err
	}

	return &user, nil
}