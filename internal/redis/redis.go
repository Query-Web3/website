package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"query-web3/internal/config"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisService provides Redis caching operations
type RedisService struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisService creates a new Redis service
func NewRedisService(cfg *config.RedisConfig) (*RedisService, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.GetRedisAddr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	ctx := context.Background()

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisService{
		client: client,
		ctx:    ctx,
	}, nil
}

// Get retrieves value from Redis
func (r *RedisService) Get(key string) ([]byte, error) {
	val, err := r.client.Get(r.ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil // Key doesn't exist
	}
	return val, err
}

// Set stores value in Redis with expiration
func (r *RedisService) Set(key string, value interface{}, expiration time.Duration) error {
	var data []byte
	var err error

	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		data, err = json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
	}

	return r.client.Set(r.ctx, key, data, expiration).Err()
}

// Delete removes key from Redis
func (r *RedisService) Delete(key string) error {
	return r.client.Del(r.ctx, key).Err()
}

// Exists checks if key exists in Redis
func (r *RedisService) Exists(key string) (bool, error) {
	result, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// GetJSON retrieves and unmarshals JSON value from Redis
func (r *RedisService) GetJSON(key string, target interface{}) (bool, error) {
	data, err := r.Get(key)
	if err != nil {
		return false, err
	}
	if data == nil {
		return false, nil
	}

	if err := json.Unmarshal(data, target); err != nil {
		return false, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return true, nil
}

// SetJSON marshals and stores value as JSON in Redis
func (r *RedisService) SetJSON(key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return r.Set(key, data, expiration)
}

// Close closes the Redis connection
func (r *RedisService) Close() error {
	return r.client.Close()
}

// CacheService provides high-level caching operations
type CacheService struct {
	redis *RedisService
}

// NewCacheService creates a new cache service
func NewCacheService(redis *RedisService) *CacheService {
	return &CacheService{
		redis: redis,
	}
}

// CacheKey generates cache key for different data types
type CacheKey string

const (
	// Metadata cache keys
	CacheKeyChains      CacheKey = "chains"
	CacheKeyAssetTypes  CacheKey = "asset_types"
	CacheKeyReturnTypes CacheKey = "return_types"
	CacheKeyStatCycles  CacheKey = "stat_cycles"
	CacheKeyTokens      CacheKey = "tokens:%s:%s" // chain:asset_type

	// Query result cache keys
	CacheKeyVolTxns CacheKey = "vol_txns:%s:%s:%s:%s"       // from_date:to_date:chain:cycle
	CacheKeyYield   CacheKey = "yield:%s:%s:%s:%s:%s:%d:%d" // date:chain:asset_type:return_type:token:page:page_size
)

// GenerateKey generates cache key with parameters
func (c CacheKey) GenerateKey(params ...interface{}) string {
	return fmt.Sprintf(string(c), params...)
}

// GetMetadata retrieves metadata from cache or falls back to database
func (cs *CacheService) GetMetadata(key CacheKey, target interface{}, fallback func() (interface{}, error), expiration time.Duration) error {
	cacheKey := key.GenerateKey()

	// Try to get from cache
	found, err := cs.redis.GetJSON(cacheKey, target)
	if err != nil {
		return fmt.Errorf("failed to get from cache: %w", err)
	}

	if found {
		return nil
	}

	// Fallback to database
	data, err := fallback()
	if err != nil {
		return err
	}

	// Store in cache
	if err := cs.redis.SetJSON(cacheKey, data, expiration); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Warning: failed to cache data: %v\n", err)
	}

	// Copy data to target
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	return json.Unmarshal(dataBytes, target)
}

// InvalidateMetadata invalidates metadata cache
func (cs *CacheService) InvalidateMetadata(key CacheKey, params ...interface{}) error {
	cacheKey := key.GenerateKey(params...)
	return cs.redis.Delete(cacheKey)
}

// GetQueryResult retrieves query result from cache or falls back to database
func (cs *CacheService) GetQueryResult(key CacheKey, target interface{}, fallback func() (interface{}, error), expiration time.Duration) error {
	cacheKey := key.GenerateKey()

	// Try to get from cache
	found, err := cs.redis.GetJSON(cacheKey, target)
	if err != nil {
		return fmt.Errorf("failed to get from cache: %w", err)
	}

	if found {
		return nil
	}

	// Fallback to database
	data, err := fallback()
	if err != nil {
		return err
	}

	// Store in cache
	if err := cs.redis.SetJSON(cacheKey, data, expiration); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Warning: failed to cache query result: %v\n", err)
	}

	// Copy data to target
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	return json.Unmarshal(dataBytes, target)
}

// InvalidateQueryResult invalidates query result cache
func (cs *CacheService) InvalidateQueryResult(key CacheKey, params ...interface{}) error {
	cacheKey := key.GenerateKey(params...)
	return cs.redis.Delete(cacheKey)
}

// Close closes the cache service
func (cs *CacheService) Close() error {
	return cs.redis.Close()
}
