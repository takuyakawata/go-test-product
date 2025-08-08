package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user entity in the domain
type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"` // Hidden from JSON serialization
	Role         string    `json:"role" db:"role"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create saves a new user to the repository
	Create(user *User) error
	// FindByEmail retrieves a user by email address
	FindByEmail(email string) (*User, error)
}

// NewUser creates a new User instance with generated ID and timestamps
func NewUser(name, email, passwordHash, role string) *User {
	now := time.Now()
	return &User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// ClearPasswordHash removes the password hash for safe serialization
func (u *User) ClearPasswordHash() *User {
	userCopy := *u
	userCopy.PasswordHash = ""
	return &userCopy
}