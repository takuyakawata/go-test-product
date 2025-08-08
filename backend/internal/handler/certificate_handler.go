package handler

import (
	"encoding/json"
	"net/http"

	"academic-blockchain-service/internal/usecase"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// CertificateHandler handles HTTP requests for certificates
type CertificateHandler struct {
	certificateUsecase *usecase.CertificateUsecase
}

// NewCertificateHandler creates a new CertificateHandler instance
func NewCertificateHandler(certificateUsecase *usecase.CertificateUsecase) *CertificateHandler {
	return &CertificateHandler{
		certificateUsecase: certificateUsecase,
	}
}

// CreateCertificateRequest represents the HTTP request payload for certificate creation
type CreateCertificateRequest struct {
	OwnerID  string          `json:"owner_id" validate:"required"`
	Type     string          `json:"type" validate:"required"`
	Content  json.RawMessage `json:"content" validate:"required"`
	IssuedAt string          `json:"issued_at,omitempty"`
}

// CreateCertificate handles certificate creation requests
// @Summary Create a new certificate
// @Description Create a new certificate (school role required)
// @Tags certificates
// @Accept json
// @Produce json
// @Param request body CreateCertificateRequest true "Certificate data"
// @Success 201 {object} domain.Certificate
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/certificates [post]
func (h *CertificateHandler) CreateCertificate(c echo.Context) error {
	// Get authenticated user from context (set by auth middleware)
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
	}

	userRole, ok := c.Get("user_role").(string)
	if !ok || userRole != "school" {
		return echo.NewHTTPError(http.StatusForbidden, map[string]string{
			"error": "School role required",
		})
	}

	// Bind request body
	var req CreateCertificateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Invalid request format",
		})
	}

	// Basic validation
	if req.OwnerID == "" || req.Type == "" || len(req.Content) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "All fields (owner_id, type, content) are required",
		})
	}

	// Parse owner ID
	ownerID, err := uuid.Parse(req.OwnerID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Invalid owner_id format",
		})
	}

	// Create usecase request
	usecaseReq := usecase.CreateCertificateRequest{
		OwnerID: ownerID,
		Type:    req.Type,
		Content: req.Content,
	}

	// Parse issued_at if provided
	if req.IssuedAt != "" {
		// TODO: Parse issued_at from string to time.Time
		// For now, we'll let the usecase handle the default
	}

	// Call usecase
	certificate, err := h.certificateUsecase.CreateCertificate(userID, usecaseReq)
	if err != nil {
		c.Logger().Error("Certificate creation error:", err)
		return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
			"error": "Failed to create certificate",
		})
	}

	// Return created certificate
	return c.JSON(http.StatusCreated, certificate)
}

// GetCertificates handles requests to get certificates issued by the authenticated user
// @Summary Get certificates issued by authenticated user
// @Description Retrieve all certificates issued by the authenticated school
// @Tags certificates
// @Produce json
// @Success 200 {array} domain.Certificate
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/certificates [get]
func (h *CertificateHandler) GetCertificates(c echo.Context) error {
	// Get authenticated user from context
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
	}

	userRole, ok := c.Get("user_role").(string)
	if !ok || userRole != "school" {
		return echo.NewHTTPError(http.StatusForbidden, map[string]string{
			"error": "School role required",
		})
	}

	// Get certificates from usecase
	certificates, err := h.certificateUsecase.GetCertificatesByIssuer(userID)
	if err != nil {
		c.Logger().Error("Failed to retrieve certificates:", err)
		return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve certificates",
		})
	}

	// Return certificates list
	return c.JSON(http.StatusOK, map[string]interface{}{
		"certificates": certificates,
		"count":        len(certificates),
	})
}

// GetCertificateByID handles requests to get a specific certificate by ID
// @Summary Get certificate by ID
// @Description Retrieve a certificate by its ID (public endpoint)
// @Tags certificates
// @Produce json
// @Param id path string true "Certificate ID"
// @Success 200 {object} domain.Certificate
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/certificates/{id} [get]
func (h *CertificateHandler) GetCertificateByID(c echo.Context) error {
	// Parse certificate ID from path parameter
	idParam := c.Param("id")
	if idParam == "" {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Certificate ID is required",
		})
	}

	certificateID, err := uuid.Parse(idParam)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Invalid certificate ID format",
		})
	}

	// Get certificate from usecase
	certificate, err := h.certificateUsecase.GetCertificateByID(certificateID)
	if err != nil {
		if err == usecase.ErrCertificateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, map[string]string{
				"error": "Certificate not found",
			})
		}
		c.Logger().Error("Failed to retrieve certificate:", err)
		return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve certificate",
		})
	}

	// Return certificate
	return c.JSON(http.StatusOK, certificate)
}

// GetMyCertificates handles requests to get certificates owned by the authenticated student
// @Summary Get certificates owned by authenticated student
// @Description Retrieve all certificates owned by the authenticated student
// @Tags certificates
// @Produce json
// @Success 200 {array} domain.Certificate
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/student/certificates [get]
func (h *CertificateHandler) GetMyCertificates(c echo.Context) error {
	// Get authenticated user from context
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
	}

	userRole, ok := c.Get("user_role").(string)
	if !ok || userRole != "student" {
		return echo.NewHTTPError(http.StatusForbidden, map[string]string{
			"error": "Student role required",
		})
	}

	// Get certificates from usecase
	certificates, err := h.certificateUsecase.GetCertificatesByOwner(userID)
	if err != nil {
		c.Logger().Error("Failed to retrieve student certificates:", err)
		return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve certificates",
		})
	}

	// Return certificates list
	return c.JSON(http.StatusOK, map[string]interface{}{
		"certificates": certificates,
		"count":        len(certificates),
	})
}

// GetMyCertificateDetail handles requests to get a specific certificate owned by the authenticated student
// @Summary Get certificate detail for authenticated student
// @Description Retrieve a specific certificate owned by the authenticated student
// @Tags certificates
// @Produce json
// @Param id path string true "Certificate ID"
// @Success 200 {object} domain.Certificate
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/student/certificates/{id} [get]
func (h *CertificateHandler) GetMyCertificateDetail(c echo.Context) error {
	// Get authenticated user from context
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
	}

	userRole, ok := c.Get("user_role").(string)
	if !ok || userRole != "student" {
		return echo.NewHTTPError(http.StatusForbidden, map[string]string{
			"error": "Student role required",
		})
	}

	// Parse certificate ID from path parameter
	idParam := c.Param("id")
	if idParam == "" {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Certificate ID is required",
		})
	}

	certificateID, err := uuid.Parse(idParam)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"error": "Invalid certificate ID format",
		})
	}

	// Get certificate from usecase with ownership verification
	certificate, err := h.certificateUsecase.GetCertificateByIDForOwner(certificateID, userID)
	if err != nil {
		if err == usecase.ErrCertificateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, map[string]string{
				"error": "Certificate not found",
			})
		}
		if err == usecase.ErrForbidden {
			return echo.NewHTTPError(http.StatusForbidden, map[string]string{
				"error": "Access denied - certificate not owned by user",
			})
		}
		c.Logger().Error("Failed to retrieve certificate:", err)
		return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve certificate",
		})
	}

	// Return certificate
	return c.JSON(http.StatusOK, certificate)
}
