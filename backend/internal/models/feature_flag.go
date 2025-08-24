package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// FeatureFlag represents a feature flag configuration
type FeatureFlag struct {
	ID               int       `json:"id" db:"id"`
	FlagKey          string    `json:"flag_key" db:"flag_key"`
	Name             string    `json:"name" db:"name"`
	Description      string    `json:"description" db:"description"`
	Enabled          bool      `json:"enabled" db:"enabled"`
	RolloutPercentage int      `json:"rollout_percentage" db:"rollout_percentage"`
	UserWhitelist    StringArray `json:"user_whitelist" db:"user_whitelist"`
	UserBlacklist    StringArray `json:"user_blacklist" db:"user_blacklist"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// FeatureFlagEvaluation represents the result of evaluating a feature flag
type FeatureFlagEvaluation struct {
	FlagKey   string `json:"flag_key"`
	UserID    string `json:"user_id"`
	Enabled   bool   `json:"enabled"`
	Reason    string `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
}

// FeatureFlagAudit represents an audit log entry for feature flag changes
type FeatureFlagAudit struct {
	ID         int             `json:"id" db:"id"`
	FlagKey    string          `json:"flag_key" db:"flag_key"`
	Action     string          `json:"action" db:"action"`
	OldValues  json.RawMessage `json:"old_values" db:"old_values"`
	NewValues  json.RawMessage `json:"new_values" db:"new_values"`
	ChangedBy  string          `json:"changed_by" db:"changed_by"`
	ChangedAt  time.Time       `json:"changed_at" db:"changed_at"`
}

// CreateFeatureFlagRequest represents the request to create a new feature flag
type CreateFeatureFlagRequest struct {
	FlagKey          string      `json:"flag_key" binding:"required"`
	Name             string      `json:"name" binding:"required"`
	Description      string      `json:"description"`
	Enabled          bool        `json:"enabled"`
	RolloutPercentage int        `json:"rollout_percentage" binding:"min=0,max=100"`
	UserWhitelist    StringArray `json:"user_whitelist"`
	UserBlacklist    StringArray `json:"user_blacklist"`
}

// UpdateFeatureFlagRequest represents the request to update a feature flag
type UpdateFeatureFlagRequest struct {
	Name             *string      `json:"name"`
	Description      *string      `json:"description"`
	Enabled          *bool        `json:"enabled"`
	RolloutPercentage *int        `json:"rollout_percentage" binding:"omitempty,min=0,max=100"`
	UserWhitelist    *StringArray `json:"user_whitelist"`
	UserBlacklist    *StringArray `json:"user_blacklist"`
}

// FeatureFlagStats represents statistics for a feature flag
type FeatureFlagStats struct {
	FlagKey                string  `json:"flag_key" db:"flag_key"`
	Name                   string  `json:"name" db:"name"`
	Enabled                bool    `json:"enabled" db:"enabled"`
	RolloutPercentage      int     `json:"rollout_percentage" db:"rollout_percentage"`
	TotalEvaluations       int     `json:"total_evaluations" db:"total_evaluations"`
	EnabledCount           int     `json:"enabled_count" db:"enabled_count"`
	DisabledCount          int     `json:"disabled_count" db:"disabled_count"`
	ActualRolloutPercentage float64 `json:"actual_rollout_percentage" db:"actual_rollout_percentage"`
}

// StringArray is a custom type for PostgreSQL string arrays
type StringArray []string

// Value implements the driver.Valuer interface
func (sa StringArray) Value() (driver.Value, error) {
	if sa == nil {
		return nil, nil
	}
	// Convert to PostgreSQL array format
	if len(sa) == 0 {
		return "{}", nil
	}
	
	// For simple strings without special characters, use unquoted format
	parts := make([]string, len(sa))
	for i, item := range sa {
		// If item contains special characters, quote it
		if strings.ContainsAny(item, `"{}`,) || strings.Contains(item, ",") {
			escaped := strings.ReplaceAll(item, "\\", "\\\\")
			escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
			parts[i] = fmt.Sprintf("\"%s\"", escaped)
		} else {
			parts[i] = item
		}
	}
	
	return fmt.Sprintf("{%s}", strings.Join(parts, ",")), nil
}

// Scan implements the sql.Scanner interface
func (sa *StringArray) Scan(value interface{}) error {
	if value == nil {
		*sa = nil
		return nil
	}



	switch v := value.(type) {
	case []byte:
		// Try JSON first
		if err := json.Unmarshal(v, sa); err == nil {
			return nil
		}
		// If JSON fails, try PostgreSQL array format
		return sa.parsePostgresArray(string(v))
	case string:
		// Try JSON first
		if err := json.Unmarshal([]byte(v), sa); err == nil {
			return nil
		}
		// If JSON fails, try PostgreSQL array format
		return sa.parsePostgresArray(v)
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}
}

// parsePostgresArray parses PostgreSQL array format like {item1,item2}
func (sa *StringArray) parsePostgresArray(s string) error {
	// Remove curly braces
	s = strings.Trim(s, "{}")
	if s == "" {
		*sa = StringArray{}
		return nil
	}
	
	// Split by comma and trim spaces
	items := strings.Split(s, ",")
	result := make(StringArray, len(items))
	for i, item := range items {
		result[i] = strings.TrimSpace(item)
	}
	*sa = result
	return nil
}

// Contains checks if a string array contains a specific value
func (sa StringArray) Contains(value string) bool {
	for _, item := range sa {
		if item == value {
			return true
		}
	}
	return false
}

// EvaluationReason constants
const (
	ReasonWhitelist        = "whitelist"
	ReasonBlacklist        = "blacklist"
	ReasonPercentageRollout = "percentage_rollout"
	ReasonDisabled         = "disabled"
	ReasonEnabled          = "enabled"
)

// AuditAction constants
const (
	ActionCreated = "created"
	ActionUpdated = "updated"
	ActionDeleted = "deleted"
)
