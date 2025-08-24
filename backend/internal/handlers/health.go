package handlers

import (
	"net/http"
	"time"

	"github.com/feature-flags/backend/internal/cache"
	"github.com/feature-flags/backend/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	repo  repository.Repository
	cache cache.Cache
	log   *logrus.Logger
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(repo repository.Repository, cache cache.Cache, log *logrus.Logger) *HealthHandler {
	return &HealthHandler{
		repo:  repo,
		cache: cache,
		log:   log,
	}
}

// Health handles GET /health
// @Summary Health check
// @Description Check if the service is healthy
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} HealthResponse
// @Router /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	health := &HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Services:  make(map[string]ServiceStatus),
	}

	// Check database
	dbStatus := ServiceStatus{Status: "healthy"}
	if err := h.checkDatabase(); err != nil {
		dbStatus.Status = "unhealthy"
		dbStatus.Error = err.Error()
		health.Status = "unhealthy"
	}
	health.Services["database"] = dbStatus

	// Check cache
	cacheStatus := ServiceStatus{Status: "healthy"}
	if err := h.cache.Ping(); err != nil {
		cacheStatus.Status = "unhealthy"
		cacheStatus.Error = err.Error()
		health.Status = "unhealthy"
	}
	health.Services["cache"] = cacheStatus

	// Return appropriate status code
	if health.Status == "healthy" {
		c.JSON(http.StatusOK, health)
	} else {
		c.JSON(http.StatusServiceUnavailable, health)
	}
}

// Ready handles GET /ready
// @Summary Readiness check
// @Description Check if the service is ready to serve requests
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} HealthResponse
// @Router /ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	health := &HealthResponse{
		Status:    "ready",
		Timestamp: time.Now().UTC(),
		Services:  make(map[string]ServiceStatus),
	}

	// Check database
	dbStatus := ServiceStatus{Status: "ready"}
	if err := h.checkDatabase(); err != nil {
		dbStatus.Status = "not_ready"
		dbStatus.Error = err.Error()
		health.Status = "not_ready"
	}
	health.Services["database"] = dbStatus

	// Check cache
	cacheStatus := ServiceStatus{Status: "ready"}
	if err := h.cache.Ping(); err != nil {
		cacheStatus.Status = "not_ready"
		cacheStatus.Error = err.Error()
		health.Status = "not_ready"
	}
	health.Services["cache"] = cacheStatus

	// Return appropriate status code
	if health.Status == "ready" {
		c.JSON(http.StatusOK, health)
	} else {
		c.JSON(http.StatusServiceUnavailable, health)
	}
}

// Stats handles GET /stats
// @Summary Service statistics
// @Description Get service statistics and metrics
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} StatsResponse
// @Failure 500 {object} ErrorResponse
// @Router /stats [get]
func (h *HealthHandler) Stats(c *gin.Context) {
	stats := &StatsResponse{
		Timestamp: time.Now().UTC(),
		Services:  make(map[string]interface{}),
	}

	// Get cache stats
	cacheStats, err := h.cache.GetStats()
	if err != nil {
		h.log.WithError(err).Error("Failed to get cache stats")
		stats.Services["cache"] = map[string]string{"error": err.Error()}
	} else {
		stats.Services["cache"] = cacheStats
	}

	// Get database stats (basic info)
	dbStats := map[string]interface{}{
		"status": "connected",
	}
	stats.Services["database"] = dbStats

	c.JSON(http.StatusOK, stats)
}

// checkDatabase performs a basic database health check
func (h *HealthHandler) checkDatabase() error {
	// Try a simple query first
	_, err := h.repo.GetFeatureFlag("new-ui")
	return err
}

// HealthResponse represents a health check response
type HealthResponse struct {
	Status    string                    `json:"status"`
	Timestamp time.Time                 `json:"timestamp"`
	Services  map[string]ServiceStatus  `json:"services"`
}

// ServiceStatus represents the status of a service
type ServiceStatus struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// StatsResponse represents a statistics response
type StatsResponse struct {
	Timestamp time.Time                `json:"timestamp"`
	Services  map[string]interface{}   `json:"services"`
}
