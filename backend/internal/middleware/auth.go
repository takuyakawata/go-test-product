package middleware

import (
	"net/http"
	"strings"

	"academic-blockchain-service/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// AuthMiddleware provides JWT authentication middleware
type AuthMiddleware struct {
	userRepo  domain.UserRepository
	jwtSecret string
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(userRepo domain.UserRepository, jwtSecret string) *AuthMiddleware {
	return &AuthMiddleware{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

// Claims represents the JWT claims
type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

// Authenticate is the main authentication middleware
func (am *AuthMiddleware) Authenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get Authorization header
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
				"error": "Authorization header required",
			})
		}

		// Check if it starts with "Bearer "
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
				"error": "Invalid authorization header format",
			})
		}

		// Extract token
		tokenString := authHeader[len(bearerPrefix):]
		if tokenString == "" {
			return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
				"error": "Token is required",
			})
		}

		// Parse and validate token
		token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(am.jwtSecret), nil
		})

		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
				"error": "Invalid token",
			})
		}

		// Extract claims
		claims, ok := token.Claims.(*Claims)
		if !ok || !token.Valid {
			return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
				"error": "Invalid token claims",
			})
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)

		return next(c)
	}
}

// RequireRole creates a middleware that requires specific role
func (am *AuthMiddleware) RequireRole(requiredRole string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get user role from context (should be set by Authenticate middleware)
			userRole, ok := c.Get("user_role").(string)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
					"error": "User role not found in context",
				})
			}

			// Check if user has required role
			if userRole != requiredRole {
				return echo.NewHTTPError(http.StatusForbidden, map[string]string{
					"error": "Insufficient permissions",
				})
			}

			return next(c)
		}
	}
}

// RequireSchoolRole is a convenience middleware for school role
func (am *AuthMiddleware) RequireSchoolRole() echo.MiddlewareFunc {
	return am.RequireRole("school")
}

// RequireStudentRole is a convenience middleware for student role
func (am *AuthMiddleware) RequireStudentRole() echo.MiddlewareFunc {
	return am.RequireRole("student")
}
