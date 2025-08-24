package cache

import (
	"time"
	"github.com/feature-flags/backend/internal/models"
)

// Cache defines the interface for caching operations
type Cache interface {
	// Feature flag caching
	GetFeatureFlag(flagKey string) (*models.FeatureFlag, error)
	SetFeatureFlag(flag *models.FeatureFlag, ttl time.Duration) error
	DeleteFeatureFlag(flagKey string) error
	
	// Bulk operations
	GetAllFeatureFlags() ([]*models.FeatureFlag, error)
	SetAllFeatureFlags(flags []*models.FeatureFlag, ttl time.Duration) error
	ClearAllFeatureFlags() error
	
	// Health and stats
	Ping() error
	GetStats() (map[string]interface{}, error)
	
	// Cleanup
	Close() error
}
