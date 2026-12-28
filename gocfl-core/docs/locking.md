# Concurrency Control & Distributed Locking in GOCFL

The `pkg/ocfl/lock` package provides a unified locking Service Provider Interface (SPI) and built-in lock implementations for managing concurrent access to OCFL objects in single-process, multi-threaded, and distributed multi-node environments.

---

## 1. Concurrency Challenges in OCFL

OCFL (Oxford Common File Layout) relies on an append-only, filesystem-based storage structure where each object contains a root `inventory.json` and a series of immutable version directories (`v1/`, `v2/`, etc.).

When multiple goroutines, worker processes, or microservice cluster nodes attempt to modify or read the same OCFL object simultaneously:
- **Concurrent Writes (Race Conditions)**: Two writers attempting to create `v2` concurrently can overwrite each other's files, corrupt the root `inventory.json`, or leave orphaned data in the storage root.
- **Read-While-Write Inconsistencies**: A reader accessing an object during an active `inventory.json` rewrite or sidecar digest recalculation could observe a partial state.

To guarantee ACID-like consistency and prevent lost updates, `gocfl` provides the `ObjectLock` SPI and integrates it seamlessly into the high-level `Repository` facade.

---

## 2. The `ObjectLock` SPI

All lock implementations in `gocfl` implement the `lock.ObjectLock` interface:

```go
type ObjectLock interface {
    // Write (Exclusive) Locks
    Lock(ctx context.Context, objectID string) error
    Unlock(ctx context.Context, objectID string) error
    TryLock(ctx context.Context, objectID string) error

    // Read (Shared) Locks
    RLock(ctx context.Context, objectID string) error
    RUnlock(ctx context.Context, objectID string) error
    TryRLock(ctx context.Context, objectID string) error

    // Scoped Helper Execution
    DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error
    DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error
}
```

### Standard Error Constants
- `lock.ErrLockTimeout`: The lock could not be acquired before the context deadline or timeout expired.
- `lock.ErrLockNotHeld`: An attempt was made to unlock an object that was not locked by the caller.
- `lock.ErrLockConflict`: Immediate lock acquisition failed during a non-blocking `TryLock` or `TryRLock`.

---

## 3. Built-In Lock Implementations

| Implementation | Use Case | Backend Requirements | Multi-Node / Cluster |
| :--- | :--- | :--- | :---: |
| `InMemoryObjectLock` | In-process concurrency across goroutines | None (standard Go memory) | ❌ |
| `DbObjectLock` | Distributed locking across servers/containers | Relational DB (`database/sql`) | ✅ |
| `RedisObjectLock` | High-throughput distributed cloud locks | Redis Cluster / standalone | ✅ |
| `NoOpLock` | Single-threaded or externally synchronized | None | N/A |

---

### 3.1 `InMemoryObjectLock` (In-Process Concurrency)

`InMemoryObjectLock` provides read/write locking across goroutines within a single application process using weighted semaphores (`golang.org/x/sync/semaphore`).

**Key Features**:
- Fine-grained object ID key-striping.
- `context.Context` cancellation and deadline support.
- Automatic reference counting and memory cleanup for unlocked object keys.

```go
import (
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
)

memLock := lock.NewInMemoryObjectLock()
```

---

### 3.2 `DbObjectLock` (Distributed Database Locking)

`DbObjectLock` enables distributed locking across multiple cluster nodes by storing leases in an `ocfl_object_lock` SQL table using Go's standard `database/sql` package (PostgreSQL, MariaDB, MySQL, SQLite).

**How it works**:
1. **Local Pre-Synchronization**: An internal `InMemoryObjectLock` first serializes requests within the local process, reducing database query contention.
2. **Lease TTL & Heartbeats**: When a write lock is acquired, an entry is written with a lease expiration timestamp (`expires_at`). A background goroutine automatically extends the lease at regular heartbeat intervals.
3. **Safe Lock Stealing**: If a cluster node crashes without releasing its lock, other nodes can safely take over the expired lease after `leaseTTL` has elapsed.

```go
import (
    "database/sql"
    "time"

    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    _ "github.com/jackc/pgx/v5/stdlib"
)

db, err := sql.Open("pgx", "postgres://user:pass@localhost:5432/ocfl_db")
if err != nil {
    log.Fatal(err)
}

dbLock, err := lock.NewDbObjectLock(db,
    lock.WithTableName("ocfl_object_lock"),
    lock.WithLeaseTTL(30 * time.Second),
    lock.WithHeartbeatInterval(5 * time.Second),
    lock.WithPollInterval(200 * time.Millisecond),
)
if err != nil {
    log.Fatal(err)
}
defer dbLock.Close()
```

#### Database Schema (DDL)

**PostgreSQL**:
```sql
CREATE TABLE IF NOT EXISTS ocfl_object_lock (
    object_id   VARCHAR(1024) PRIMARY KEY,
    owner_id    VARCHAR(255) NOT NULL,
    locked_at   TIMESTAMPTZ NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ocfl_lock_expires ON ocfl_object_lock (expires_at);
```

**MySQL / MariaDB**:
```sql
CREATE TABLE IF NOT EXISTS ocfl_object_lock (
    object_id   VARCHAR(767) PRIMARY KEY,
    owner_id    VARCHAR(255) NOT NULL,
    locked_at   DATETIME(6) NOT NULL,
    expires_at  DATETIME(6) NOT NULL,
    INDEX idx_ocfl_lock_expires (expires_at)
) ENGINE=InnoDB;
```

**SQLite**:
```sql
CREATE TABLE IF NOT EXISTS ocfl_object_lock (
    object_id   TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    locked_at   TEXT NOT NULL,
    expires_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ocfl_lock_expires ON ocfl_object_lock (expires_at);
```

---

### 3.3 `RedisObjectLock` (Distributed Redis Locking)

`RedisObjectLock` uses Redis and the industry-standard `github.com/bsm/redislock` package to manage distributed locks across high-throughput cloud environments.

```go
import (
    "time"

    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/redis/go-redis/v9"
)

rdb := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

redisLock := lock.NewRedisObjectLock(rdb,
    lock.WithRedisKeyPrefix("ocfl:lock:"),
    lock.WithRedisTTL(30 * time.Second),
    lock.WithRedisPollInterval(200 * time.Millisecond),
)
```

---

### 3.4 `NoOpLock`

`NoOpLock` implements the `ObjectLock` interface with empty operations. It is used when concurrency control is disabled or managed at an outer layer (e.g. queue partitioning).

```go
noLock := lock.NewNoOpLock()
```

---

## 4. Integrating Locks with the `Repository` Facade

The `Repository` facade accepts an `ObjectLock` via the functional option `WithObjectLock`:

```go
repo := ocfl.NewRepository(sr, logger,
    ocfl.WithObjectLock(dbLock),
)
```

### Automatic Lock Scoping
When an `ObjectLock` is configured on the `Repository`, the following operations are automatically synchronized:

| Repository Method | Lock Type | Scope |
| :--- | :--- | :--- |
| `UpdateObject` | **Exclusive (Write)** | Entire transaction (directory check, version staging, inventory commit) |
| `PutObject` | **Exclusive (Write)** | Entire ingest transaction |
| `UpgradeObject` | **Exclusive (Write)** | Object Namaste update & root inventory rewrite |
| `PurgeObject` | **Exclusive (Write)** | Object folder deletion |
| `DescribeObject` | **Shared (Read)** | Reading object version and inventory metadata |
| `OpenFileReader` | **Shared (Read)** | Reading logical path and opening file handle |

---

## 5. Direct Usage Example

You can also use an `ObjectLock` directly in your application code:

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

err := objLock.DoInWriteLock(ctx, "urn:item:001", func(ctx context.Context) error {
    // Critical section for urn:item:001
    return performCustomObjectMutation(ctx)
})
if err != nil {
    log.Fatalf("failed inside lock: %v", err)
}
```
