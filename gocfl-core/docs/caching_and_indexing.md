# High-Performance Caching & Metadata Indexing in GOCFL

The `pkg/ocfl/cache` and `pkg/ocfl/metadata` packages provide modular caching and relational indexing Service Provider Interfaces (SPIs) for Oxford Common File Layout (OCFL) repositories.

---

## 1. Motivation, Cloud Challenges & Architectural Guidance

In standard OCFL archival repositories—especially those backed by cloud object storage (Amazon S3, Google Cloud Storage, Ceph, MinIO) or high-latency network filesystems (NFS, SMB, GlusterFS):

1. **Redundant S3 Roundtrips & JSON Deserialization**: Every read operation (`DescribeObject`, `OpenFileReader`, `GetInventory`) typically requires loading and parsing `inventory.json`. In cloud storage, these HTTP GET requests introduce latency (50–150ms per call) and egress/API costs.
2. **Expensive Storage Root Scans**: Answering basic questions like *"Does object `ark:/12345/item-42` exist?"* or *"Stream all 2,000,000 object IDs in the repository"* requires walking directory prefixes over S3 ($O(N)$ HTTP LIST operations).

### ⚠️ Architectural Recommendation: Archive System Integration vs. Library Cache

> **IMPORTANT:** In production digital preservation and repository architectures, relying on an in-library inventory cache is **NOT recommended**.
>
> Instead, indexing, discovery, and fast-access caching should be **integrated with and handled by the surrounding archive management system** (e.g. digital preservation backend, metadata catalog, or database such as PostgreSQL / Elasticsearch):
>
> - **Authoritative Catalog**: The archive system maintains the authoritative catalog of objects, version histories, access rights, and search indices.
> - **Multi-Service Consistency**: Multi-node or external workflows (ingest pipelines, fixity checkers, migration tools) may modify objects out-of-band; library-level caches risk desynchronization unless tied to archive events.
> - **Appropriate Use Cases**: `pkg/ocfl/cache` is primarily intended as an optional low-level performance utility for standalone tools, scripts, or lightweight read-heavy applications where no external archive catalog exists.

To solve scalability challenges, `gocfl` introduces two modular pillars:
- **`InventoryCache` (`pkg/ocfl/cache`)**: In-memory and distributed caching of parsed `inventory.Inventory` instances.
- **`ObjectMetadataStore` (`pkg/ocfl/metadata`)**: $O(1)$ fast relational index (PostgreSQL, MariaDB, MySQL, SQLite, or In-Memory) for object metadata and constant-memory ID streaming.

Both pillars are available across **both the High-Level `Repository` Facade and Low-Level Component APIs**.

---

## 2. Inventory Caching (`pkg/ocfl/cache`)

### 2.1 The `InventoryCache` SPI

```go
type InventoryCache interface {
    // Get retrieves the cached HEAD inventory for the given objectID.
    Get(ctx context.Context, objectID string) (inventory.Inventory, bool, error)

    // GetVersion retrieves a cached inventory for a specific version number.
    GetVersion(ctx context.Context, objectID string, v *inventory.VersionNumber) (inventory.Inventory, bool, error)

    // Put stores the HEAD inventory for an object in the cache.
    Put(ctx context.Context, inv inventory.Inventory) error

    // PutVersion stores a specific version inventory for an object.
    PutVersion(ctx context.Context, objectID string, v *inventory.VersionNumber, inv inventory.Inventory) error

    // Invalidate removes all cached entries (HEAD and all versions) for the objectID.
    Invalidate(ctx context.Context, objectID string) error

    // InvalidateAll clears all entries from the cache.
    InvalidateAll(ctx context.Context) error

    // Close releases background workers or client connections.
    Close() error
}
```

### 2.2 Built-In Implementations

| Implementation | Description | Eviction Strategy | Distributed / Multi-Node |
| :--- | :--- | :--- | :---: |
| `InMemoryInventoryCache` | High-performance in-process cache powered by `github.com/maypok86/otter/v2` | S3-FIFO + TTL Expiration | ❌ |
| `RedisInventoryCache` | Distributed cluster cache backed by `github.com/redis/go-redis/v9` | Redis TTL / Cluster policies | ✅ |
| `NoOpInventoryCache` | Zero-allocation no-op implementation when caching is disabled | None | N/A |

---

### 2.3 In-Memory Cache (Powered by Otter S3-FIFO)

`InMemoryInventoryCache` utilizes the state-of-the-art `otter/v2` caching engine featuring lock-free concurrent reads, S3-FIFO eviction (superior hit ratio compared to standard LRU), and `singleflight.Group` stampede suppression.

```go
import (
    "time"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
)

// Create an in-memory cache holding up to 50,000 inventories with a 1-hour TTL:
invCache := cache.NewInMemoryCache(
    cache.WithMemoryCapacity(50_000),
    cache.WithMemoryTTL(1 * time.Hour),
    cache.WithMemorySingleFlight(true),
)
defer invCache.Close()
```

---

### 2.4 Distributed Redis Cache

`RedisInventoryCache` allows multiple microservices or Kubernetes pods to share deserialized inventories across cluster nodes. It serializes inventories using Go's high-performance `encoding/json/v2` engine and supports an optional L1 local in-memory tier for sub-millisecond retrieval.

```go
import (
    "time"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
    "github.com/redis/go-redis/v9"
)

rdb := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

redisCache := cache.NewRedisInventoryCache(rdb,
    cache.WithRedisKeyPrefix("gocfl:inv:"),
    cache.WithRedisTTL(2 * time.Hour),
    cache.WithRedisLocalCache(cache.NewInMemoryCache(cache.WithMemoryCapacity(5_000))),
)
defer redisCache.Close()
```

---

## 3. Object Metadata Store (`pkg/ocfl/metadata`)

### 3.1 The `ObjectMetadataStore` SPI

```go
type ObjectMetadataStore interface {
    Get(ctx context.Context, objectID string) (*ObjectMetadata, bool, error)
    Put(ctx context.Context, meta *ObjectMetadata) error
    Delete(ctx context.Context, objectID string) error
    Contains(ctx context.Context, objectID string) (bool, error)
    IterObjectIDs(ctx context.Context) iter.Seq2[string, error]
    Count(ctx context.Context) (int64, error)
    Close() error
}
```

Each indexed entry contains structured summary metadata:
```go
type ObjectMetadata struct {
    ObjectID        string
    HeadVersion     *inventory.VersionNumber
    OCFLVersion     version.OCFLVersion
    InventoryDigest string
    DigestAlgorithm checksum.DigestAlgorithm
    StoragePath     string
    LastModified    time.Time
}
```

---

### 3.2 SQL Database Store (`DbMetadataStore`)

`DbMetadataStore` works with standard Go `database/sql` connections (PostgreSQL, MariaDB, MySQL, SQLite) and creates the indexing table automatically.

```go
import (
    "database/sql"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/metadata"
    _ "github.com/jackc/pgx/v5/stdlib"
)

db, err := sql.Open("pgx", "postgres://user:pass@localhost:5432/ocfl_db")
if err != nil {
    log.Fatal(err)
}

metaStore := metadata.NewDbStore(db,
    metadata.WithTableName("ocfl_object_metadata"),
    metadata.WithAutoCreateTable(true),
)
defer metaStore.Close()
```

#### Memory-Efficient ID Streaming (Go 1.23+ `iter.Seq2`)
Because `IterObjectIDs` streams rows directly using `*sql.Rows`, repositories with millions of objects can be iterated with constant $O(1)$ memory:

```go
for objectID, err := range metaStore.IterObjectIDs(ctx) {
    if err != nil {
        log.Printf("error iterating objects: %v", err)
        break
    }
    fmt.Println("Found object:", objectID)
}
```

---

## 4. Low-Level API Integration

You can pass an `InventoryCache` directly to lower-level components (`object.Object`, `storageroot.StorageRoot`, and `object.Loader`):

### 4.1 Attaching Cache to `object.Object`
```go
// Set cache on an Object
obj.WithInventoryCache(invCache)

// When obj.GetLoader().Load() runs:
// 1. Loader checks obj.GetInventoryCache()
// 2. If present, Loader bypasses disk/S3 and returns the cached inventory
// 3. If cache miss, Loader loads inventory.json and automatically populates the cache
```

### 4.2 Automatic Cache Invalidation & Synchronization on Commit
When committing a new version via `object.VersionWriter`:
```go
vw, err := obj.StartUpdate("Commit msg", "Alice", "alice@example.org", false)
if err != nil {
    return err
}
// Add/modify files...
if err := vw.Close(); err != nil {
    return err
}
// -> vw.Close() automatically updates obj.GetInventoryCache() with the newly finalized inventory!
```

### 4.3 Propagating Cache from `StorageRoot`
```go
sr, err := ocfl.LoadStorageRoot(ctx, fsys, extParams, conf, logger)
sr.WithInventoryCache(invCache)
```

---

## 5. High-Level `Repository` Facade Integration

The `Repository` facade orchestrates locking, caching, storage operations, and metadata indexing into a single developer-friendly client:

```go
package main

import (
    "context"
    "database/sql"
    "log"
    "time"

    "github.com/ocfl-archive/filesystem/pkg/osfsrw"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/metadata"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
    "github.com/rs/zerolog"
)

func main() {
    ctx := context.Background()

    // 1. Filesystem & Logger
    zlogger := zerolog.New(zerolog.NewConsoleWriter())
    logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, version.V11, nil)
    fsys, err := osfsrw.NewFS("D:/data/ocfl_root", false, &zlogger)
    if err != nil {
        log.Fatal(err)
    }

    // 2. Distributed Locking & Relational Metadata DB
    db, err := sql.Open("sqlite3", "file:ocfl.db?cache=shared&mode=rwc")
    if err != nil {
        log.Fatal(err)
    }

    dbLock := lock.NewDbObjectLock(db)
    metaStore := metadata.NewDbStore(db)

    // 3. High-Performance In-Memory Cache (Otter S3-FIFO)
    invCache := cache.NewInMemoryCache(
        cache.WithMemoryCapacity(10_000),
        cache.WithMemoryTTL(30 * time.Minute),
    )

    // 4. Build Repository Facade
    repo, err := ocfl.NewRepositoryFromFS(ctx, fsys, nil, logger,
        ocfl.WithObjectLock(dbLock),
        ocfl.WithInventoryCache(invCache),
        ocfl.WithMetadataStore(metaStore),
        ocfl.WithUpgradeOnWrite(),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer repo.Close()

    // Fast O(1) existence check (hits DbMetadataStore index first, then cache, then storage)
    exists, err := repo.ContainsObject(ctx, "ark:/12345/item-001")
    log.Printf("Object exists: %v", exists)

    // Ingest/Update (locks object, writes storage, updates cache, updates metadata index)
    err = repo.UpdateObject(ctx, "ark:/12345/item-001", ocfl.VersionInfo{
        Message: "Adding dataset",
        UserName: "Alice",
    }, func(u ocfl.ObjectUpdater) error {
        return u.AddData([]byte("Sensor payload data"), "data/sensor.csv")
    })
    if err != nil {
        log.Fatal(err)
    }

    // Fast O(1) inventory retrieval (served directly from Otter in-memory cache)
    inv, err := repo.GetInventory(ctx, "ark:/12345/item-001")
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Current HEAD: %s", inv.GetHead())

    // Memory-efficient streaming iteration of millions of objects via SQL rows
    for id, err := range repo.ObjectIDs(ctx) {
        if err != nil {
            log.Fatal(err)
        }
        log.Printf("Discovered ID: %s", id)
    }
}
```

---

## 6. Cache Consistency & Invalidation Rules

`gocfl` guarantees strict cache consistency:
- **Writes (`UpdateObject`, `PutObject`)**: When a new version is committed, the cache is automatically updated with the newly generated `inventory.Inventory`.
- **Purge (`PurgeObject`)**: When an object is deleted, all cached inventory entries (HEAD and all version numbers) are purged immediately, and its metadata index record is deleted.
- **Upgrades (`UpgradeObject`, `WithUpgradeOnWrite`)**: Transformed inventory specifications are re-cached with updated digests.
- **Zero Overhead when Disabled**: Passing `nil` or using default options defaults to `NoOpInventoryCache` and `NoOpMetadataStore` without runtime cost.
