package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/feature-flags/backend/internal/models"
	"github.com/go-redis/redis/v8"
)

// RedisCache implements the Cache interface using Redis
type RedisCache struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisCache creates a new Redis cache instance
func NewRedisCache(addr, password string, db int) *RedisCache {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &RedisCache{
		client: client,
		ctx:    context.Background(),
	}
}

// GetFeatureFlag retrieves a feature flag from cache
func (c *RedisCache) GetFeatureFlag(flagKey string) (*models.FeatureFlag, error) {
	key := fmt.Sprintf("flag:%s", flagKey)
	
	data, err := c.client.Get(c.ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("error getting from cache: %w", err)
	}
	
	var flag models.FeatureFlag
	if err := json.Unmarshal([]byte(data), &flag); err != nil {
		return nil, fmt.Errorf("error unmarshaling flag: %w", err)
	}
	
	return &flag, nil
}

// SetFeatureFlag stores a feature flag in cache
func (c *RedisCache) SetFeatureFlag(flag *models.FeatureFlag, ttl time.Duration) error {
	key := fmt.Sprintf("flag:%s", flag.FlagKey)
	
	data, err := json.Marshal(flag)
	if err != nil {
		return fmt.Errorf("error marshaling flag: %w", err)
	}
	
	err = c.client.Set(c.ctx, key, data, ttl).Err()
	if err != nil {
		return fmt.Errorf("error setting cache: %w", err)
	}
	
	return nil
}

// DeleteFeatureFlag removes a feature flag from cache
func (c *RedisCache) DeleteFeatureFlag(flagKey string) error {
	key := fmt.Sprintf("flag:%s", flagKey)
	
	err := c.client.Del(c.ctx, key).Err()
	if err != nil {
		return fmt.Errorf("error deleting from cache: %w", err)
	}
	
	return nil
}

// GetAllFeatureFlags retrieves all feature flags from cache
func (c *RedisCache) GetAllFeatureFlags() ([]*models.FeatureFlag, error) {
	pattern := "flag:*"
	
	keys, err := c.client.Keys(c.ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("error getting keys: %w", err)
	}
	
	if len(keys) == 0 {
		return []*models.FeatureFlag{}, nil
	}
	
	// Get all flags in a single pipeline
	pipe := c.client.Pipeline()
	cmds := make(map[string]*redis.StringCmd)
	
	for _, key := range keys {
		cmds[key] = pipe.Get(c.ctx, key)
	}
	
	_, err = pipe.Exec(c.ctx)
	if err != nil {
		return nil, fmt.Errorf("error executing pipeline: %w", err)
	}
	
	var flags []*models.FeatureFlag
	for _, cmd := range cmds {
		if cmd.Err() == redis.Nil {
			continue // Skip missing keys
		}
		
		data, err := cmd.Result()
		if err != nil {
			continue // Skip errors
		}
		
		var flag models.FeatureFlag
		if err := json.Unmarshal([]byte(data), &flag); err != nil {
			continue // Skip invalid data
		}
		
		flags = append(flags, &flag)
	}
	
	return flags, nil
}

// SetAllFeatureFlags stores all feature flags in cache
func (c *RedisCache) SetAllFeatureFlags(flags []*models.FeatureFlag, ttl time.Duration) error {
	if len(flags) == 0 {
		return nil
	}
	
	pipe := c.client.Pipeline()
	
	for _, flag := range flags {
		key := fmt.Sprintf("flag:%s", flag.FlagKey)
		data, err := json.Marshal(flag)
		if err != nil {
			return fmt.Errorf("error marshaling flag: %w", err)
		}
		
		pipe.Set(c.ctx, key, data, ttl)
	}
	
	_, err := pipe.Exec(c.ctx)
	if err != nil {
		return fmt.Errorf("error executing pipeline: %w", err)
	}
	
	return nil
}

// ClearAllFeatureFlags removes all feature flags from cache
func (c *RedisCache) ClearAllFeatureFlags() error {
	pattern := "flag:*"
	
	keys, err := c.client.Keys(c.ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("error getting keys: %w", err)
	}
	
	if len(keys) > 0 {
		err = c.client.Del(c.ctx, keys...).Err()
		if err != nil {
			return fmt.Errorf("error deleting keys: %w", err)
		}
	}
	
	return nil
}

// Ping checks if Redis is available
func (c *RedisCache) Ping() error {
	_, err := c.client.Ping(c.ctx).Result()
	if err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}
	return nil
}

// Close closes the Redis connection
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// GetStats returns cache statistics
func (c *RedisCache) GetStats() (map[string]interface{}, error) {
	info := c.client.Info(c.ctx, "stats")
	if info.Err() != nil {
		return nil, fmt.Errorf("error getting redis info: %w", info.Err())
	}
	
	// Parse basic stats
	stats := make(map[string]interface{})
	stats["connected_clients"] = c.client.PoolStats()
	
	// Get cache size
	keys, err := c.client.Keys(c.ctx, "flag:*").Result()
	if err != nil {
		return nil, fmt.Errorf("error getting keys: %w", err)
	}
	stats["cached_flags"] = len(keys)
	
	return stats, nil
}
