---
name: gocfl-library-usage
description: Comprehensive guide for using the gocfl Go library for OCFL (Oxford Common File Layout). Use when creating, loading, reading, updating, streaming, validating, and extracting OCFL Storage Roots and Objects, using either the high-level Repository facade or low-level APIs.
---

# GOCFL Library Usage Guide

The `gocfl` library is a high-performance Go implementation of the [Oxford Common Filesystem Layout (OCFL)](https://ocfl.io/) specification (v1.0, v1.1, and experimental v2.0). It provides support for local filesystem, S3 cloud storage, and ZIP-serialized backends with streaming checksums, transactional updates, technical metadata indexing, and distributed locking.

---

## 1. Installation & Imports

```bash
go get github.com/ocfl-archive/gocfl/gocfl-core/v4
```

Common package imports:
```go
import (
    "context"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
    "github.com/je4/utils/v2/pkg/checksum"
)
```

---

## 2. High-Level `Repository` Facade

The `ocfl.Repository` interface (in `pkg/ocfl/repository.go`) is the recommended high-level entry point for most applications and microservices. It encapsulates storage layout resolution, version tree navigation, locking, transactional staging, and checksum verification.

### 2.1 Opening / Connecting to a Repository

```go
ctx := context.Background()
logger := ocfllogger.NewNopLogger() // or custom logger

// Load repository directly from any fs.FS / appendfs.FS
repo, err := ocfl.NewRepositoryFromFS(
    ctx,
    storageFS,
    nil,    // optional extension params map[string]string
    logger,
    ocfl.WithObjectLock(lock.NewInMemoryObjectLock()),       // optional concurrency control
    ocfl.WithInventoryCache(cache.NewInMemoryCache()),       // optional inventory caching
)
if err != nil {
    log.Fatalf("failed to open repository: %v", err)
}
defer repo.Close()
```

### 2.2 Ingesting and Updating Objects Transactionally

`repo.UpdateObject` automatically initializes a new object if it does not exist, or creates a new sequential version (`v2`, `v3`, ...) if it does. All modifications inside the closure are committed atomically upon exit.

```go
info := ocfl.VersionInfo{
    Message:     "Ingest master TIFFs and README",
    UserName:    "Archivist Alice",
    UserAddress: "alice@archive.org",
}

err := repo.UpdateObject(ctx, "record-2026-001", info, func(u ocfl.ObjectUpdater) error {
    // 1. Add raw bytes
    if err := u.AddData([]byte("# Preservation Record 2026-001\n"), "README.md"); err != nil {
        return err
    }

    // 2. Add an io.Reader stream
    fileReader, err := os.Open("data/scan.tif")
    if err != nil {
        return err
    }
    defer fileReader.Close()

    if err := u.AddReader(fileReader, "scans/page1.tif"); err != nil {
        return err
    }

    // 3. Add an entire folder tree from an fs.FS
    sourceDirFS := os.DirFS("data/metadata")
    if err := u.AddFolder(sourceDirFS); err != nil {
        return err
    }

    // 4. Modify existing state: delete or rename files in this version
    // _ = u.DeleteFile("old_metadata.xml")
    // _ = u.RenameFile("draft.txt", "final.txt")

    return nil
})
```

### 2.3 Whole Folder Ingest (`PutObject`)

To ingest an entire directory into an object version directly:

```go
sourceFS := os.DirFS("/data/import/bag-001")
err := repo.PutObject(ctx, "record-2026-002", sourceFS, ocfl.VersionInfo{
    Message: "Initial ingest from submission bag",
})
```

### 2.4 Streaming Files Directly (`OpenFileReader`)

Stream any file from the HEAD version of an object without extracting the entire object to disk:

```go
reader, err := repo.OpenFileReader(ctx, "record-2026-001", "scans/page1.tif")
if err != nil {
    log.Fatalf("cannot open file: %v", err)
}
defer reader.Close()

// Stream reader directly to HTTP response, hashing pipeline, or local file
_, err = io.Copy(outputFile, reader)
```

### 2.5 Inspecting Object Details & Metadata

```go
// Check existence
exists, err := repo.ContainsObject(ctx, "record-2026-001")

// Describe object
details, err := repo.DescribeObject(ctx, "record-2026-001")
if err != nil {
    log.Fatalf("error describing object: %v", err)
}

fmt.Printf("Object ID: %s\n", details.ID)
fmt.Printf("OCFL Version: %s\n", details.OCFLVersion)
fmt.Printf("HEAD Version: %s\n", details.Head)
fmt.Printf("Digest Algorithm: %s\n", details.DigestAlgorithm)
fmt.Printf("Custom Metadata: %+v\n", details.Metadata)
```

### 2.6 Listing Objects

```go
// Slice-based listing
ids, err := repo.ListObjectIDs(ctx)

// Go 1.23+ push iterator
for id, err := range repo.ObjectIDs(ctx) {
    if err != nil {
        log.Printf("error during iteration: %v", err)
        break
    }
    fmt.Println("Found object:", id)
}
```

### 2.7 Validating Objects and Repositories

```go
// Validate specific object
if err := repo.ValidateObject(ctx, "record-2026-001"); err != nil {
    log.Printf("Object validation failed: %v", err)
}

// Validate entire repository (all objects + storage root structure)
if err := repo.ValidateRepository(ctx); err != nil {
    log.Printf("Repository validation failed: %v", err)
}
```

### 2.8 Extracting and Purging Objects

```go
// Extract HEAD version to target filesystem
targetFS := ... // writeable appendfs.FS
err := repo.GetObject(ctx, "record-2026-001", targetFS, nil) // nil version defaults to HEAD

// Extract specific version (e.g., v1)
v1 := inventory.NewVersionNumber("v1")
err = repo.GetObject(ctx, "record-2026-001", targetFS, v1)

// Purge object completely from storage
err = repo.PurgeObject(ctx, "record-2026-001")
```

---

## 3. Low-Level Component APIs

When you require direct control over low-level inventory building, custom extension initializers, or manual storage layout resolution, use the low-level APIs in `pkg/ocfl`.

### 3.1 Initializing a New Storage Root

```go
import (
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
    "github.com/je4/utils/v2/pkg/checksum"
)

// rootFS must implement appendfs.FS
sr, err := ocfl.InitStorageRoot(
    ctx,
    rootFS,
    nil,                      // extension parameters
    version.Version1_1,       // OCFL version (v1.0, v1.1, v2.0)
    checksum.DigestSHA512,    // Storage root digest algorithm
    nil,                      // Storage root extensions slice
    logger,
)
if err != nil {
    log.Fatalf("failed to init storage root: %v", err)
}
if closer, ok := sr.(io.Closer); ok {
    defer closer.Close()
}
```

### 3.2 Loading an Existing Storage Root

```go
sr, err := ocfl.LoadStorageRoot(ctx, rootFS, nil, nil, logger)
if err != nil {
    log.Fatalf("failed to load storage root: %v", err)
}
if closer, ok := sr.(io.Closer); ok {
    defer closer.Close()
}

// Map Object ID to storage root directory
folder, err := sr.IdToFolder("my-object-id")
```

### 3.3 Direct Object Lifecycle (`InitObject` / `LoadObject`)

```go
// Load object directly from object root filesystem
obj, err := ocfl.LoadObject(ctx, objFS, nil, logger)
if err != nil {
    log.Fatalf("cannot load object: %v", err)
}
defer obj.Close()

// Start a version update
writer, err := obj.StartUpdate("Update files", "User", "user@archive.org", false)
if err != nil {
    log.Fatalf("cannot start update: %v", err)
}
defer writer.Close()

// Add folder to version
err = writer.AddFolder(sourceFolderFS, true, "")
if err != nil {
    log.Fatalf("cannot add folder: %v", err)
}

// Close and commit version
err = writer.Close()
```

---

## 4. Storage Backends & Filesystems

`gocfl` operates on Go standard library `io/fs` and the extended filesystem abstractions from `github.com/ocfl-archive/filesystem`:
- `appendfs.FS`: Filesystem supporting append and file creation operations.
- `writefs`: Safe writer creation helpers.

### 4.1 Local Filesystem

```go
import "github.com/ocfl-archive/filesystem/pkg/osfs"

// Create OS-backed append filesystem
localFS := osfs.NewOSFS("/var/data/ocfl-root")
```

### 4.2 S3 / MinIO Cloud Storage

From `gocfl-cli` patterns:

```go
import (
    "github.com/ocfl-archive/filesystem/pkg/s3fs"
    "github.com/minio/minio-go/v7"
    "github.com/minio/minio-go/v7/pkg/credentials"
)

minioClient, err := minio.New("s3.eu-central-1.amazonaws.com", &minio.Options{
    Creds:  credentials.NewStaticV4("ACCESS_KEY", "SECRET_KEY", ""),
    Secure: true,
})

s3FS, err := s3fs.NewS3FS(ctx, minioClient, "my-preservation-bucket", "ocfl-storage-root/", logger)
```

---

## 5. Architectural Patterns from `gocfl-cli`

When building CLI tools or automated pipelines based on `gocfl`:

1. **Extension Auto-Registration**: Call registration in `init()` blocks (e.g. `RegisterExtensionStorageRoot`, `RegisterExtensionObject`).
2. **Configuration Binding**: Store storage roots, S3 credentials, default algorithms (SHA512), and active extensions in a structured configuration (e.g., TOML/YAML).
3. **Stream Pipeline Processing**: Use `ExtensionStream` to calculate Siegfried PRONOM technical formats, generate thumbnails, and compute fixity digests concurrently during file writing without second passes.
4. **Clean Shutdown**: Always wrap storage roots, objects, and lock managers in `defer closer.Close()` to flush staging files and delete lock leases.
