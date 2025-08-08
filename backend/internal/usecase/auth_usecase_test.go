package usecase

import (
	"errors"
	"testing"

	"academic-blockchain-service/internal/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockUserRepository implements domain.UserRepository for testing
type MockUserRepository struct {
	users                []domain.User
	findByEmailResult    *domain.User
	findByEmailError     error
	createError          error
	createCalled         bool
	findByEmailCalled    bool
	lastEmailSearched    string
	lastUserCreated      *domain.User
}

func (m *MockUserRepository) Create(user *domain.User) error {
	m.createCalled = true
	m.lastUserCreated = user
	if m.createError != nil {
		return m.createError
	}
	m.users = append(m.users, *user)
	return nil
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	m.findByEmailCalled = true
	m.lastEmailSearched = email
	if m.findByEmailError != nil {
		return nil, m.findByEmailError
	}
	return m.findByEmailResult, nil
}

func (m *MockUserRepository) Reset() {
	m.users = []domain.User{}
	m.findByEmailResult = nil
	m.findByEmailError = nil
	m.createError = nil
	m.createCalled = false
	m.findByEmailCalled = false
	m.lastEmailSearched = ""
	m.lastUserCreated = nil
}

func TestAuthUsecase_Register(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Setup
		mockRepo := &MockUserRepository{}
		mockRepo.Reset()
		usecase := NewAuthUsecase(mockRepo)

		// Test data
		name := "Tokyo University"
		email := "admin@tokyo-uni.ac.jp"
		password := "securepassword123"
		role := "school"

		// Execute
		user, err := usecase.Register(name, email, password, role)

		// Assertions
		require.NoError(t, err)
		require.NotNil(t, user)

		assert.Equal(t, name, user.Name)
		assert.Equal(t, email, user.Email)
		assert.Equal(t, role, user.Role)
		assert.NotEqual(t, uuid.Nil, user.ID)
		assert.Empty(t, user.PasswordHash) // Should be cleared for security
		assert.False(t, user.CreatedAt.IsZero())
		assert.False(t, user.UpdatedAt.IsZero())

		// Verify repository interactions
		assert.True(t, mockRepo.findByEmailCalled)
		assert.Equal(t, email, mockRepo.lastEmailSearched)
		assert.True(t, mockRepo.createCalled)
		assert.NotNil(t, mockRepo.lastUserCreated)
		assert.NotEmpty(t, mockRepo.lastUserCreated.PasswordHash) // Should be hashed in repository
	})

	t.Run("email_already_exists", func(t *testing.T) {
		// Setup
		mockRepo := &MockUserRepository{}
		mockRepo.Reset()
		
		// Set existing user
		existingUser := &domain.User{
			ID:    uuid.New(),
			Email: "admin@tokyo-uni.ac.jp",
		}
		mockRepo.findByEmailResult = existingUser
		
		usecase := NewAuthUsecase(mockRepo)

		// Execute
		user, err := usecase.Register("Tokyo University", "admin@tokyo-uni.ac.jp", "password123", "school")

		// Assertions
		require.Error(t, err)
		assert.Equal(t, ErrEmailAlreadyExists, err)
		assert.Nil(t, user)
		assert.False(t, mockRepo.createCalled)
	})

	t.Run("invalid_input_empty_fields", func(t *testing.T) {
		mockRepo := &MockUserRepository{}
		usecase := NewAuthUsecase(mockRepo)

		testCases := []struct {
			name     string
			email    string
			password string
			role     string
		}{
			{"", "admin@tokyo-uni.ac.jp", "password123", "school"},
			{"Tokyo University", "", "password123", "school"},
			{"Tokyo University", "admin@tokyo-uni.ac.jp", "", "school"},
			{"Tokyo University", "admin@tokyo-uni.ac.jp", "password123", ""},
		}

		for _, tc := range testCases {
			user, err := usecase.Register(tc.name, tc.email, tc.password, tc.role)
			assert.Equal(t, ErrInvalidInput, err)
			assert.Nil(t, user)
		}
	})

	t.Run("invalid_role", func(t *testing.T) {
		mockRepo := &MockUserRepository{}
		usecase := NewAuthUsecase(mockRepo)

		user, err := usecase.Register("Tokyo University", "admin@tokyo-uni.ac.jp", "password123", "invalid")

		assert.Equal(t, ErrInvalidInput, err)
		assert.Nil(t, user)
	})

	t.Run("repository_error", func(t *testing.T) {
		mockRepo := &MockUserRepository{}
		mockRepo.Reset()
		mockRepo.findByEmailError = errors.New("database connection failed")
		
		usecase := NewAuthUsecase(mockRepo)

		user, err := usecase.Register("Tokyo University", "admin@tokyo-uni.ac.jp", "password123", "school")

		assert.Error(t, err)
		assert.Equal(t, "database connection failed", err.Error())
		assert.Nil(t, user)
	})

	t.Run("create_error", func(t *testing.T) {
		mockRepo := &MockUserRepository{}
		mockRepo.Reset()
		mockRepo.createError = errors.New("database insert failed")
		
		usecase := NewAuthUsecase(mockRepo)

		user, err := usecase.Register("Tokyo University", "admin@tokyo-uni.ac.jp", "password123", "school")

		assert.Error(t, err)
		assert.Equal(t, "database insert failed", err.Error())
		assert.Nil(t, user)
	})
}