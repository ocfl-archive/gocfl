# OCFL Repository Facade

The `Repository` facade in `pkg/ocfl/repository` provides a unified, high-level developer experience for interacting with OCFL (Oxford Common File Layout) Storage Roots and Objects.

---

## Background & Inspiration

The `Repository` facade in `gocfl` is inspired by the design of the original **[ocfl-java](https://github.com/OCFL/ocfl-java)** client library (specifically `OcflRepository`).

In `ocfl-java`, developers interact with a centralized repository client that hides the internal mechanics of storage root discovery, storage layout path resolutions, inventory hashing, transactional staging, and version tree construction behind a clean and intuitive API.

### Optional High-Level Abstraction

The `Repository` facade is **completely optional**:
- **When to use the `Repository` facade**: For most archival applications, microservices, and ingest pipelines that need simple, robust, and transactional object operations (`PutObject`, `UpdateObject`, `GetObject`, `OpenFileReader`, `ValidateRepository`, `ObjectIDs`) without managing low-level component lifecycles.
- **When to use direct low-level APIs**: When fine-grained control is required over custom extension hooks, low-level inventory manipulations, custom validation listeners, or manual version writer parameters, developers can continue using `storageroot.StorageRoot`, `object.Object`, and their respective loaders/initializers directly. You can also access the underlying `StorageRoot` at any time via `repo.StorageRoot()`.

---

## Architecture

The `Repository` facade wraps a `storageroot.StorageRoot` and coordinates interactions between `object.Object`, `object.VersionWriter`, `object.Extractor`, and `appendfs.FS`.

```mermaid
classDiagram
    direction TB

    class Repository {
        <<interface>>
        +io.Closer
        +ContainsObject(ctx, id) (bool, error)
        +DescribeObject(ctx, id) (*ObjectDetails, error)
        +PutObject(ctx, id, sourceFS, info) error
        +UpdateObject(ctx, id, info, updateFn) error
        +GetObject(ctx, id, destFS, ver) error
        +OpenFileReader(ctx, id, logicalPath) (io.ReadCloser, error)
        +ListObjectIDs(ctx) ([]string, error)
        +ObjectIDs(ctx) iter.Seq2~string, error~
        +ValidateObject(ctx, id) error
        +ValidateRepository(ctx) error
        +UpgradeObject(ctx, id, targetVersion) error
        +PurgeObject(ctx, id) error
        +StorageRoot() StorageRoot
    }

    class ObjectUpdater {
        <<interface>>
        +AddData(data, logicalPath) error
        +AddReader(r, logicalPath) error
        +AddFolder(sourceFS) error
        +DeleteFile(logicalPath) error
        +RenameFile(sourcePath, destPath) error
    }

    class ObjectDetails {
        +string ID
        +OCFLVersion OCFLVersion
        +VersionNumber Head
        +DigestAlgorithm DigestAlgorithm
        +Metadata Metadata
    }

    class VersionInfo {
        +string Message
        +string UserName
        +string UserAddress
    }

    class defaultRepository {
        -sr StorageRoot
        -logger OCFLLogger
        -lock ObjectLock
        -upgradeOnWrite bool
        -targetVersion OCFLVersion
    }

    class StorageRoot {
        <<interface>>
        +GetReadFS() fs.FS
        +GetWriteFS() appendfs.FS
        +IdToFolder(id) (string, error)
        +ObjectExists(id) (bool, error)
        +Check() error
    }

    class Object {
        <<interface>>
        +StartUpdate(msg, user, addr, echo) (VersionWriter, error)
        +GetExtractor() Extractor
        +GetInventory() Inventory
        +Close() error
    }

    Repository <|.. defaultRepository : implements
    defaultRepository o-- StorageRoot : wraps
    defaultRepository ..> Object : orchestrates
    defaultRepository ..> ObjectUpdater : provides in UpdateObject
    Repository ..> ObjectDetails : returns
    Repository ..> VersionInfo : consumes
```

---

## Workflows & Sequence Diagrams

### 1. Ingesting & Updating an Object (`UpdateObject`)

When creating or modifying an object, `UpdateObject` manages directory resolution, object initialization, version writer acquisition, and committing the change atomically within a closure.

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Repo as Repository (defaultRepository)
    participant SR as StorageRoot
    participant Obj as Object
    participant VW as VersionWriter
    participant Updater as ObjectUpdater

    Client->>Repo: UpdateObject(ctx, id, info, updateFn)
    Repo->>SR: IdToFolder(id)
    SR-->>Repo: folderPath
    Repo->>SR: ObjectExists(id)
    alt Object does not exist
        Repo->>Obj: InitObject(objFS, version, id, digest)
    else Object exists
        Repo->>Obj: LoadObject(objFS)
    end
    Repo->>Obj: StartUpdate(msg, user, addr)
    Obj-->>Repo: VersionWriter
    Repo->>Updater: new defaultObjectUpdater(VersionWriter)
    Repo->>Client: updateFn(ObjectUpdater)
    
    rect rgb(240, 248, 255)
        note right of Client: Client stages changes
        Client->>Updater: AddData / AddReader / AddFolder / DeleteFile / RenameFile
        Updater->>VW: stage file operations
    end
    
    Client-->>Repo: return nil (success)
    Repo->>VW: Close() [commit version & write inventory]
    Repo->>Obj: Close()
    Repo->>SR: SetModified()
    Repo-->>Client: return nil
```

### 2. Streaming File Content (`OpenFileReader`)

`OpenFileReader` allows reading a logical file directly from an object's HEAD state without extracting the entire object to disk.

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Repo as Repository (defaultRepository)
    participant SR as StorageRoot
    participant Obj as Object
    participant CR as closableReader

    Client->>Repo: OpenFileReader(ctx, id, "path/to/file.txt")
    Repo->>SR: GetReadFS() & IdToFolder(id)
    Repo->>Obj: LoadObject(objFS)
    Repo->>Obj: GetInventory()
    Repo->>Repo: Find internal path for logical path
    Repo->>Obj: objFS.Open(internalPath)
    Repo->>CR: Wrap file handle + onClose(obj.Close)
    Repo-->>Client: io.ReadCloser (closableReader)
    
    Client->>CR: Read(buf) / ReadAll
    Client->>CR: Close()
    CR->>CR: Close underlying fs.File
    CR->>Obj: Close object resources
```

### 3. Concurrent Repository Validation (`ValidateRepository`)

`ValidateRepository` concurrently validates all objects in the storage root using a bounded worker pool (`errgroup.Group`).

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Repo as Repository (defaultRepository)
    participant SR as StorageRoot
    participant Workers as Concurrent Workers (errgroup)
    participant Validator as ValidateObject

    Client->>Repo: ValidateRepository(ctx)
    Repo->>SR: Check() [Storage Root Namaste & declaration]
    Repo->>Repo: findObjectFolders(readFS, ".")
    Repo-->>Workers: Launch goroutines (bounded limit = 2 * GOMAXPROCS)
    par For each object folder in parallel
        Workers->>Validator: ValidateObject(gctx, objFS)
    end
    Workers-->>Repo: errgroup.Wait()
    Repo-->>Client: validation result (nil or aggregated error)
```

---

## API Guide & Code Examples

### 1. Creating a Repository Facade

You can create a `Repository` either from an existing `StorageRoot` instance or directly from an `fs.FS` filesystem.

```go
package main

import (
    "context"
    "log"

    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func main() {
    ctx := context.Background()
    logger := ocfllogger.NewNopLogger()

    // Load repository directly from a filesystem
    repo, err := ocfl.NewRepositoryFromFS(ctx, fsys, nil, logger)
    if err != nil {
        log.Fatalf("failed to open repository: %v", err)
    }
    defer repo.Close()
}
```

### 2. Transactional Object Ingest & Updates

Use `UpdateObject` with the `ObjectUpdater` callback to create new objects or add versions to existing ones.

```go
err := repo.UpdateObject(ctx, "urn:item:001", ocfl.VersionInfo{
    Message:     "Initial deposit with documents and reports",
    UserName:    "Alice",
    UserAddress: "mailto:alice@example.org",
}, func(u ocfl.ObjectUpdater) error {
    // Add in-memory bytes
    if err := u.AddData([]byte("# Dataset Title\nContent..."), "README.md"); err != nil {
        return err
    }
    
    // Add a streaming reader
    fileReader, err := os.Open("local_document.pdf")
    if err != nil {
        return err
    }
    if err := u.AddReader(fileReader, "docs/document.pdf"); err != nil {
        return err
    }
    
    // Add an entire directory from a filesystem
    if err := u.AddFolder(subFS); err != nil {
        return err
    }

    return nil
})
if err != nil {
    log.Fatalf("update failed: %v", err)
}
```

To ingest an entire directory tree in a single call, use `PutObject`:

```go
err := repo.PutObject(ctx, "urn:item:002", sourceFS, ocfl.VersionInfo{
    Message: "Ingest batch import",
})
```

### 3. Modifying Existing Objects (Creating New Versions)

Updating an object preserves all unchanged files and records additions, renames, and deletions:

```go
err := repo.UpdateObject(ctx, "urn:item:001", ocfl.VersionInfo{
    Message: "Update readme and rename report",
}, func(u ocfl.ObjectUpdater) error {
    // Overwrite README.md
    if err := u.AddData([]byte("# Updated Title"), "README.md"); err != nil {
        return err
    }
    // Rename a file in the version state
    if err := u.RenameFile("docs/document.pdf", "docs/archive_document.pdf"); err != nil {
        return err
    }
    // Delete an obsolete file from the version state
    if err := u.DeleteFile("obsolete.txt"); err != nil {
        return err
    }
    return nil
})
```

### 4. Reading Files & Inspecting Metadata

Read a file stream directly from the HEAD version:

```go
reader, err := repo.OpenFileReader(ctx, "urn:item:001", "README.md")
if err != nil {
    log.Fatalf("failed to open file: %v", err)
}
defer reader.Close()

content, err := io.ReadAll(reader)
fmt.Println(string(content))
```

Retrieve object structural overview and metadata:

```go
details, err := repo.DescribeObject(ctx, "urn:item:001")
if err != nil {
    log.Fatalf("failed to describe object: %v", err)
}

fmt.Printf("Object ID: %s\n", details.ID)
fmt.Printf("OCFL Version: %s\n", details.OCFLVersion)
fmt.Printf("HEAD Version: %s\n", details.Head)
fmt.Printf("Digest Algorithm: %s\n", details.DigestAlgorithm)
```

### 5. Lazy Object Streaming (`iter.Seq2`)

For repositories containing large numbers of objects, `repo.ObjectIDs(ctx)` streams object IDs lazily using standard Go iterators (`for id, err := range repo.ObjectIDs(ctx)`):

```go
for id, err := range repo.ObjectIDs(ctx) {
    if err != nil {
        log.Printf("error during traversal: %v", err)
        break
    }
    fmt.Printf("Discovered Object: %s\n", id)
}
```

Or collect all IDs into a slice with `repo.ListObjectIDs(ctx)`:

```go
ids, err := repo.ListObjectIDs(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Total objects: %d\n", len(ids))
```

### 6. Validation

Validate a single object or the whole repository:

```go
// Validate single object
if err := repo.ValidateObject(ctx, "urn:item:001"); err != nil {
    log.Printf("Object is invalid: %v", err)
}

// Concurrently validate all objects and storage root structure
if err := repo.ValidateRepository(ctx); err != nil {
    log.Printf("Repository validation failed: %v", err)
}
```

### 7. Purging Objects

Permanently delete an object and its entire folder hierarchy:

```go
if err := repo.PurgeObject(ctx, "urn:item:001"); err != nil {
    log.Fatalf("purge failed: %v", err)
}
```

### 8. Concurrency Control & Distributed Locking (`WithObjectLock`)

In multi-threaded or distributed environments, pass an `ObjectLock` implementation to prevent concurrent write conflicts and race conditions:

```go
import (
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
)

// In-process memory lock
memLock := lock.NewInMemoryObjectLock()
repo := ocfl.NewRepository(sr, logger, ocfl.WithObjectLock(memLock))

// Or distributed SQL database lock (Postgres, MariaDB, SQLite)
// dbLock, _ := lock.NewDbObjectLock(db)
// repo := ocfl.NewRepository(sr, logger, ocfl.WithObjectLock(dbLock))

// Or distributed Redis lock
// redisLock := lock.NewRedisObjectLock(rdb)
// repo := ocfl.NewRepository(sr, logger, ocfl.WithObjectLock(redisLock))
```

When configured, `repo.UpdateObject`, `repo.PutObject`, `repo.UpgradeObject`, and `repo.PurgeObject` automatically acquire exclusive write locks, while `repo.DescribeObject` and `repo.OpenFileReader` acquire shared read locks.

For full architectural details and database schemas, see **[Concurrency & Distributed Locking Guide](./locking.md)**.

### 9. OCFL Specification Version Upgrades

#### Transparent Upgrade on Write (`WithUpgradeOnWrite`)
When working with storage roots that support newer specification versions (e.g. OCFL 1.1), older objects (e.g. OCFL 1.0) can be upgraded automatically as soon as a new version is committed:

```go
repo := ocfl.NewRepository(sr, logger,
    ocfl.WithUpgradeOnWrite(), // Defaults to storage root's target version (e.g. v1.1)
)

// When UpdateObject commits a new version, the object's Namaste declaration (0=ocfl_object_1.1)
// and root inventory type URI ("https://ocfl.io/1.1/spec/#inventory") are upgraded seamlessly.
// Historical versions remain unchanged.
```

#### Explicit Object Upgrade (`UpgradeObject`)
For batch migrations and maintenance tasks without creating a new content version:

```go
// Explicitly upgrade an object from OCFL 1.0 to OCFL 1.1
if err := repo.UpgradeObject(ctx, "urn:item:001", version.V11); err != nil {
    log.Fatalf("upgrade failed: %v", err)
}
```

---

## Read vs. Write Separation Semantics

The `Repository` facade strictly respects the readable and writable capabilities of the underlying `StorageRoot`:

- **Read Operations** (`DescribeObject`, `GetObject`, `OpenFileReader`, `ObjectIDs`, `ListObjectIDs`, `ValidateObject`, `ValidateRepository`):
  Require `sr.GetReadFS() != nil`. If invoked on a write-only storage root (e.g., an append-only archive or ZIP output stream), they return a clear error (`"repository storage root has no readable filesystem"`) without panicking.
- **Write Operations** (`PutObject`, `UpdateObject`, `UpgradeObject`, `PurgeObject`):
  Require `sr.IsWriteable() == true`. If invoked on a read-only repository, they return `"repository storage root is read-only"`.
- **Hybrid Storage Roots**:
  When initialized with `sr.WithReadFS(...)` and `sr.WithWriteFS(...)` (such as standard filesystem backends like `osfsrw`), all read and write operations are seamlessly supported.

---

## Summary of `Repository` Methods

| Method | Description | Read/Write Requirement |
| :--- | :--- | :--- |
| `ContainsObject(ctx, id)` | Checks if an object exists in the storage root. | Read |
| `DescribeObject(ctx, id)` | Returns HEAD version, digest algorithm, and metadata. | Read |
| `PutObject(ctx, id, sourceFS, info)` | Ingests an entire directory as a version. | Write |
| `UpdateObject(ctx, id, info, updateFn)` | Transactionally stages and commits file modifications. | Write |
| `GetObject(ctx, id, destFS, ver)` | Extracts version files (or HEAD) into `destFS`. | Read |
| `OpenFileReader(ctx, id, path)` | Opens an `io.ReadCloser` for a logical file in HEAD. | Read |
| `ListObjectIDs(ctx)` | Returns a slice of all object IDs. | Read |
| `ObjectIDs(ctx)` | Streams object IDs via `iter.Seq2[string, error]`. | Read |
| `ValidateObject(ctx, id)` | Validates single object conformance and fixity. | Read |
| `ValidateRepository(ctx)` | Concurrently validates storage root and all objects. | Read |
| `UpgradeObject(ctx, id, targetVer)` | Explicitly migrates an object to a newer OCFL specification version. | Write |
| `PurgeObject(ctx, id)` | Permanently removes an object folder hierarchy. | Write |
| `StorageRoot()` | Returns the underlying `storageroot.StorageRoot`. | N/A |
| `Close()` | Closes storage root and extension managers. | N/A |
