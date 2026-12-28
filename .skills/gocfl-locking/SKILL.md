---
name: gocfl-locking
description: Guide for implementing and configuring concurrency control and locking mechanisms in gocfl. Use when configuring in-memory, database (PostgreSQL/MySQL/SQLite), or Redis locks, or when building custom ObjectLock providers for multi-node/clustered OCFL repositories.
---

# GOCFL Locking & Concurrency Control

This skill provides comprehensive instructions for configuring, using, and implementing concurrency control and locking mechanisms in `gocfl`.

---

## 1. Concurrency Challenges in OCFL

OCFL objects rely on sequentially versioned directories (`v1`, `v2`, `v3`, ...) and inventory manifests (`inventory.json` + `inventory.json.sha512`). 

In multi-pod, clustered, or concurrent environments (e.g., Kubernetes workers, ingest microservices sharing network storage or S3 buckets), simultaneous writes to the same object ID can lead to:
- Conflicting inventory versions (two nodes creating `v2` concurrently).
- Broken version lineage or corrupted manifests.
- Incomplete or overwritten payload files in the staging area.

To prevent corruption, `gocfl` provides the **`lock.ObjectLock`** SPI (Service Provider Interface) in `pkg/ocfl/lock`.

---

## 2. The `ObjectLock` SPI

Defined in `pkg/ocfl/lock/lock.go`:

```go
package lock

import "context"

type UnlockFunc func() error

type ObjectLock interface {
    // Exclusive write locks
    Lock(ctx context.Context, objectID string) (UnlockFunc, error)
    TryLock(ctx context.Context, objectID string) (UnlockFunc, bool, error)
    DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error

    // Shared read locks
    RLock(ctx context.Context, objectID string) (UnlockFunc, error)
    TryRLock(ctx context.Context, objectID string) (UnlockFunc, bool, error)
    DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error

    // Shutdown and resource cleanup
    Close() error
}
```

### Standard Error Constants
- `lock.ErrLockTimeout`: Lock could not be acquired within the timeout or context deadline.
- `lock.ErrLockCancelled`: Acquisition interrupted by context cancellation.
- `lock.ErrLockHeld`: Lock is already held by another owner (returned by `TryLock`).
- `lock.ErrLockNotHeld`: Attempted to release or heartbeat a lock not owned by caller.
- `lock.ErrInvalidObjectID`: Empty object ID supplied.
- `lock.ErrClosed`: Operations attempted on a closed lock manager.

---

## 3. Built-In Lock Implementations

### 3.1 `InMemoryObjectLock` (In-Process Concurrency)
High-performance read-write lock manager using weighted semaphores striped by object ID. Automatically reclaims memory when an object ID's reference count drops to zero.

```go
import "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"

// Create in-memory lock
memLock := lock.NewInMemoryObjectLock()
defer memLock.Close()

// Use in transactional closure
err := memLock.DoInWriteLock(ctx, "obj-12345", func(ctx context.Context) error {
    // perform safe writes on obj-12345
    return nil
})
```

### 3.2 `DbObjectLock` (Distributed Database Locking)
Enterprise-grade distributed locking backed by any standard SQL database (`PostgreSQL`, `MySQL`, `MariaDB`, `SQLite`, `Oracle`, `SQL Server`) via `database/sql`.

#### Key Features:
- **TTL Leases**: Locks automatically expire if a node crashes, preventing permanent deadlocks.
- **Heartbeats**: A background goroutine refreshes active leases periodically.
- **Two-Tier Locking (`WithLocalLock(true)`)**: Synchronizes goroutines inside the same process using an in-memory lock before querying the database, drastically reducing DB query load and connection contention.
- **Auto Table Creation (`WithAutoCreateTable(true)`)**: Automatically creates the lock schema (`ocfl_object_lock`) on first use.

```go
import (
    "database/sql"
    "time"

    _ "github.com/lib/pq" // or pgx / mysql / sqlite3
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

db, err := sql.Open("postgres", "postgres://user:pass@localhost:5432/ocfl_db?sslmode=disable")
if err != nil {
    // handle error
}

dbLock := lock.NewDbObjectLock(
    db,
    lock.WithTableName("ocfl_object_lock"),          // Table name
    lock.WithLockTTL(30*time.Second),                // Lease duration
    lock.WithHeartbeatInterval(10*time.Second),       // Lease refresh frequency
    lock.WithRetryInterval(50*time.Millisecond, 250*time.Millisecond), // Jitter backoff
    lock.WithLocalLock(true),                        // Two-tier in-process sync
    lock.WithAutoCreateTable(true),                  // Auto create table
    lock.WithLogger(logger),
)
defer dbLock.Close()
```

### 3.3 `RedisObjectLock` (Distributed Redis Locking)
Distributed locking using Redis key leases with exponential backoff retry and automatic heartbeat renewals.

```go
import (
    "time"

    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/redis/go-redis/v9"
)

rdb := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

redisLock := lock.NewRedisObjectLock(
    rdb,
    lock.WithRedisKeyPrefix("gocfl:locks:"),
    lock.WithRedisLockTTL(30*time.Second),
    lock.WithRedisHeartbeatInterval(10*time.Second),
    lock.WithRedisLocalLock(true),
    lock.WithRedisLogger(logger),
)
defer redisLock.Close()
```

### 3.4 `NoOpLock` (Single-Threaded / Externally Synchronized)
A zero-overhead lock manager for CLI tools or single-threaded batch processors.

```go
noLock := lock.NewNoOpLock()
```

---

## 4. Integrating Locks with GOCFL Repository

Pass the configured `ObjectLock` into `ocfl.NewRepository` or `ocfl.NewRepositoryFromFS` using the `ocfl.WithObjectLock` functional option:

```go
import (
    "context"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
)

ctx := context.Background()

// Initialize lock provider
dbLock := lock.NewDbObjectLock(db, lock.WithLocalLock(true))
defer dbLock.Close()

// Create repository with distributed locking enabled
repo, err := ocfl.NewRepositoryFromFS(
    ctx,
    storageFS,
    nil,
    logger,
    ocfl.WithObjectLock(dbLock),
)
if err != nil {
    // handle error
}
defer repo.Close()

// Every UpdateObject, PutObject, DescribeObject, and PurgeObject is now automatically synchronized!
err = repo.UpdateObject(ctx, "obj-42", ocfl.VersionInfo{
    Message: "Concurrent-safe update",
}, func(u ocfl.ObjectUpdater) error {
    return u.AddData([]byte("New content"), "document.pdf")
})
```

---

## 5. Implementing a Custom `ObjectLock` Provider

To implement a custom lock provider (e.g. backed by Consul, etcd, AWS DynamoDB Lock Client, ZooKeeper, or Linux `flock`), implement all methods of `lock.ObjectLock`.

### Complete Custom Lock Template (e.g., Consul / etcd / Key-Value Store)

```go
package customlock

import (
    "context"
    "sync"
    "time"

    "emperror.dev/errors"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type CustomObjectLock struct {
    mu          sync.Mutex
    closed      bool
    localLock   *lock.InMemoryObjectLock
    logger      ocfllogger.OCFLLogger
    leaseTTL    time.Duration
}

func NewCustomObjectLock(logger ocfllogger.OCFLLogger) *CustomObjectLock {
    return &CustomObjectLock{
        localLock: lock.NewInMemoryObjectLock(),
        logger:    logger,
        leaseTTL:  30 * time.Second,
    }
}

func (c *CustomObjectLock) Lock(ctx context.Context, objectID string) (lock.UnlockFunc, error) {
    if objectID == "" {
        return nil, lock.ErrInvalidObjectID
    }

    c.mu.Lock()
    if c.closed {
        c.mu.Unlock()
        return nil, lock.ErrClosed
    }
    c.mu.Unlock()

    // 1. Acquire local in-process lock first (Tier 1)
    localUnlock, err := c.localLock.Lock(ctx, objectID)
    if err != nil {
        return nil, err
    }

    // 2. Acquire remote/distributed lock (Tier 2) with retry
    remoteUnlock, err := c.acquireRemoteLock(ctx, objectID)
    if err != nil {
        _ = localUnlock()
        return nil, err
    }

    // Return combined idempotent release callback
    var once sync.Once
    return func() error {
        var errRemote, errLocal error
        once.Do(func() {
            errRemote = remoteUnlock()
            errLocal = localUnlock()
        })
        return errors.Combine(errRemote, errLocal)
    }, nil
}

func (c *CustomObjectLock) TryLock(ctx context.Context, objectID string) (lock.UnlockFunc, bool, error) {
    if objectID == "" {
        return nil, false, lock.ErrInvalidObjectID
    }

    localUnlock, acquired, err := c.localLock.TryLock(ctx, objectID)
    if err != nil || !acquired {
        return nil, acquired, err
    }

    remoteUnlock, acquired, err := c.tryAcquireRemoteLock(ctx, objectID)
    if err != nil || !acquired {
        _ = localUnlock()
        return nil, acquired, err
    }

    var once sync.Once
    return func() error {
        var errRemote, errLocal error
        once.Do(func() {
            errRemote = remoteUnlock()
            errLocal = localUnlock()
        })
        return errors.Combine(errRemote, errLocal)
    }, true, nil
}

func (c *CustomObjectLock) RLock(ctx context.Context, objectID string) (lock.UnlockFunc, error) {
    return c.Lock(ctx, objectID) // fallback to exclusive lock if shared locks are unsupported by backend
}

func (c *CustomObjectLock) TryRLock(ctx context.Context, objectID string) (lock.UnlockFunc, bool, error) {
    return c.TryLock(ctx, objectID)
}

func (c *CustomObjectLock) DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
    unlock, err := c.Lock(ctx, objectID)
    if err != nil {
        return err
    }
    defer func() { _ = unlock() }()
    return fn(ctx)
}

func (c *CustomObjectLock) DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
    unlock, err := c.RLock(ctx, objectID)
    if err != nil {
        return err
    }
    defer func() { _ = unlock() }()
    return fn(ctx)
}

func (c *CustomObjectLock) Close() error {
    c.mu.Lock()
    defer c.mu.Unlock()
    if c.closed {
        return nil
    }
    c.closed = true
    return c.localLock.Close()
}

// Helpers for remote backend interaction
func (c *CustomObjectLock) acquireRemoteLock(ctx context.Context, objectID string) (lock.UnlockFunc, error) {
    // Connect to external coordinator (e.g. Consul/etcd/DynamoDB) and poll until acquired or ctx cancelled
    return func() error {
        // Release external lock lease
        return nil
    }, nil
}

func (c *CustomObjectLock) tryAcquireRemoteLock(ctx context.Context, objectID string) (lock.UnlockFunc, bool, error) {
    // Non-blocking attempt on remote backend
    return func() error { return nil }, true, nil
}
```

---

## 6. Distributed Locking Best Practices

1. **Lease Duration vs. Heartbeat**: Set TTL to at least 3x the heartbeat interval (e.g., TTL = 30s, Heartbeat = 10s). This ensures a single dropped packet or transient network spike does not prematurely expire the lease.
2. **Context Deadlines**: Always supply a `context.Context` with an appropriate timeout or deadline when calling `Lock()` to avoid indefinite blocking during partitions.
3. **Idempotent Unlocks**: Ensure `UnlockFunc` is idempotent (e.g., using `sync.Once`) so it is safe to invoke repeatedly in error-recovery and `defer` blocks.
4. **Two-Tier Synchronization**: Always enable `WithLocalLock(true)` or `WithRedisLocalLock(true)` in multi-goroutine services to eliminate unnecessary network roundtrips to DB/Redis when synchronizing goroutines within the same node.
5. **Graceful Shutdown**: Call `lockManager.Close()` upon application termination to stop background heartbeat goroutines and release active connection pools.
