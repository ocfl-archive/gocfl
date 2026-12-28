---
name: gocfl-caching
description: Guide for configuring and implementing OCFL inventory caching in gocfl. Use when configuring in-memory (S3-FIFO/TTL/singleflight), distributed Redis, or custom InventoryCache providers to eliminate redundant I/O and accelerate object reads in cloud or network storage.
---

# GOCFL Inventory Caching Guide

This skill provides comprehensive instructions for configuring, using, and implementing inventory caching mechanisms in `gocfl`.

---

## 1. Caching Challenges & Architectural Guidance

In the Oxford Common File Layout (OCFL), every read operation (such as `GetDetails`, `OpenFileReader`, `GetInventory`, `ContainsObject`, or validation checks) requires locating, reading, and parsing the `inventory.json` file (and optionally verifying its digest).

In repositories backed by cloud object storage (e.g. Amazon S3, MinIO, Google Cloud Storage, Azure Blob Storage) or high-latency network filesystems (NFS, SMB), loading and parsing `inventory.json` repeatedly introduces overhead:
- **I/O Latency**: Multiple network roundtrips to retrieve manifest files and digests.
- **CPU Overhead**: Repeated JSON unmarshaling and structural validation of large inventory trees.
- **Rate Limits & Costs**: High API request rates on cloud storage providers.

### ⚠️ Architectural Recommendation: Archive System Integration vs. Library Cache

> **IMPORTANT:** In production digital preservation and repository architectures, using `gocfl`'s internal inventory cache is **NOT recommended**.
>
> Instead, such tasks should be **integrated with and handled by the surrounding archive management system** (e.g. digital preservation system, repository catalog, database such as PostgreSQL / MySQL, or search index like Elasticsearch):
>
> 1. **Authoritative State & Preservation Integrity**: An archive system serves as the single source of truth for object metadata, version states, permissions, and catalog indexing. Maintaining a separate, detached cache layer inside a low-level library can introduce consistency and desynchronization risks.
> 2. **Multi-Service & Workflow Cache Invalidation**: Production repositories are frequently accessed by various external tools, ingest workers, migration scripts, and background fixity checkers. An internal library cache will not detect out-of-band updates unless an external synchronization mechanism is maintained.
> 3. **Catalog-Driven Access**: Archive systems should query their own transactional metadata databases or search indices for object discovery, file listings, and version history rather than reading and unmarshaling raw OCFL storage trees on every user query.
> 4. **When `InventoryCache` is Appropriate**: The `pkg/ocfl/cache` SPI in `gocfl` is provided as an optional performance utility for standalone tools, lightweight batch scripts, or read-heavy applications accessing remote cloud storage where no overarching archive management system or database is available.

---

## 2. The `InventoryCache` SPI

Defined in `pkg/ocfl/cache/cache.go`:

```go
package cache

import (
    "context"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
)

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
```

### Standard Error Constants
- `cache.ErrInvalidObjectID`: Returned when an empty or whitespace-only object ID is provided.
- `cache.ErrCacheClosed`: Returned when cache operations are attempted after `Close()` has been called.

---

## 3. Built-In Cache Implementations

### 3.1 `InMemoryInventoryCache` (In-Process S3-FIFO / TTL / SingleFlight)
High-performance, lock-free/low-contention in-memory cache powered by `github.com/maypok86/otter/v2` (state-of-the-art S3-FIFO eviction algorithm with superior hit rates over standard LRU/LFU).

#### Key Features:
- **S3-FIFO Eviction**: Maintains high hit ratio under skewed access patterns with bounded memory usage.
- **SingleFlight Stampede Protection**: Collapses concurrent misses for the same object ID into a single fetch/parse operation.
- **Secondary Object Index**: Maintains an index of cache keys associated with each object ID, enabling instant O(1) invalidation of HEAD and all historical versions upon update.

```go
import (
    "time"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// Initialize in-memory cache with options
inMemCache := cache.NewInMemoryCache(
    cache.WithMemoryCapacity(10_000),             // Max number of cached inventories (default: 10,000)
    cache.WithMemoryTTL(30*time.Minute),          // Expiration TTL (default: 30 minutes, 0 to disable)
    cache.WithMemorySingleFlight(true),           // Stampede suppression (default: true)
    cache.WithMemoryLogger(logger),               // Optional diagnostic logger
)
defer inMemCache.Close()
```

### 3.2 `RedisInventoryCache` (Distributed Redis Caching)
Distributed JSON-serialized inventory cache backed by Redis (`github.com/redis/go-redis/v9`). Ideal for multi-node, clustered, or Kubernetes-based deployments sharing an S3/MinIO OCFL repository.

#### Key Features:
- **Universal Redis Client**: Works with standalone Redis, Redis Sentinel, or Redis Cluster via `redis.UniversalClient`.
- **L1/L2 Multi-Tier Support (`WithRedisLocalCache`)**: Automatically checks a local in-memory L1 cache before performing Redis roundtrips.
- **Namespaced Keys**: Configurable key prefixing (default: `gocfl:inv:`).

```go
import (
    "time"
    "github.com/redis/go-redis/v9"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// 1. Connect Redis client
rdb := redis.NewUniversalClient(&redis.UniversalOptions{
    Addrs: []string{"localhost:6379"},
    DB:    0,
})

// 2. Create L1 in-memory cache for ultra-fast local hits
l1Cache := cache.NewInMemoryCache(
    cache.WithMemoryCapacity(1_000),
    cache.WithMemoryTTL(5*time.Minute),
)

// 3. Create L2 distributed Redis cache
redisCache := cache.NewRedisInventoryCache(
    rdb,
    cache.WithRedisKeyPrefix("gocfl:inv:"),       // Key prefix namespace
    cache.WithRedisTTL(1*time.Hour),             // Redis key expiration (default: 1 hour)
    cache.WithRedisLocalCache(l1Cache),          // Attach L1 local cache
    cache.WithRedisLogger(logger),
)
defer redisCache.Close()
```

### 3.3 `NoOpInventoryCache` (Disabled / Zero-Allocation)
A stateless, zero-allocation implementation of `InventoryCache` that always reports cache misses and ignores stores. Useful when caching is explicitly disabled or during lightweight testing.

```go
import "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"

nopCache := cache.NewNoOpCache()
```

---

## 4. Integrating Cache with GOCFL Repository

The `Repository` facade in `pkg/ocfl/repository.go` natively accepts an `InventoryCache` via `ocfl.WithInventoryCache(cache)`.

### 4.1 Production Repository Setup (Locking + Caching + Metadata Store)

Combining `WithInventoryCache` with `WithObjectLock` and `WithMetadataStore` produces a resilient, cloud-optimized repository setup:

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func main() {
    ctx := context.Background()
    logger := ocfllogger.NewNopLogger()

    // 1. Concurrency control (Locking)
    objLock := lock.NewInMemoryObjectLock()
    defer objLock.Close()

    // 2. Inventory caching (S3-FIFO + SingleFlight)
    invCache := cache.NewInMemoryCache(
        cache.WithMemoryCapacity(20_000),
        cache.WithMemoryTTL(15*time.Minute),
    )
    defer invCache.Close()

    // 3. Open Repository with locking and caching
    repo, err := ocfl.NewRepositoryFromFS(
        ctx,
        storageFS,
        nil,
        logger,
        ocfl.WithObjectLock(objLock),
        ocfl.WithInventoryCache(invCache),
    )
    if err != nil {
        log.Fatalf("failed to open repository: %v", err)
    }
    defer repo.Close()

    // Read operations now hit cache in O(1) time without reading storage
    details, err := repo.GetDetails(ctx, "ark:/12345/record-01")
    if err != nil {
        log.Fatalf("failed to get details: %v", err)
    }
    log.Printf("Object HEAD version: %s (files: %d)", details.Head, details.FileCount)
}
```

### 4.2 Automatic Invalidation During Mutations

When an `InventoryCache` is configured on the `Repository`:
- **Read Operations** (`GetDetails`, `GetInventory`, `OpenFileReader`, `ContainsObject`) check the cache first. If found, storage I/O and JSON decoding are bypassed.
- **Write Operations** (`UpdateObject`, `PutObject`): Automatically update and refresh the cached HEAD inventory upon transaction commit.
- **Purge Operations** (`PurgeObject`): Automatically invoke `cache.Invalidate(ctx, objectID)` to remove all cached entries for the deleted object.

### 4.3 Low-Level StorageRoot Integration

If using the low-level `StorageRoot` API directly:

```go
sr, err := ocfl.LoadStorageRoot(ctx, fsys, nil, nil, logger)
if err != nil {
    log.Fatal(err)
}

// Attach cache to storage root
sr.WithInventoryCache(invCache)

// Objects loaded through sr will now leverage and populate invCache
obj, err := sr.LoadObject(ctx, "record-001")
```

---

## 5. Implementing a Custom `InventoryCache` Provider

To implement an alternative cache backend (e.g. Memcached, Groupcache, BadgerDB, or an embedded disk cache), implement the `cache.InventoryCache` interface.

### Complete Custom Cache Template

```go
package customcache

import (
    "context"
    "sync"

    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
)

type CustomInventoryCache struct {
    mu     sync.RWMutex
    store  map[string]inventory.Inventory
    closed bool
}

func NewCustomInventoryCache() *CustomInventoryCache {
    return &CustomInventoryCache{
        store: make(map[string]inventory.Inventory),
    }
}

func (c *CustomInventoryCache) Get(ctx context.Context, objectID string) (inventory.Inventory, bool, error) {
    if objectID == "" {
        return nil, false, cache.ErrInvalidObjectID
    }
    c.mu.RLock()
    defer c.mu.RUnlock()

    if c.closed {
        return nil, false, cache.ErrCacheClosed
    }

    inv, ok := c.store["head:"+objectID]
    return inv, ok, nil
}

func (c *CustomInventoryCache) GetVersion(ctx context.Context, objectID string, v *inventory.VersionNumber) (inventory.Inventory, bool, error) {
    if objectID == "" {
        return nil, false, cache.ErrInvalidObjectID
    }
    if v == nil {
        return c.Get(ctx, objectID)
    }

    c.mu.RLock()
    defer c.mu.RUnlock()

    if c.closed {
        return nil, false, cache.ErrCacheClosed
    }

    inv, ok := c.store["ver:"+objectID+":"+v.String()]
    return inv, ok, nil
}

func (c *CustomInventoryCache) Put(ctx context.Context, inv inventory.Inventory) error {
    if inv == nil {
        return nil
    }
    objectID := inv.GetID()
    if objectID == "" {
        return cache.ErrInvalidObjectID
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    if c.closed {
        return cache.ErrCacheClosed
    }

    c.store["head:"+objectID] = inv
    return nil
}

func (c *CustomInventoryCache) PutVersion(ctx context.Context, objectID string, v *inventory.VersionNumber, inv inventory.Inventory) error {
    if objectID == "" {
        return cache.ErrInvalidObjectID
    }
    if v == nil {
        return c.Put(ctx, inv)
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    if c.closed {
        return cache.ErrCacheClosed
    }

    c.store["ver:"+objectID+":"+v.String()] = inv
    return nil
}

func (c *CustomInventoryCache) Invalidate(ctx context.Context, objectID string) error {
    if objectID == "" {
        return cache.ErrInvalidObjectID
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    if c.closed {
        return cache.ErrCacheClosed
    }

    delete(c.store, "head:"+objectID)
    // Delete any versioned keys matching prefix
    for k := range c.store {
        if len(k) > len("ver:"+objectID+":") && k[:len("ver:"+objectID+":")] == "ver:"+objectID+":" {
            delete(c.store, k)
        }
    }
    return nil
}

func (c *CustomInventoryCache) InvalidateAll(ctx context.Context) error {
    c.mu.Lock()
    defer c.mu.Unlock()

    if c.closed {
        return cache.ErrCacheClosed
    }

    c.store = make(map[string]inventory.Inventory)
    return nil
}

func (c *CustomInventoryCache) Close() error {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.closed = true
    c.store = nil
    return nil
}

var _ cache.InventoryCache = (*CustomInventoryCache)(nil)
```

---

## 6. Caching Best Practices & System Integration

1. **Prefer Archive System Catalog/Index**: In enterprise architectures, query the overarching archive management system or metadata store (e.g., PostgreSQL/Elasticsearch) for discovery and access rather than caching deserialized OCFL inventories in the library.
2. **Always Invalidate on External Modifications**: If external systems modify OCFL objects without going through the `Repository` facade, call `cache.Invalidate(ctx, objectID)` or use a short TTL.
3. **Enable SingleFlight for Cloud Backends**: Under concurrent burst traffic (e.g., website traffic fetching archive records), `WithMemorySingleFlight(true)` prevents multiple goroutines from fetching and unmarshaling the same S3 `inventory.json` file simultaneously.
4. **Use Multi-Tier Caching in Microservices**: In Kubernetes clusters, pair `InMemoryInventoryCache` as L1 with `RedisInventoryCache` as L2 via `cache.WithRedisLocalCache(l1Cache)`. This eliminates Redis network latency for hot objects while maintaining cluster-wide cache coherence.
5. **Tune Memory Capacity**: S3-FIFO in `otter` operates with negligible memory overhead per entry. A capacity of 10,000 to 50,000 objects typically uses only a few tens of megabytes of RAM depending on inventory complexity.
6. **Always Close Caches**: Call `defer cache.Close()` to ensure background eviction goroutines, connection pools, and singleflight groups are cleanly torn down.
