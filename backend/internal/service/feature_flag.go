package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/feature-flags/backend/internal/cache"
	"github.com/feature-flags/backend/internal/models"
	"github.com/feature-flags/backend/internal/repository"
	"github.com/sirupsen/logrus"
)

// FeatureFlagService handles feature flag business logic
type FeatureFlagService struct {
	repo  repository.Repository
	cache cache.Cache
	log   *logrus.Logger
}

// NewFeatureFlagService creates a new feature flag service
func NewFeatureFlagService(repo repository.Repository, cache cache.Cache, log *logrus.Logger) *FeatureFlagService {
	return &FeatureFlagService{
		repo:  repo,
		cache: cache,
		log:   log,
	}
}

// EvaluateFlag evaluates a feature flag for a given user
func (s *FeatureFlagService) EvaluateFlag(flagKey, userID string) (*models.FeatureFlagEvaluation, error) {
	start := time.Now()
	
	// Try to get flag from cache first
	flag, err := s.cache.GetFeatureFlag(flagKey)
	if err != nil {
		s.log.WithError(err).Warn("Cache lookup failed, falling back to database")
	}
	
	// If not in cache, get from database
	if flag == nil {
		flag, err = s.repo.GetFeatureFlag(flagKey)
		if err != nil {
			return nil, fmt.Errorf("error getting feature flag: %w", err)
		}
		
		if flag == nil {
			return &models.FeatureFlagEvaluation{
				FlagKey:   flagKey,
				UserID:    userID,
				Enabled:   false,
				Reason:    "flag_not_found",
				Timestamp: time.Now(),
			}, nil
		}
		
		// Cache the flag for future lookups
		if err := s.cache.SetFeatureFlag(flag, 5*time.Minute); err != nil {
			s.log.WithError(err).Warn("Failed to cache feature flag")
		}
	}
	
	// Evaluate the flag
	evaluation := s.evaluateFlagForUser(flag, userID)
	evaluation.Timestamp = time.Now()
	
	// Log the evaluation asynchronously
	go func() {
		if err := s.repo.LogEvaluation(evaluation); err != nil {
			s.log.WithError(err).Error("Failed to log evaluation")
		}
	}()
	
	s.log.WithFields(logrus.Fields{
		"flag_key": flagKey,
		"user_id":  userID,
		"enabled":  evaluation.Enabled,
		"reason":   evaluation.Reason,
		"duration": time.Since(start),
	}).Debug("Feature flag evaluated")
	
	return evaluation, nil
}

// evaluateFlagForUser contains the core evaluation logic
func (s *FeatureFlagService) evaluateFlagForUser(flag *models.FeatureFlag, userID string) *models.FeatureFlagEvaluation {
	evaluation := &models.FeatureFlagEvaluation{
		FlagKey: flag.FlagKey,
		UserID:  userID,
	}
	
	// Check if flag is globally disabled
	if !flag.Enabled {
		evaluation.Enabled = false
		evaluation.Reason = models.ReasonDisabled
		return evaluation
	}
	
	// Check whitelist first (highest priority)
	if flag.UserWhitelist.Contains(userID) {
		evaluation.Enabled = true
		evaluation.Reason = models.ReasonWhitelist
		return evaluation
	}
	
	// Check blacklist (second priority)
	if flag.UserBlacklist.Contains(userID) {
		evaluation.Enabled = false
		evaluation.Reason = models.ReasonBlacklist
		return evaluation
	}
	
	// Check percentage rollout
	if flag.RolloutPercentage > 0 {
		if s.isUserInRollout(userID, flag.FlagKey, flag.RolloutPercentage) {
			evaluation.Enabled = true
			evaluation.Reason = models.ReasonPercentageRollout
			return evaluation
		}
	}
	
	// Default to disabled
	evaluation.Enabled = false
	evaluation.Reason = models.ReasonDisabled
	return evaluation
}

// isUserInRollout determines if a user should be included in a percentage rollout
func (s *FeatureFlagService) isUserInRollout(userID, flagKey string, percentage int) bool {
	if percentage <= 0 {
		return false
	}
	if percentage >= 100 {
		return true
	}
	
	// Create a deterministic hash based on user ID and flag key
	hash := sha256.Sum256([]byte(userID + ":" + flagKey))
	hashStr := hex.EncodeToString(hash[:])
	
	// Take first 8 characters and convert to integer
	hashInt, err := strconv.ParseInt(hashStr[:8], 16, 64)
	if err != nil {
		return false
	}
	
	// Calculate bucket (0-99)
	bucket := int(hashInt % 100)
	
	return bucket < percentage
}

// CreateFlag creates a new feature flag
func (s *FeatureFlagService) CreateFlag(req *models.CreateFeatureFlagRequest) (*models.FeatureFlag, error) {
	// Check if flag already exists
	existing, err := s.repo.GetFeatureFlag(req.FlagKey)
	if err != nil {
		return nil, fmt.Errorf("error checking existing flag: %w", err)
	}
	
	if existing != nil {
		return nil, fmt.Errorf("feature flag already exists: %s", req.FlagKey)
	}
	
	// Create new flag
	flag := &models.FeatureFlag{
		FlagKey:          req.FlagKey,
		Name:             req.Name,
		Description:      req.Description,
		Enabled:          req.Enabled,
		RolloutPercentage: req.RolloutPercentage,
		UserWhitelist:    req.UserWhitelist,
		UserBlacklist:    req.UserBlacklist,
	}
	
	if err := s.repo.CreateFeatureFlag(flag); err != nil {
		return nil, fmt.Errorf("error creating feature flag: %w", err)
	}
	
	// Cache the new flag
	if err := s.cache.SetFeatureFlag(flag, 5*time.Minute); err != nil {
		s.log.WithError(err).Warn("Failed to cache new feature flag")
	}
	
	// Log audit entry
	audit := &models.FeatureFlagAudit{
		FlagKey:   flag.FlagKey,
		Action:    models.ActionCreated,
		ChangedBy: "system", // TODO: Get from context
	}
	
	go func() {
		if err := s.repo.LogAudit(audit); err != nil {
			s.log.WithError(err).Error("Failed to log audit entry")
		}
	}()
	
	return flag, nil
}

// UpdateFlag updates an existing feature flag
func (s *FeatureFlagService) UpdateFlag(flagKey string, req *models.UpdateFeatureFlagRequest) (*models.FeatureFlag, error) {
	// Get existing flag
	flag, err := s.repo.GetFeatureFlag(flagKey)
	if err != nil {
		return nil, fmt.Errorf("error getting feature flag: %w", err)
	}
	
	if flag == nil {
		return nil, fmt.Errorf("feature flag not found: %s", flagKey)
	}
	
	// Build updates map
	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	if req.RolloutPercentage != nil {
		updates["rollout_percentage"] = *req.RolloutPercentage
	}
	if req.UserWhitelist != nil {
		updates["user_whitelist"] = *req.UserWhitelist
	}
	if req.UserBlacklist != nil {
		updates["user_blacklist"] = *req.UserBlacklist
	}
	
	if len(updates) == 0 {
		return flag, nil // No changes
	}
	
	// Update in database
	if err := s.repo.UpdateFeatureFlag(flagKey, updates); err != nil {
		return nil, fmt.Errorf("error updating feature flag: %w", err)
	}
	
	// Get updated flag
	updatedFlag, err := s.repo.GetFeatureFlag(flagKey)
	if err != nil {
		return nil, fmt.Errorf("error getting updated feature flag: %w", err)
	}
	
	// Update cache
	if err := s.cache.SetFeatureFlag(updatedFlag, 5*time.Minute); err != nil {
		s.log.WithError(err).Warn("Failed to update cached feature flag")
	}
	
	// Log audit entry
	audit := &models.FeatureFlagAudit{
		FlagKey:   flagKey,
		Action:    models.ActionUpdated,
		ChangedBy: "system", // TODO: Get from context
	}
	
	go func() {
		if err := s.repo.LogAudit(audit); err != nil {
			s.log.WithError(err).Error("Failed to log audit entry")
		}
	}()
	
	return updatedFlag, nil
}

// DeleteFlag deletes a feature flag
func (s *FeatureFlagService) DeleteFlag(flagKey string) error {
	// Check if flag exists
	flag, err := s.repo.GetFeatureFlag(flagKey)
	if err != nil {
		return fmt.Errorf("error getting feature flag: %w", err)
	}
	
	if flag == nil {
		return fmt.Errorf("feature flag not found: %s", flagKey)
	}
	
	// Delete from database
	if err := s.repo.DeleteFeatureFlag(flagKey); err != nil {
		return fmt.Errorf("error deleting feature flag: %w", err)
	}
	
	// Remove from cache
	if err := s.cache.DeleteFeatureFlag(flagKey); err != nil {
		s.log.WithError(err).Warn("Failed to delete cached feature flag")
	}
	
	// Log audit entry
	audit := &models.FeatureFlagAudit{
		FlagKey:   flagKey,
		Action:    models.ActionDeleted,
		ChangedBy: "system", // TODO: Get from context
	}
	
	go func() {
		if err := s.repo.LogAudit(audit); err != nil {
			s.log.WithError(err).Error("Failed to log audit entry")
		}
	}()
	
	return nil
}

// ListFlags returns all feature flags
func (s *FeatureFlagService) ListFlags() ([]*models.FeatureFlag, error) {
	return s.repo.ListFeatureFlags()
}

// GetFlagStats returns statistics for a feature flag
func (s *FeatureFlagService) GetFlagStats(flagKey string) (*models.FeatureFlagStats, error) {
	return s.repo.GetFeatureFlagStats(flagKey)
}

// GetAllFlagStats returns statistics for all feature flags
func (s *FeatureFlagService) GetAllFlagStats() ([]*models.FeatureFlagStats, error) {
	return s.repo.GetAllFeatureFlagStats()
}

// GetAuditLog returns audit log entries for a feature flag
func (s *FeatureFlagService) GetAuditLog(flagKey string, limit int) ([]*models.FeatureFlagAudit, error) {
	return s.repo.GetAuditLog(flagKey, limit)
}

// RefreshCache refreshes the cache with all feature flags from the database
func (s *FeatureFlagService) RefreshCache() error {
	flags, err := s.repo.ListFeatureFlags()
	if err != nil {
		return fmt.Errorf("error listing feature flags: %w", err)
	}
	
	if err := s.cache.SetAllFeatureFlags(flags, 5*time.Minute); err != nil {
		return fmt.Errorf("error setting feature flags in cache: %w", err)
	}
	
	s.log.WithField("count", len(flags)).Info("Cache refreshed")
	return nil
}
