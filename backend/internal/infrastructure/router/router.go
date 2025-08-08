package router

import (
	"os"

	"academic-blockchain-service/internal/handler"
	"academic-blockchain-service/internal/infrastructure/datastore"
	middleware_auth "academic-blockchain-service/internal/middleware"
	"academic-blockchain-service/internal/usecase"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// SetupRoutes configures all API routes with clean architecture dependencies
func SetupRoutes(e *echo.Echo, db *sqlx.DB) {
	// Add middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Get JWT secret from environment variable
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-key-change-in-production"
	}

	// Initialize repositories (Infrastructure layer)
	userRepo := datastore.NewUserRepository(db)
	certificateRepo := datastore.NewCertificateRepository(db)

	// Initialize use cases (Usecase layer)
	authUsecase := usecase.NewAuthUsecase(userRepo, jwtSecret)
	certificateUsecase := usecase.NewCertificateUsecase(certificateRepo, userRepo)

	// Initialize handlers (Handler layer)
	authHandler := handler.NewAuthHandler(authUsecase)
	certificateHandler := handler.NewCertificateHandler(certificateUsecase)

	// Initialize middleware
	authMiddleware := middleware_auth.NewAuthMiddleware(userRepo, jwtSecret)

	// API routes
	api := e.Group("/api")

	// Auth routes (public)
	authGroup := api.Group("/auth")
	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)

	// Certificate routes (protected)
	certificateGroup := api.Group("/certificates")
	
	// Protected endpoints - require authentication
	certificateGroup.Use(authMiddleware.Authenticate)
	
	// School-only endpoints
	schoolCertificateGroup := certificateGroup.Group("")
	schoolCertificateGroup.Use(authMiddleware.RequireSchoolRole())
	schoolCertificateGroup.POST("", certificateHandler.CreateCertificate)
	schoolCertificateGroup.GET("", certificateHandler.GetCertificates)
	
	// Public certificate verification (no authentication required)
	api.GET("/certificates/:id", certificateHandler.GetCertificateByID)

	// Student certificate routes (protected)
	studentGroup := api.Group("/student")
	studentGroup.Use(authMiddleware.Authenticate)
	
	// Student-only certificate endpoints
	studentCertificateGroup := studentGroup.Group("/certificates")
	studentCertificateGroup.Use(authMiddleware.RequireStudentRole())
	studentCertificateGroup.GET("", certificateHandler.GetMyCertificates)
	studentCertificateGroup.GET("/:id", certificateHandler.GetMyCertificateDetail)
}