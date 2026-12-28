// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cache

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"sync"
	"time"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/redis/go-redis/v9"
)

// DefaultRedisKeyPrefix is the default prefix applied to Redis keys.
const DefaultRedisKeyPrefix = "gocfl:inv:"

// DefaultRedisTTL is the default expiration time for Redis inventory entries.
const DefaultRedisTTL = 1 * time.Hour

// RedisOption configures a [RedisInventoryCache] instance.
type RedisOption func(*RedisInventoryCache)

// WithRedisKeyPrefix sets the namespace prefix used for keys stored in Redis.
// Defaults to "gocfl:inv:".
func WithRedisKeyPrefix(prefix string) RedisOption {
	return func(r *RedisInventoryCache) {
		if prefix != "" {
			r.keyPrefix = prefix
		}
	}
}

// WithRedisTTL sets the time-to-live for cached inventories in Redis.
// Defaults to 1 hour. Set to 0 for no expiration.
func WithRedisTTL(ttl time.Duration) RedisOption {
	return func(r *RedisInventoryCache) {
		r.ttl = ttl
	}
}

// WithRedisLocalCache configures an optional L1 in-memory cache to reduce Redis roundtrips.
func WithRedisLocalCache(local InventoryCache) RedisOption {
	return func(r *RedisInventoryCache) {
		r.localCache = local
	}
}

// WithRedisLogger sets the logger for Redis cache events.
func WithRedisLogger(logger ocfllogger.OCFLLogger) RedisOption {
	return func(r *RedisInventoryCache) {
		r.logger = logger
	}
}

// InventoryFactoryFunc constructs an empty [inventory.Inventory] for a given OCFL version.
type InventoryFactoryFunc func(ctx context.Context, ver version.OCFLVersion) inventory.Inventory

// WithRedisInventoryFactory sets the factory used to instantiate inventories when deserializing from Redis.
func WithRedisInventoryFactory(fn InventoryFactoryFunc) RedisOption {
	return func(r *RedisInventoryCache) {
		r.invFactory = fn
	}
}

type redisInventoryPayload struct {
	Version version.OCFLVersion `json:"version"`
	Data    []byte              `json:"data"`
}

// RedisInventoryCache is a distributed implementation of [InventoryCache] backed by Redis.
// It allows multiple cluster nodes or microservice instances to share deserialized OCFL inventory state.
type RedisInventoryCache struct {
	client     redis.UniversalClient
	keyPrefix  string
	ttl        time.Duration
	localCache InventoryCache
	invFactory InventoryFactoryFunc
	logger     ocfllogger.OCFLLogger

	mu     sync.RWMutex
	closed bool
}

// NewRedisInventoryCache creates a new distributed Redis inventory cache.
func NewRedisInventoryCache(client redis.UniversalClient, opts ...RedisOption) *RedisInventoryCache {
	r := &RedisInventoryCache{
		client:    client,
		keyPrefix: DefaultRedisKeyPrefix,
		ttl:       DefaultRedisTTL,
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

func (r *RedisInventoryCache) redisHeadKey(objectID string) string {
	return fmt.Sprintf("%shead:%s", r.keyPrefix, objectID)
}

func (r *RedisInventoryCache) redisVersionKey(objectID string, v *inventory.VersionNumber) string {
	if v == nil {
		return r.redisHeadKey(objectID)
	}
	return fmt.Sprintf("%sver:%s:%s", r.keyPrefix, objectID, v.String())
}

func (r *RedisInventoryCache) redisPattern(objectID string) string {
	return fmt.Sprintf("%s*:%s*", r.keyPrefix, objectID)
}

// Get retrieves the cached HEAD inventory for the given objectID.
func (r *RedisInventoryCache) Get(ctx context.Context, objectID string) (inventory.Inventory, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	// 1. Check L1 local cache if available
	if r.localCache != nil {
		if inv, found, err := r.localCache.Get(ctx, objectID); err == nil && found {
			return inv, true, nil
		}
	}

	// 2. Query Redis
	return r.getByKey(ctx, r.redisHeadKey(objectID), objectID)
}

// GetVersion retrieves a cached inventory for a specific version number.
func (r *RedisInventoryCache) GetVersion(ctx context.Context, objectID string, v *inventory.VersionNumber) (inventory.Inventory, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	if r.localCache != nil {
		if inv, found, err := r.localCache.GetVersion(ctx, objectID, v); err == nil && found {
			return inv, true, nil
		}
	}

	return r.getByKey(ctx, r.redisVersionKey(objectID, v), objectID)
}

func (r *RedisInventoryCache) getByKey(ctx context.Context, redisKey, objectID string) (inventory.Inventory, bool, error) {
	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return nil, false, ErrCacheClosed
	}
	r.mu.RUnlock()

	data, err := r.client.Get(ctx, redisKey).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, false, nil
		}
		return nil, false, errors.Wrapf(err, "failed to get key '%s' from redis", redisKey)
	}

	var payload redisInventoryPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, false, errors.Wrapf(err, "failed to unmarshal redis inventory payload for key '%s'", redisKey)
	}

	if r.invFactory == nil {
		return nil, false, errors.New("inventory factory function is not configured on redis inventory cache")
	}

	inv := r.invFactory(ctx, payload.Version)
	if inv == nil {
		return nil, false, errors.Errorf("inventory factory returned nil for version '%s'", payload.Version)
	}

	if err := json.Unmarshal(payload.Data, inv); err != nil {
		return nil, false, errors.Wrapf(err, "failed to unmarshal inventory json for key '%s'", redisKey)
	}

	if err := inv.Finalize(false); err != nil {
		return nil, false, errors.Wrapf(err, "failed to finalize deserialized inventory for key '%s'", redisKey)
	}

	// Populate L1 cache on hit
	if r.localCache != nil {
		_ = r.localCache.Put(ctx, inv)
	}

	return inv, true, nil
}

// Put stores the HEAD inventory for an object in Redis.
func (r *RedisInventoryCache) Put(ctx context.Context, inv inventory.Inventory) error {
	if inv == nil {
		return errors.New("cannot cache nil inventory")
	}
	objectID := inv.GetID()
	if objectID == "" {
		return ErrInvalidObjectID
	}

	return r.putByKey(ctx, r.redisHeadKey(objectID), inv)
}

// PutVersion stores a specific version inventory in Redis.
func (r *RedisInventoryCache) PutVersion(ctx context.Context, objectID string, v *inventory.VersionNumber, inv inventory.Inventory) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}
	if inv == nil {
		return errors.New("cannot cache nil inventory")
	}

	return r.putByKey(ctx, r.redisVersionKey(objectID, v), inv)
}

func (r *RedisInventoryCache) putByKey(ctx context.Context, redisKey string, inv inventory.Inventory) error {
	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return ErrCacheClosed
	}
	r.mu.RUnlock()

	invBytes, _, err := inv.Bytes()
	if err != nil {
		return errors.Wrap(err, "failed to serialize inventory for redis cache")
	}

	payload := redisInventoryPayload{
		Version: inv.GetOCFLVersion(),
		Data:    invBytes,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return errors.Wrap(err, "failed to marshal redis inventory payload")
	}

	if err := r.client.Set(ctx, redisKey, payloadBytes, r.ttl).Err(); err != nil {
		return errors.Wrapf(err, "failed to write key '%s' to redis", redisKey)
	}

	if r.localCache != nil {
		_ = r.localCache.Put(ctx, inv)
	}

	return nil
}

// Invalidate removes all cached entries for the specified objectID from Redis and local cache.
func (r *RedisInventoryCache) Invalidate(ctx context.Context, objectID string) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}

	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return ErrCacheClosed
	}
	r.mu.RUnlock()

	if r.localCache != nil {
		_ = r.localCache.Invalidate(ctx, objectID)
	}

	// Delete direct head key
	headKey := r.redisHeadKey(objectID)
	_ = r.client.Del(ctx, headKey).Err()

	// Scan and delete any version keys for this objectID
	iter := r.client.Scan(ctx, 0, r.redisPattern(objectID), 100).Iterator()
	var keysToDelete []string
	for iter.Next(ctx) {
		keysToDelete = append(keysToDelete, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return errors.Wrapf(err, "failed to scan redis keys for pattern '%s'", r.redisPattern(objectID))
	}

	if len(keysToDelete) > 0 {
		if err := r.client.Del(ctx, keysToDelete...).Err(); err != nil {
			return errors.Wrapf(err, "failed to delete keys from redis: %v", keysToDelete)
		}
	}

	return nil
}

// InvalidateAll deletes all keys matching the prefix from Redis.
func (r *RedisInventoryCache) InvalidateAll(ctx context.Context) error {
	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return ErrCacheClosed
	}
	r.mu.RUnlock()

	if r.localCache != nil {
		_ = r.localCache.InvalidateAll(ctx)
	}

	pattern := fmt.Sprintf("%s*", r.keyPrefix)
	iter := r.client.Scan(ctx, 0, pattern, 200).Iterator()
	var keysToDelete []string
	for iter.Next(ctx) {
		keysToDelete = append(keysToDelete, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return errors.Wrapf(err, "failed to scan redis keys for pattern '%s'", pattern)
	}

	if len(keysToDelete) > 0 {
		if err := r.client.Del(ctx, keysToDelete...).Err(); err != nil {
			return errors.Wrap(err, "failed to flush keys from redis")
		}
	}

	return nil
}

// Close closes the local cache and marks the Redis cache manager as closed.
func (r *RedisInventoryCache) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil
	}

	r.closed = true
	if r.localCache != nil {
		return r.localCache.Close()
	}
	return nil
}

var _ InventoryCache = (*RedisInventoryCache)(nil)
