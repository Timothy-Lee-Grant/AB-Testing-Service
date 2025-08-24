package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/feature-flags/backend/internal/models"
	_ "github.com/lib/pq"
)

// PostgresRepository implements the Repository interface for PostgreSQL
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgreSQL repository
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// GetFeatureFlag retrieves a feature flag by key
func (r *PostgresRepository) GetFeatureFlag(flagKey string) (*models.FeatureFlag, error) {
	query := `
		SELECT id, flag_key, name, description, enabled, rollout_percentage, 
		       user_whitelist, user_blacklist, created_at, updated_at
		FROM feature_flags 
		WHERE flag_key = $1
	`
	
	var flag models.FeatureFlag
	err := r.db.QueryRow(query, flagKey).Scan(
		&flag.ID, &flag.FlagKey, &flag.Name, &flag.Description, &flag.Enabled,
		&flag.RolloutPercentage, &flag.UserWhitelist, &flag.UserBlacklist,
		&flag.CreatedAt, &flag.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("error getting feature flag: %w", err)
	}
	
	return &flag, nil
}

// ListFeatureFlags retrieves all feature flags
func (r *PostgresRepository) ListFeatureFlags() ([]*models.FeatureFlag, error) {
	query := `
		SELECT id, flag_key, name, description, enabled, rollout_percentage, 
		       user_whitelist, user_blacklist, created_at, updated_at
		FROM feature_flags 
		ORDER BY created_at DESC
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error listing feature flags: %w", err)
	}
	defer rows.Close()
	
	var flags []*models.FeatureFlag
	for rows.Next() {
		var flag models.FeatureFlag
		err := rows.Scan(
			&flag.ID, &flag.FlagKey, &flag.Name, &flag.Description, &flag.Enabled,
			&flag.RolloutPercentage, &flag.UserWhitelist, &flag.UserBlacklist,
			&flag.CreatedAt, &flag.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning feature flag: %w", err)
		}
		flags = append(flags, &flag)
	}
	
	return flags, nil
}

// CreateFeatureFlag creates a new feature flag
func (r *PostgresRepository) CreateFeatureFlag(flag *models.FeatureFlag) error {
	query := `
		INSERT INTO feature_flags (flag_key, name, description, enabled, rollout_percentage, 
		                          user_whitelist, user_blacklist)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`
	
	err := r.db.QueryRow(
		query,
		flag.FlagKey, flag.Name, flag.Description, flag.Enabled,
		flag.RolloutPercentage, flag.UserWhitelist, flag.UserBlacklist,
	).Scan(&flag.ID, &flag.CreatedAt, &flag.UpdatedAt)
	
	if err != nil {
		return fmt.Errorf("error creating feature flag: %w", err)
	}
	
	return nil
}

// UpdateFeatureFlag updates an existing feature flag
func (r *PostgresRepository) UpdateFeatureFlag(flagKey string, updates map[string]interface{}) error {
	// Build dynamic query
	query := "UPDATE feature_flags SET "
	args := []interface{}{}
	argCount := 1
	
	for field, value := range updates {
		if argCount > 1 {
			query += ", "
		}
		query += fmt.Sprintf("%s = $%d", field, argCount)
		args = append(args, value)
		argCount++
	}
	
	query += ", updated_at = $%d WHERE flag_key = $%d"
	args = append(args, time.Now(), flagKey)
	
	_, err := r.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("error updating feature flag: %w", err)
	}
	
	return nil
}

// DeleteFeatureFlag deletes a feature flag
func (r *PostgresRepository) DeleteFeatureFlag(flagKey string) error {
	query := "DELETE FROM feature_flags WHERE flag_key = $1"
	
	result, err := r.db.Exec(query, flagKey)
	if err != nil {
		return fmt.Errorf("error deleting feature flag: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("feature flag not found: %s", flagKey)
	}
	
	return nil
}

// LogEvaluation logs a feature flag evaluation
func (r *PostgresRepository) LogEvaluation(evaluation *models.FeatureFlagEvaluation) error {
	query := `
		INSERT INTO feature_flag_evaluations (flag_key, user_id, enabled, reason)
		VALUES ($1, $2, $3, $4)
	`
	
	_, err := r.db.Exec(query, evaluation.FlagKey, evaluation.UserID, evaluation.Enabled, evaluation.Reason)
	if err != nil {
		return fmt.Errorf("error logging evaluation: %w", err)
	}
	
	return nil
}

// LogAudit logs an audit entry for feature flag changes
func (r *PostgresRepository) LogAudit(audit *models.FeatureFlagAudit) error {
	query := `
		INSERT INTO feature_flag_audit (flag_key, action, old_values, new_values, changed_by)
		VALUES ($1, $2, $3, $4, $5)
	`
	
	_, err := r.db.Exec(query, audit.FlagKey, audit.Action, audit.OldValues, audit.NewValues, audit.ChangedBy)
	if err != nil {
		return fmt.Errorf("error logging audit: %w", err)
	}
	
	return nil
}

// GetFeatureFlagStats retrieves statistics for a feature flag
func (r *PostgresRepository) GetFeatureFlagStats(flagKey string) (*models.FeatureFlagStats, error) {
	query := `
		SELECT flag_key, name, enabled, rollout_percentage, total_evaluations,
		       enabled_count, disabled_count, actual_rollout_percentage
		FROM feature_flag_stats 
		WHERE flag_key = $1
	`
	
	var stats models.FeatureFlagStats
	err := r.db.QueryRow(query, flagKey).Scan(
		&stats.FlagKey, &stats.Name, &stats.Enabled, &stats.RolloutPercentage,
		&stats.TotalEvaluations, &stats.EnabledCount, &stats.DisabledCount,
		&stats.ActualRolloutPercentage,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("error getting feature flag stats: %w", err)
	}
	
	return &stats, nil
}

// GetAllFeatureFlagStats retrieves statistics for all feature flags
func (r *PostgresRepository) GetAllFeatureFlagStats() ([]*models.FeatureFlagStats, error) {
	query := `
		SELECT flag_key, name, enabled, rollout_percentage, total_evaluations,
		       enabled_count, disabled_count, actual_rollout_percentage
		FROM feature_flag_stats 
		ORDER BY total_evaluations DESC
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error getting feature flag stats: %w", err)
	}
	defer rows.Close()
	
	var stats []*models.FeatureFlagStats
	for rows.Next() {
		var stat models.FeatureFlagStats
		err := rows.Scan(
			&stat.FlagKey, &stat.Name, &stat.Enabled, &stat.RolloutPercentage,
			&stat.TotalEvaluations, &stat.EnabledCount, &stat.DisabledCount,
			&stat.ActualRolloutPercentage,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning feature flag stats: %w", err)
		}
		stats = append(stats, &stat)
	}
	
	return stats, nil
}

// GetAuditLog retrieves audit log entries for a feature flag
func (r *PostgresRepository) GetAuditLog(flagKey string, limit int) ([]*models.FeatureFlagAudit, error) {
	query := `
		SELECT id, flag_key, action, old_values, new_values, changed_by, changed_at
		FROM feature_flag_audit 
		WHERE flag_key = $1
		ORDER BY changed_at DESC
		LIMIT $2
	`
	
	rows, err := r.db.Query(query, flagKey, limit)
	if err != nil {
		return nil, fmt.Errorf("error getting audit log: %w", err)
	}
	defer rows.Close()
	
	var audits []*models.FeatureFlagAudit
	for rows.Next() {
		var audit models.FeatureFlagAudit
		err := rows.Scan(
			&audit.ID, &audit.FlagKey, &audit.Action, &audit.OldValues,
			&audit.NewValues, &audit.ChangedBy, &audit.ChangedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning audit log: %w", err)
		}
		audits = append(audits, &audit)
	}
	
	return audits, nil
}

// Close closes the database connection
func (r *PostgresRepository) Close() error {
	return r.db.Close()
}
