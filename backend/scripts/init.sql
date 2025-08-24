-- Feature Flags Database Schema
-- This script initializes the database with the required tables

-- Create feature_flags table
CREATE TABLE IF NOT EXISTS feature_flags (
    id SERIAL PRIMARY KEY,
    flag_key VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    enabled BOOLEAN DEFAULT false,
    rollout_percentage INTEGER DEFAULT 0 CHECK (rollout_percentage >= 0 AND rollout_percentage <= 100),
    user_whitelist TEXT[], -- Array of user IDs that always get the feature
    user_blacklist TEXT[], -- Array of user IDs that never get the feature
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create feature_flag_audit table for tracking changes
CREATE TABLE IF NOT EXISTS feature_flag_audit (
    id SERIAL PRIMARY KEY,
    flag_key VARCHAR(255) NOT NULL,
    action VARCHAR(50) NOT NULL, -- 'created', 'updated', 'deleted'
    old_values JSONB,
    new_values JSONB,
    changed_by VARCHAR(255),
    changed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create feature_flag_evaluations table for analytics
CREATE TABLE IF NOT EXISTS feature_flag_evaluations (
    id SERIAL PRIMARY KEY,
    flag_key VARCHAR(255) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    enabled BOOLEAN NOT NULL,
    reason VARCHAR(100) NOT NULL, -- 'whitelist', 'blacklist', 'percentage_rollout', 'disabled'
    evaluated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_feature_flags_key ON feature_flags(flag_key);
CREATE INDEX IF NOT EXISTS idx_feature_flags_enabled ON feature_flags(enabled);
CREATE INDEX IF NOT EXISTS idx_feature_flag_audit_key ON feature_flag_audit(flag_key);
CREATE INDEX IF NOT EXISTS idx_feature_flag_audit_changed_at ON feature_flag_audit(changed_at);
CREATE INDEX IF NOT EXISTS idx_feature_flag_evaluations_key ON feature_flag_evaluations(flag_key);
CREATE INDEX IF NOT EXISTS idx_feature_flag_evaluations_user_id ON feature_flag_evaluations(user_id);
CREATE INDEX IF NOT EXISTS idx_feature_flag_evaluations_evaluated_at ON feature_flag_evaluations(evaluated_at);

-- Create function to update the updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger to automatically update updated_at
CREATE TRIGGER update_feature_flags_updated_at 
    BEFORE UPDATE ON feature_flags 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- Insert some sample feature flags
INSERT INTO feature_flags (flag_key, name, description, enabled, rollout_percentage, user_whitelist, user_blacklist) VALUES
('new-ui', 'New User Interface', 'Rollout of the new user interface design', true, 25, ARRAY['admin', 'test-user'], ARRAY['legacy-user']),
('beta-features', 'Beta Features', 'Access to experimental features', false, 0, ARRAY['beta-tester'], ARRAY[]::text[]),
('dark-mode', 'Dark Mode', 'Enable dark mode for all users', true, 100, ARRAY[]::text[], ARRAY[]::text[]),
('advanced-search', 'Advanced Search', 'New search functionality with filters', true, 50, ARRAY['power-user'], ARRAY[]::text[]);

-- Create a view for flag statistics
CREATE OR REPLACE VIEW feature_flag_stats AS
SELECT 
    ff.id,
    ff.flag_key,
    ff.name,
    ff.enabled,
    ff.rollout_percentage,
    COUNT(ffe.id) as total_evaluations,
    COUNT(CASE WHEN ffe.enabled = true THEN 1 END) as enabled_count,
    COUNT(CASE WHEN ffe.enabled = false THEN 1 END) as disabled_count,
    COALESCE(
        ROUND(
            (COUNT(CASE WHEN ffe.enabled = true THEN 1 END)::DECIMAL / 
             NULLIF(COUNT(ffe.id), 0) * 100), 2
        ), 0
    ) as actual_rollout_percentage
FROM feature_flags ff
LEFT JOIN feature_flag_evaluations ffe ON ff.flag_key = ffe.flag_key
GROUP BY ff.id, ff.flag_key, ff.name, ff.enabled, ff.rollout_percentage;
