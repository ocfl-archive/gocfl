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
	"fmt"
	"sync"
	"time"

	"emperror.dev/errors"
	"github.com/maypok86/otter/v2"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"golang.org/x/sync/singleflight"
)

// DefaultMemoryCapacity is the default maximum number of inventory entries stored in memory.
const DefaultMemoryCapacity = 10_000

// DefaultMemoryTTL is the default time-to-live for cached inventory items.
const DefaultMemoryTTL = 30 * time.Minute

// MemoryOption configures an [InMemoryInventoryCache] instance.
type MemoryOption func(*InMemoryInventoryCache)

// WithMemoryCapacity sets the maximum number of inventory entries before S3-FIFO eviction occurs.
// Defaults to 10,000.
func WithMemoryCapacity(capacity int) MemoryOption {
	return func(m *InMemoryInventoryCache) {
		if capacity > 0 {
			m.capacity = capacity
		}
	}
}

// WithMemoryTTL sets the expiration lease duration for cached inventories.
// Set to 0 to disable automatic expiration. Defaults to 30 minutes.
func WithMemoryTTL(ttl time.Duration) MemoryOption {
	return func(m *InMemoryInventoryCache) {
		m.ttl = ttl
	}
}

// WithMemorySingleFlight enables or disables singleflight stampede suppression.
// Defaults to true.
func WithMemorySingleFlight(enabled bool) MemoryOption {
	return func(m *InMemoryInventoryCache) {
		m.useSingleFlight = enabled
	}
}

// WithMemoryLogger sets the optional logger for diagnostic messages.
func WithMemoryLogger(logger ocfllogger.OCFLLogger) MemoryOption {
	return func(m *InMemoryInventoryCache) {
		m.logger = logger
	}
}

// InMemoryInventoryCache is a high-performance, thread-safe S3-FIFO/TTL implementation of [InventoryCache]
// powered by github.com/maypok86/otter/v2.
// It provides lock-free/low-contention lookups, O(1) eviction, and singleflight stampede suppression.
type InMemoryInventoryCache struct {
	capacity        int
	ttl             time.Duration
	useSingleFlight bool
	logger          ocfllogger.OCFLLogger

	cache *otter.Cache[string, inventory.Inventory]
	mu    sync.RWMutex

	// objectIndex is a secondary index mapping an objectID to the set of all cache keys
	// associated with that object (e.g. "head:<objectID>" and "ver:<objectID>:<version>").
	// Because the underlying otter.Cache is a flat key-value store with no native prefix
	// or tag-based deletion, objectIndex enables Invalidate() to efficiently discover
	// and evict all cached inventory variants (HEAD and historical versions) for a given
	// object without scanning the entire cache.
	objectIndex map[string]map[string]struct{}

	sfGroup singleflight.Group
	closed  bool
}

// NewInMemoryCache creates a new in-memory S3-FIFO/TTL inventory cache with the provided options.
func NewInMemoryCache(opts ...MemoryOption) *InMemoryInventoryCache {
	m := &InMemoryInventoryCache{
		capacity:        DefaultMemoryCapacity,
		ttl:             DefaultMemoryTTL,
		useSingleFlight: true,
		objectIndex:     make(map[string]map[string]struct{}),
	}

	for _, opt := range opts {
		opt(m)
	}

	options := &otter.Options[string, inventory.Inventory]{
		MaximumSize: m.capacity,
	}
	if m.ttl > 0 {
		options.ExpiryCalculator = otter.ExpiryWriting[string, inventory.Inventory](m.ttl)
	}

	c, err := otter.New(options)
	if err != nil {
		c = otter.Must(&otter.Options[string, inventory.Inventory]{MaximumSize: m.capacity})
	}
	m.cache = c

	return m
}

func headKey(objectID string) string {
	return "head:" + objectID
}

func versionKey(objectID string, v *inventory.VersionNumber) string {
	if v == nil {
		return headKey(objectID)
	}
	return fmt.Sprintf("ver:%s:%s", objectID, v.String())
}

// Get retrieves the cached HEAD inventory for the given objectID.
func (m *InMemoryInventoryCache) Get(_ context.Context, objectID string) (inventory.Inventory, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	m.mu.RLock()
	if m.closed {
		m.mu.RUnlock()
		return nil, false, ErrCacheClosed
	}
	m.mu.RUnlock()

	inv, found := m.cache.GetIfPresent(headKey(objectID))
	return inv, found, nil
}

// GetVersion retrieves a cached inventory for a specific version number.
func (m *InMemoryInventoryCache) GetVersion(_ context.Context, objectID string, v *inventory.VersionNumber) (inventory.Inventory, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	m.mu.RLock()
	if m.closed {
		m.mu.RUnlock()
		return nil, false, ErrCacheClosed
	}
	m.mu.RUnlock()

	inv, found := m.cache.GetIfPresent(versionKey(objectID, v))
	return inv, found, nil
}

// Put stores the HEAD inventory for an object in the cache.
func (m *InMemoryInventoryCache) Put(_ context.Context, inv inventory.Inventory) error {
	if inv == nil {
		return errors.New("cannot cache nil inventory")
	}
	objectID := inv.GetID()
	if objectID == "" {
		return ErrInvalidObjectID
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return ErrCacheClosed
	}

	key := headKey(objectID)
	m.cache.Set(key, inv)
	m.addKeyToObjectID(objectID, key)

	return nil
}

// PutVersion stores a specific version inventory for an object in the cache.
func (m *InMemoryInventoryCache) PutVersion(_ context.Context, objectID string, v *inventory.VersionNumber, inv inventory.Inventory) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}
	if inv == nil {
		return errors.New("cannot cache nil inventory")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return ErrCacheClosed
	}

	key := versionKey(objectID, v)
	m.cache.Set(key, inv)
	m.addKeyToObjectID(objectID, key)

	return nil
}

// addKeyToObjectID registers a cache key (such as "head:<objectID>" or "ver:<objectID>:<version>")
// under the corresponding objectID in objectIndex for secondary tracking and grouped invalidation.
// Note: Caller must hold m.mu Lock.
func (m *InMemoryInventoryCache) addKeyToObjectID(objectID, key string) {
	if _, ok := m.objectIndex[objectID]; !ok {
		m.objectIndex[objectID] = make(map[string]struct{})
	}
	m.objectIndex[objectID][key] = struct{}{}
}

// Invalidate removes all cached entries for the specified objectID.
// It uses objectIndex to look up and evict all version-specific cache keys (e.g. "ver:<objectID>:v1")
// in addition to the HEAD inventory key ("head:<objectID>").
func (m *InMemoryInventoryCache) Invalidate(_ context.Context, objectID string) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return ErrCacheClosed
	}

	m.cache.Invalidate(headKey(objectID))
	if keys, exists := m.objectIndex[objectID]; exists {
		for key := range keys {
			m.cache.Invalidate(key)
		}
		delete(m.objectIndex, objectID)
	}

	return nil
}

// InvalidateAll clears all entries from the in-memory cache.
func (m *InMemoryInventoryCache) InvalidateAll(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return ErrCacheClosed
	}

	m.cache.InvalidateAll()
	m.objectIndex = make(map[string]map[string]struct{})

	return nil
}

// Len returns the estimated number of cached inventory entries.
func (m *InMemoryInventoryCache) Len() int {
	return m.cache.EstimatedSize()
}

// SingleFlightGroup returns the internal singleflight group for coordinating concurrent loads.
func (m *InMemoryInventoryCache) SingleFlightGroup() *singleflight.Group {
	return &m.sfGroup
}

// Close marks the cache as closed and frees all memory entries.
func (m *InMemoryInventoryCache) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil
	}

	m.closed = true
	m.cache.StopAllGoroutines()
	m.cache.InvalidateAll()
	m.objectIndex = nil

	return nil
}

var _ InventoryCache = (*InMemoryInventoryCache)(nil)
