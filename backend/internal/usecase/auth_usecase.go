package usecase

import (
	"errors"
	"time"

	"academic-blockchain-service/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrEmailAlreadyExists is returned when trying to register with an existing email
	ErrEmailAlreadyExists = errors.New("email already exists")
	// ErrInvalidInput is returned when input validation fails
	ErrInvalidInput = errors.New("invalid input")
	// ErrInvalidCredentials is returned when login credentials are invalid
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// AuthUsecase handles authentication related business logic
type AuthUsecase struct {
	userRepo  domain.UserRepository
	jwtSecret string
}

// LoginResponse represents the response from login
type LoginResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

// NewAuthUsecase creates a new AuthUsecase instance
func NewAuthUsecase(userRepo domain.UserRepository, jwtSecret string) *AuthUsecase {
	return &AuthUsecase{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

// Register creates a new user account
func (uc *AuthUsecase) Register(name, email, password, role string) (*domain.User, error) {
	// Input validation
	if name == "" || email == "" || password == "" || role == "" {
		return nil, ErrInvalidInput
	}

	// Validate role
	if role != "school" && role != "student" {
		return nil, ErrInvalidInput
	}

	// Check if email already exists
	existingUser, err := uc.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Hash the password using bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create new user instance
	user := domain.NewUser(name, email, string(hashedPassword), role)

	// Save user to repository
	if err := uc.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Return user without password hash for security
	return user.ClearPasswordHash(), nil
}

// Login authenticates a user and returns JWT token
func (uc *AuthUsecase) Login(email, password string) (*LoginResponse, error) {
	// Input validation
	if email == "" || password == "" {
		return nil, ErrInvalidInput
	}

	// Find user by email
	user, err := uc.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Generate JWT token
	token, err := uc.generateJWT(user)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token: token,
		User:  *user.ClearPasswordHash(),
	}, nil
}

// generateJWT creates a JWT token for the user
func (uc *AuthUsecase) generateJWT(user *domain.User) (string, error) {
	// Create claims
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // 24 hours expiration
		"iat":     time.Now().Unix(),
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token with secret
	tokenString, err := token.SignedString([]byte(uc.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}