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

// Package cache provides high-performance, thread-safe, and distributed caching
// of parsed Oxford Common File Layout (OCFL) inventories.
//
// In production digital preservation and repository architectures, relying on an in-library
// inventory cache is generally NOT recommended. Instead, tasks such as indexing, discovery,
// metadata searching, and fast access should be integrated with and handled by the surrounding
// archive management system (e.g. repository catalog, metadata database, or search engine).
//
// In OCFL repositories—especially those backed by cloud object stores like S3 or high-latency
// network filesystems—loading and parsing inventory.json files on every read operation (such as
// GetDetails, OpenFileReader, GetInventory, or validation checks) incurs significant I/O and CPU
// overhead. This package provides a modular [InventoryCache] Service Provider Interface (SPI)
// for standalone tools, scripts, or lightweight applications where no overarching archive catalog exists:
//   - [NoOpInventoryCache]: Zero-allocation no-op implementation when caching is disabled.
//   - [InMemoryInventoryCache]: Thread-safe in-memory LRU/TTL cache with singleflight stampede protection.
//   - [RedisInventoryCache]: Distributed JSON-backed Redis cache for multi-node and Kubernetes deployments.
package cache

import (
	"context"
	"errors"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
)

var (
	// ErrInvalidObjectID is returned when an empty or invalid object ID is supplied to the cache.
	ErrInvalidObjectID = errors.New("object ID cannot be empty")

	// ErrCacheClosed is returned when cache operations are attempted on a closed cache manager.
	ErrCacheClosed = errors.New("inventory cache is closed")
)

// InventoryCache defines the interface for caching parsed OCFL object inventories.
// All implementations must be safe for concurrent use by multiple goroutines.
type InventoryCache interface {
	// Get retrieves the cached HEAD inventory for the given objectID.
	// Returns (inv, true, nil) if found, (nil, false, nil) on cache miss, or (nil, false, err) on error.
	Get(ctx context.Context, objectID string) (inventory.Inventory, bool, error)

	// GetVersion retrieves a cached inventory for a specific version number of objectID.
	// Returns (inv, true, nil) if found, (nil, false, nil) on cache miss, or (nil, false, err) on error.
	GetVersion(ctx context.Context, objectID string, v *inventory.VersionNumber) (inventory.Inventory, bool, error)

	// Put stores the HEAD inventory for an object in the cache.
	// If an entry for the object already exists, it is overwritten.
	Put(ctx context.Context, inv inventory.Inventory) error

	// PutVersion stores a specific version inventory for an object in the cache.
	PutVersion(ctx context.Context, objectID string, v *inventory.VersionNumber, inv inventory.Inventory) error

	// Invalidate removes all cached entries (HEAD and any version entries) for the specified objectID.
	// This should be called whenever an object is updated, modified, or purged.
	Invalidate(ctx context.Context, objectID string) error

	// InvalidateAll removes all entries across all objects from the cache.
	InvalidateAll(ctx context.Context) error

	// Close releases any background resources or connections held by the cache manager.
	Close() error
}
