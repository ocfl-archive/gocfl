# GOCFL High-Level Repository Facade (`pkg/ocfl/repository`)

The `pkg/ocfl/repository` package provides an optional, unified, high-level developer experience facade for interacting with Oxford Common File Layout (OCFL) Storage Roots and Objects.

## Overview

Inspired by the client architecture of `ocfl-java` (`OcflRepository`), this package encapsulates storage layout resolution, object lifecycle management, transactional updates, streaming reads, concurrent validation, and lazy iteration behind a clean API.

### Key Components

- **`Repository`**: Central interface for high-level repository operations.
- **`ObjectUpdater`**: Fluent callback interface for transactional additions, replacements, renames, and deletions in `UpdateObject`.
- **`ObjectDetails`**: Summary and metadata descriptors for OCFL objects.
- **`VersionInfo`**: Commit metadata (message, author name, author address) for object updates.
- **Functional Options**:
  - `WithObjectLock`: In-process, database, or Redis locking for serialized writes.
  - `WithInventoryCache`: In-memory or Redis caching of parsed inventories.
  - `WithMetadataStore`: O(1) relational indexing for fast queries and ID streaming.
  - `WithUpgradeOnWrite`: Transparent object specification upgrades during writes.

## Usage Example

```go
package main

import (
    "context"
    "log"

    "github.com/ocfl-archive/filesystem/pkg/osfsrw"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/repository"
)

func main() {
    ctx := context.Background()

    // 1. Open or connect to StorageRoot
    storageFS, err := osfsrw.NewFS("/path/to/ocfl-root", false, nil)
    if err != nil {
        log.Fatal(err)
    }

    // 2. Instantiate repository facade with locking
    repo, err := repository.NewFromFS(ctx, storageFS, nil, logger,
        repository.WithObjectLock(lock.NewInMemoryObjectLock()),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer repo.Close()

    // 3. Create or update an object
    err = repo.UpdateObject(ctx, "item-001", repository.VersionInfo{
        Message:     "Initial ingest",
        UserName:    "Alice",
        UserAddress: "mailto:alice@example.org",
    }, func(u repository.ObjectUpdater) error {
        return u.AddData([]byte("Hello OCFL"), "readme.txt")
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

For complete documentation and sequence diagrams, see the **[Repository Facade Guide](../../../docs/repository_facade.md)**.
