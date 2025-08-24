package handlers

import (
	"net/http"
	"strconv"

	"github.com/feature-flags/backend/internal/models"
	"github.com/feature-flags/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// FeatureFlagHandler handles HTTP requests for feature flags
type FeatureFlagHandler struct {
	service *service.FeatureFlagService
	log     *logrus.Logger
}

// NewFeatureFlagHandler creates a new feature flag handler
func NewFeatureFlagHandler(service *service.FeatureFlagService, log *logrus.Logger) *FeatureFlagHandler {
	return &FeatureFlagHandler{
		service: service,
		log:     log,
	}
}

// EvaluateFlag handles GET /api/v1/flags/{flagKey}
// @Summary Evaluate a feature flag
// @Description Evaluate a feature flag for a specific user
// @Tags feature-flags
// @Accept json
// @Produce json
// @Param flagKey path string true "Feature flag key"
// @Param userId query string true "User ID"
// @Success 200 {object} models.FeatureFlagEvaluation
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags/{flagKey} [get]
func (h *FeatureFlagHandler) EvaluateFlag(c *gin.Context) {
	flagKey := c.Param("flagKey")
	userID := c.Query("userId")
	
	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Missing required parameter",
			Message: "userId is required",
		})
		return
	}
	
	evaluation, err := h.service.EvaluateFlag(flagKey, userID)
	if err != nil {
		h.log.WithError(err).Error("Failed to evaluate feature flag")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, evaluation)
}

// ListFlags handles GET /api/v1/flags
// @Summary List all feature flags
// @Description Get a list of all feature flags
// @Tags feature-flags
// @Accept json
// @Produce json
// @Success 200 {array} models.FeatureFlag
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags [get]
func (h *FeatureFlagHandler) ListFlags(c *gin.Context) {
	flags, err := h.service.ListFlags()
	if err != nil {
		h.log.WithError(err).Error("Failed to list feature flags")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, flags)
}

// CreateFlag handles POST /api/v1/flags
// @Summary Create a new feature flag
// @Description Create a new feature flag
// @Tags feature-flags
// @Accept json
// @Produce json
// @Param flag body models.CreateFeatureFlagRequest true "Feature flag data"
// @Success 201 {object} models.FeatureFlag
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags [post]
func (h *FeatureFlagHandler) CreateFlag(c *gin.Context) {
	var req models.CreateFeatureFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request body",
			Message: err.Error(),
		})
		return
	}
	
	flag, err := h.service.CreateFlag(&req)
	if err != nil {
		h.log.WithError(err).Error("Failed to create feature flag")
		
		// Check if it's a conflict error
		if err.Error() == "feature flag already exists: "+req.FlagKey {
			c.JSON(http.StatusConflict, ErrorResponse{
				Error:   "Feature flag already exists",
				Message: err.Error(),
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusCreated, flag)
}

// UpdateFlag handles PATCH /api/v1/flags/{flagKey}
// @Summary Update a feature flag
// @Description Update an existing feature flag
// @Tags feature-flags
// @Accept json
// @Produce json
// @Param flagKey path string true "Feature flag key"
// @Param flag body models.UpdateFeatureFlagRequest true "Feature flag updates"
// @Success 200 {object} models.FeatureFlag
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags/{flagKey} [patch]
func (h *FeatureFlagHandler) UpdateFlag(c *gin.Context) {
	flagKey := c.Param("flagKey")
	
	var req models.UpdateFeatureFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request body",
			Message: err.Error(),
		})
		return
	}
	
	flag, err := h.service.UpdateFlag(flagKey, &req)
	if err != nil {
		h.log.WithError(err).Error("Failed to update feature flag")
		
		// Check if it's a not found error
		if err.Error() == "feature flag not found: "+flagKey {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Feature flag not found",
				Message: err.Error(),
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, flag)
}

// DeleteFlag handles DELETE /api/v1/flags/{flagKey}
// @Summary Delete a feature flag
// @Description Delete an existing feature flag
// @Tags feature-flags
// @Accept json
// @Produce json
// @Param flagKey path string true "Feature flag key"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags/{flagKey} [delete]
func (h *FeatureFlagHandler) DeleteFlag(c *gin.Context) {
	flagKey := c.Param("flagKey")
	
	err := h.service.DeleteFlag(flagKey)
	if err != nil {
		h.log.WithError(err).Error("Failed to delete feature flag")
		
		// Check if it's a not found error
		if err.Error() == "feature flag not found: "+flagKey {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Feature flag not found",
				Message: err.Error(),
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.Status(http.StatusNoContent)
}

// GetFlagStats handles GET /api/v1/flags/{flagKey}/stats
// @Summary Get feature flag statistics
// @Description Get statistics for a specific feature flag
// @Tags feature-flags
// @Accept json
// @Produce json
// @Param flagKey path string true "Feature flag key"
// @Success 200 {object} models.FeatureFlagStats
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags/{flagKey}/stats [get]
func (h *FeatureFlagHandler) GetFlagStats(c *gin.Context) {
	flagKey := c.Param("flagKey")
	
	stats, err := h.service.GetFlagStats(flagKey)
	if err != nil {
		h.log.WithError(err).Error("Failed to get feature flag stats")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	if stats == nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Feature flag not found",
			Message: "No statistics available for this flag",
		})
		return
	}
	
	c.JSON(http.StatusOK, stats)
}

// GetAllFlagStats handles GET /api/v1/flags/stats
// @Summary Get all feature flag statistics
// @Description Get statistics for all feature flags
// @Tags feature-flags
// @Accept json
// @Produce json
// @Success 200 {array} models.FeatureFlagStats
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags/stats [get]
func (h *FeatureFlagHandler) GetAllFlagStats(c *gin.Context) {
	stats, err := h.service.GetAllFlagStats()
	if err != nil {
		h.log.WithError(err).Error("Failed to get all feature flag stats")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, stats)
}

// GetAuditLog handles GET /api/v1/flags/{flagKey}/audit
// @Summary Get feature flag audit log
// @Description Get audit log entries for a specific feature flag
// @Tags feature-flags
// @Accept json
// @Produce json
// @Param flagKey path string true "Feature flag key"
// @Param limit query int false "Number of entries to return (default: 50, max: 100)"
// @Success 200 {array} models.FeatureFlagAudit
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags/{flagKey}/audit [get]
func (h *FeatureFlagHandler) GetAuditLog(c *gin.Context) {
	flagKey := c.Param("flagKey")
	
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	
	audits, err := h.service.GetAuditLog(flagKey, limit)
	if err != nil {
		h.log.WithError(err).Error("Failed to get feature flag audit log")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, audits)
}

// RefreshCache handles POST /api/v1/flags/refresh-cache
// @Summary Refresh feature flag cache
// @Description Refresh the cache with all feature flags from the database
// @Tags feature-flags
// @Accept json
// @Produce json
// @Success 200 {object} SuccessResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/flags/refresh-cache [post]
func (h *FeatureFlagHandler) RefreshCache(c *gin.Context) {
	err := h.service.RefreshCache()
	if err != nil {
		h.log.WithError(err).Error("Failed to refresh cache")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Cache refreshed successfully",
	})
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
}
