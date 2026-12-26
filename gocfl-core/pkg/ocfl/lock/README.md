# GOCFL Object Locking Package (`pkg/ocfl/lock`)

The `pkg/ocfl/lock` package provides concurrency control and distributed locking primitives for OCFL repositories and objects.

## Overview

- **`ObjectLock` SPI**: Central interface defining `Lock`, `Unlock`, `RLock`, `RUnlock`, `TryLock`, `TryRLock`, `DoInWriteLock`, and `DoInReadLock`.
- **`InMemoryObjectLock`**: High-performance in-process read/write semaphore with key striping and automatic refcount garbage collection.
- **`DbObjectLock`**: Multi-node relational database lock via `database/sql` (PostgreSQL, MariaDB, MySQL, SQLite) featuring lease TTLs, automatic heartbeats, and safe crash recovery (lock stealing).
- **`RedisObjectLock`**: High-throughput distributed Redis lock adapter using `github.com/bsm/redislock`.
- **`NoOpLock`**: Lightweight no-op implementation for single-threaded or externally partitioned workloads.

## Integration

For high-level usage, pass any `ObjectLock` implementation to the `Repository` facade:

```go
repo := ocfl.NewRepository(sr, logger,
    ocfl.WithObjectLock(dbLock),
)
```

For detailed documentation, architectural diagrams, and database schemas, see **[Concurrency & Distributed Locking Guide](../../../docs/locking.md)**.
