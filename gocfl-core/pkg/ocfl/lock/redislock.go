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

package lock

import (
	"context"
	"fmt"
	"sync"
	"time"

	"emperror.dev/errors"
	"github.com/bsm/redislock"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/redis/go-redis/v9"
)

// RedisOption configures a [RedisObjectLock] instance.
type RedisOption func(*RedisObjectLock)

// WithRedisKeyPrefix sets the key prefix used for lock entries in Redis.
// Defaults to "gocfl:lock:".
func WithRedisKeyPrefix(prefix string) RedisOption {
	return func(r *RedisObjectLock) {
		if prefix != "" {
			r.keyPrefix = prefix
		}
	}
}

// WithRedisLockTTL sets the expiration lease duration for locks stored in Redis.
// Defaults to 30 seconds.
func WithRedisLockTTL(ttl time.Duration) RedisOption {
	return func(r *RedisObjectLock) {
		if ttl > 0 {
			r.lockTTL = ttl
		}
	}
}

// WithRedisHeartbeatInterval sets the interval at which active Redis lock leases are refreshed.
// Defaults to 10 seconds.
func WithRedisHeartbeatInterval(interval time.Duration) RedisOption {
	return func(r *RedisObjectLock) {
		if interval > 0 {
			r.heartbeatInterval = interval
		}
	}
}

// WithRedisRetryStrategy sets the retry backoff strategy when attempting to acquire a lock in Redis.
// Defaults to exponential backoff with jitter (50ms to 250ms).
func WithRedisRetryStrategy(strategy redislock.RetryStrategy) RedisOption {
	return func(r *RedisObjectLock) {
		if strategy != nil {
			r.retryStrategy = strategy
		}
	}
}

// WithRedisLocalLock enables or disables two-tier in-process locking before hitting Redis.
// Defaults to true.
func WithRedisLocalLock(enabled bool) RedisOption {
	return func(r *RedisObjectLock) {
		r.useLocalLock = enabled
	}
}

// WithRedisLogger sets the optional logger for diagnostic messages.
func WithRedisLogger(logger ocfllogger.OCFLLogger) RedisOption {
	return func(r *RedisObjectLock) {
		r.logger = logger
	}
}

// RedisObjectLock is a distributed Redis-backed implementation of [ObjectLock].
// It coordinates exclusive access to OCFL objects across clustered nodes using Redis.
type RedisObjectLock struct {
	client            redis.UniversalClient
	locker            *redislock.Client
	keyPrefix         string
	lockTTL           time.Duration
	heartbeatInterval time.Duration
	retryStrategy     redislock.RetryStrategy
	useLocalLock      bool
	localLock         *InMemoryObjectLock
	logger            ocfllogger.OCFLLogger

	mu          sync.Mutex
	closed      bool
	activeLocks map[string]context.CancelFunc
}

// NewRedisObjectLock creates a new distributed Redis object lock manager.
func NewRedisObjectLock(client redis.UniversalClient, opts ...RedisOption) *RedisObjectLock {
	r := &RedisObjectLock{
		client:            client,
		locker:            redislock.New(client),
		keyPrefix:         "gocfl:lock:",
		lockTTL:           30 * time.Second,
		heartbeatInterval: 10 * time.Second,
		retryStrategy:     redislock.ExponentialBackoff(50*time.Millisecond, 250*time.Millisecond),
		useLocalLock:      true,
		localLock:         NewInMemoryObjectLock(),
		activeLocks:       make(map[string]context.CancelFunc),
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

func (r *RedisObjectLock) lockKey(objectID string) string {
	return fmt.Sprintf("%s%s", r.keyPrefix, objectID)
}

func (r *RedisObjectLock) startHeartbeat(ctx context.Context, lock *redislock.Lock, objectID string) {
	ticker := time.NewTicker(r.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = lock.Refresh(ctx, r.lockTTL, nil)
		}
	}
}

// Lock acquires an exclusive write lock for objectID in Redis, blocking until acquired or ctx is cancelled.
func (r *RedisObjectLock) Lock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}

	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, ErrClosed
	}
	r.mu.Unlock()

	var localUnlock UnlockFunc
	if r.useLocalLock && r.localLock != nil {
		var err error
		localUnlock, err = r.localLock.Lock(ctx, objectID)
		if err != nil {
			return nil, err
		}
	}

	key := r.lockKey(objectID)
	lock, err := r.locker.Obtain(ctx, key, r.lockTTL, &redislock.Options{
		RetryStrategy: r.retryStrategy,
	})
	if err != nil {
		if localUnlock != nil {
			_ = localUnlock()
		}
		if errors.Is(err, redislock.ErrNotObtained) {
			return nil, ErrLockTimeout
		}
		return nil, errors.Wrapf(err, "failed to obtain Redis lock for '%s'", objectID)
	}

	hbCtx, hbCancel := context.WithCancel(context.Background())
	r.mu.Lock()
	r.activeLocks[objectID] = hbCancel
	r.mu.Unlock()

	go r.startHeartbeat(hbCtx, lock, objectID)

	var once sync.Once
	return func() error {
		var finalErr error
		once.Do(func() {
			hbCancel()
			r.mu.Lock()
			delete(r.activeLocks, objectID)
			r.mu.Unlock()

			releaseErr := lock.Release(context.Background())
			if errors.Is(releaseErr, redislock.ErrLockNotHeld) {
				releaseErr = nil
			}

			var locErr error
			if localUnlock != nil {
				locErr = localUnlock()
			}
			finalErr = errors.Combine(releaseErr, locErr)
		})
		return finalErr
	}, nil
}

// TryLock attempts to acquire an exclusive write lock for objectID without blocking.
func (r *RedisObjectLock) TryLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, false, ErrClosed
	}
	r.mu.Unlock()

	var localUnlock UnlockFunc
	if r.useLocalLock && r.localLock != nil {
		var acquired bool
		var err error
		localUnlock, acquired, err = r.localLock.TryLock(ctx, objectID)
		if err != nil {
			return nil, false, err
		}
		if !acquired {
			return nil, false, nil
		}
	}

	key := r.lockKey(objectID)
	lock, err := r.locker.Obtain(ctx, key, r.lockTTL, nil)
	if err != nil {
		if localUnlock != nil {
			_ = localUnlock()
		}
		if errors.Is(err, redislock.ErrNotObtained) {
			return nil, false, nil
		}
		return nil, false, errors.Wrapf(err, "failed to try Redis lock for '%s'", objectID)
	}

	hbCtx, hbCancel := context.WithCancel(context.Background())
	r.mu.Lock()
	r.activeLocks[objectID] = hbCancel
	r.mu.Unlock()

	go r.startHeartbeat(hbCtx, lock, objectID)

	var once sync.Once
	return func() error {
		var finalErr error
		once.Do(func() {
			hbCancel()
			r.mu.Lock()
			delete(r.activeLocks, objectID)
			r.mu.Unlock()

			releaseErr := lock.Release(context.Background())
			if errors.Is(releaseErr, redislock.ErrLockNotHeld) {
				releaseErr = nil
			}

			var locErr error
			if localUnlock != nil {
				locErr = localUnlock()
			}
			finalErr = errors.Combine(releaseErr, locErr)
		})
		return finalErr
	}, true, nil
}

// RLock acquires a shared read lock for objectID.
func (r *RedisObjectLock) RLock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}

	if r.useLocalLock && r.localLock != nil {
		return r.localLock.RLock(ctx, objectID)
	}

	return r.Lock(ctx, objectID)
}

// TryRLock attempts to acquire a shared read lock for objectID without blocking.
func (r *RedisObjectLock) TryRLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	if r.useLocalLock && r.localLock != nil {
		return r.localLock.TryRLock(ctx, objectID)
	}

	return r.TryLock(ctx, objectID)
}

// DoInWriteLock acquires an exclusive write lock for objectID, executes fn, and releases the lock.
func (r *RedisObjectLock) DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	unlock, err := r.Lock(ctx, objectID)
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()
	return fn(ctx)
}

// DoInReadLock acquires a shared read lock for objectID, executes fn, and releases the lock.
func (r *RedisObjectLock) DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	unlock, err := r.RLock(ctx, objectID)
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()
	return fn(ctx)
}

// Close shuts down the Redis lock manager and releases any active background heartbeats.
func (r *RedisObjectLock) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.closed = true
	for _, cancel := range r.activeLocks {
		cancel()
	}
	r.activeLocks = make(map[string]context.CancelFunc)

	if r.localLock != nil {
		_ = r.localLock.Close()
	}
	return nil
}
