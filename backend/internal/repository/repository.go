package repository

import "github.com/feature-flags/backend/internal/models"

// Repository defines the interface for data access operations
type Repository interface {
	// Feature flag operations
	GetFeatureFlag(flagKey string) (*models.FeatureFlag, error)
	ListFeatureFlags() ([]*models.FeatureFlag, error)
	CreateFeatureFlag(flag *models.FeatureFlag) error
	UpdateFeatureFlag(flagKey string, updates map[string]interface{}) error
	DeleteFeatureFlag(flagKey string) error
	
	// Evaluation logging
	LogEvaluation(evaluation *models.FeatureFlagEvaluation) error
	
	// Audit logging
	LogAudit(audit *models.FeatureFlagAudit) error
	
	// Statistics
	GetFeatureFlagStats(flagKey string) (*models.FeatureFlagStats, error)
	GetAllFeatureFlagStats() ([]*models.FeatureFlagStats, error)
	
	// Audit log retrieval
	GetAuditLog(flagKey string, limit int) ([]*models.FeatureFlagAudit, error)
	
	// Cleanup
	Close() error
}
