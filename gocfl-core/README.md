# GOCFL - Go OCFL Library

`gocfl` is a high-performance Go library for the [Oxford Common Filesystem Layout (OCFL)](https://ocfl.io/). It focuses on the creation, update, validation, and extraction of OCFL Storage Roots and Objects, with a strong emphasis on extensibility, I/O efficiency, and technical metadata indexing.

> **Note**: This module contains the `gocfl` core library inside the [gocfl multi-module repository](https://github.com/ocfl-archive/gocfl).
>
> For the command-line interface, please refer to [`gocfl-cli`](../gocfl-cli/README.md).
>
> For additional extensions, please refer to [`gocfl-extensions`](../gocfl-extensions/README.md).

## Features

- **OCFL Support**: Full support for OCFL v1.0 and v1.1, with experimental support for v2.0.
- **Specification Upgrades**: Transparent "Upgrade on Write" (`WithUpgradeOnWrite`) and explicit migrations (`UpgradeObject`) from OCFL 1.0 to 1.1+.
- **Concurrency & Distributed Locking**: In-process RW semaphores, distributed SQL database leases (`DbObjectLock`), and Redis cluster locks (`RedisObjectLock`).
- **Storage Backends**:
  - Local Filesystem
  - S3 Cloud Storage (via MinIO Client SDK)
  - Serialization into ZIP Containers (with optional AES Encryption)
- **High Performance**: 
  - Optimized I/O: Files are read and written as few times as possible.
  - Concurrent checksum generation and processing.
- **Extensibility**: Implements a flexible extension hook system (7 different hooks) for both Storage Root and Object extensions.
- **Advanced Capabilities**:
  - Technical metadata extraction and indexing.
  - File format migration.
  - Thumbnail generation.
  - METS/PREMIS generation.

## Installation

```bash
go get github.com/ocfl-archive/gocfl/gocfl-core/v4
```

## Basic Usage

The library provides convenient functions in the `ocfl` package for common tasks.

### Initializing and Loading a Storage Root

```go
import (
    "context"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
    "github.com/je4/utils/v2/pkg/checksum"
)

ctx := context.Background()
logger := ocfllogger.NewNopLogger()

// Initialize a new storage root (needs an appendfs.FS)
sr, err := ocfl.InitStorageRoot(ctx, fsys, nil, version.Version1_1, checksum.DigestSHA512, nil, logger)

// Load an existing storage root (needs an fs.FS)
sr, err := ocfl.LoadStorageRoot(ctx, fsys, nil, nil, logger)
if err != nil {
    // handle error
}
// sr should be closed if it implements io.Closer
if closer, ok := sr.(io.Closer); ok {
    defer closer.Close()
}
```

### Working with Objects

```go
// Load an object from a filesystem
obj, err := ocfl.LoadObject(ctx, objFsys, nil, logger)
if err != nil {
    // handle error
}
// obj should be closed if it implements io.Closer
if closer, ok := obj.(io.Closer); ok {
    defer closer.Close()
}

// Add files to an object
writer, err := obj.StartUpdate("initial commit", "user", "user@example.com", false)
if err != nil {
    // handle error
}
defer writer.Close()
err = writer.AddFolder(sourceFS, true, "")
err = writer.Close()
```

### Validation and Extraction

```go
import (
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
)

// Validate an object
err := ocfl.ValidateObject(ctx, objFsys, logger)

// Extract an object
err := ocfl.Extract(ctx, objectFS, destFS, "object_path", inventory.NewVersionNumber(), true, "", logger)
```

### High-Level Repository Facade (Optional)

Inspired by the `ocfl-java` client (`OcflRepository`), `gocfl` provides an optional, unified `Repository` facade for transactional ingest, updates, and streaming:

```go
repo, err := ocfl.NewRepositoryFromFS(ctx, fsys, nil, logger)
if err != nil {
    // handle error
}
defer repo.Close()

// Transactional object update / creation
err = repo.UpdateObject(ctx, "object-id", ocfl.VersionInfo{
    Message: "Initial deposit",
}, func(u ocfl.ObjectUpdater) error {
    return u.AddData([]byte("Hello OCFL"), "readme.txt")
})

// Stream file content directly
reader, err := repo.OpenFileReader(ctx, "object-id", "readme.txt")
```

For more details, see the **[Repository Facade Guide](./docs/repository_facade.md)**.

## Examples

The [examples](./examples/README.md) directory contains runnable Go programs for common tasks:

- **[Storage Root Initialization](./examples/storageroot_init/main.go)**: How to initialize a new OCFL Storage Root.
- **[Object Creation](./examples/object_add/main.go)**: Creating and initializing a new OCFL Object.
- **[Adding and Updating Content](./examples/object_upd/main.go)**: Adding files and creating new versions.
- **[Object Validation](./examples/object_validate/main.go)**: Validating an existing OCFL Object.
- **[Extracting Objects](./examples/object_extract/main.go)**: Extracting object content to a filesystem.

## Documentation

- [OCFL Fixture Tests](./docs/ocfl_fixture_tests.md) - Local fixture setup, execution, and limitations.
- [Quickstart Guide](./docs/quickstart.md) - Start here for a quick overview and code examples.
- [Repository Facade Guide](./docs/repository_facade.md) - High-level OCFL repository client facade (inspired by ocfl-java).
- [Concurrency & Locking Guide](./docs/locking.md) - Concurrency control, distributed SQL & Redis locking, and clustering support.
- [Documentation Overview](./docs/README.md) - Links to detailed component documentation.
- [Package Overview](./pkg/README.md)
- [OCFL Factory Documentation](./pkg/ocfl/factory/README.md)

## License

GOCFL is licensed under the Apache License, Version 2.0. See [LICENSE](../LICENSE) for details.
