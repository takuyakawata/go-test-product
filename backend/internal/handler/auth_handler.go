package handler

import (
	"net/http"

	"academic-blockchain-service/internal/usecase"

	"github.com/labstack/echo/v4"
)

// RegisterRequest represents the request payload for user registration
type RegisterRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Role     string `json:"role" validate:"required,oneof=school student"`
}

// AuthHandler handles HTTP requests for authentication
type AuthHandler struct {
	authUsecase *usecase.AuthUsecase
}

// NewAuthHandler creates a new AuthHandler instance
func NewAuthHandler(authUsecase *usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{
		authUsecase: authUsecase,
	}
}

// Register handles user registration requests
// @Summary Register a new user
// @Description Create a new user account (school or student)
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration data"
// @Success 201 {object} domain.User
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/auth/register [post]
func (h *AuthHandler) Register(c echo.Context) error {
	// Bind request body to struct
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Invalid request format",
		})
	}

	// Basic validation
	if req.Name == "" || req.Email == "" || req.Password == "" || req.Role == "" {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "All fields are required",
		})
	}

	// Validate role
	if req.Role != "school" && req.Role != "student" {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Role must be either 'school' or 'student'",
		})
	}

	// Call usecase to register user
	user, err := h.authUsecase.Register(req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		switch err {
		case usecase.ErrEmailAlreadyExists:
			return echo.NewHTTPError(http.StatusConflict, map[string]string{
				"error": "Email already exists",
			})
		case usecase.ErrInvalidInput:
			return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
				"error": "Invalid input data",
			})
		default:
			// Log the actual error for debugging, but don't expose it to client
			c.Logger().Error("Registration error:", err)
			return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
				"error": "Internal server error",
			})
		}
	}

	// Return created user with 201 status
	return c.JSON(http.StatusCreated, user)
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// Login handles user login requests
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} usecase.LoginResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/auth/login [post]
func (h *AuthHandler) Login(c echo.Context) error {
	// Bind request body to struct
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Invalid request format",
		})
	}

	// Basic validation
	if req.Email == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Email and password are required",
		})
	}

	// Call usecase to login user
	response, err := h.authUsecase.Login(req.Email, req.Password)
	if err != nil {
		switch err {
		case usecase.ErrInvalidCredentials:
			return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
				"error": "Invalid email or password",
			})
		case usecase.ErrInvalidInput:
			return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
				"error": "Invalid input data",
			})
		default:
			// Log the actual error for debugging, but don't expose it to client
			c.Logger().Error("Login error:", err)
			return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
				"error": "Internal server error",
			})
		}
	}

	// Return login response with token
	return c.JSON(http.StatusOK, response)
}
