# OCFL Examples

This directory contains runnable Go examples for common OCFL operations using the `gocfl` library. These examples are based on the [Quickstart Guide](../docs/quickstart.md).

## Examples

### Low-Level Component APIs

1. **[Storage Root Initialization](./storageroot_init/main.go)**
   - Demonstrates how to initialize a new OCFL Storage Root.
2. **[Object Creation](./object_add/main.go)**
   - Demonstrates how to create and initialize a new OCFL Object within a storage root.
3. **[Adding and Updating Content](./object_upd/main.go)**
   - Demonstrates how to add files to an object and create subsequent versions with updated content.
4. **[Object Validation](./object_validate/main.go)**
   - Demonstrates how to validate an existing OCFL Object.
5. **[Extracting Objects](./object_extract/main.go)**
   - Demonstrates how to extract the content of an OCFL Object to a destination filesystem.

### High-Level Repository Facade (`pkg/ocfl/repository`)

See **[Repository Examples README](./repository/README.md)** for detailed walkthroughs:
1. **[Repository Initialization & Loading](./repository/init/main.go)**: Storage root creation/loading with locks, caching, and conformance validation.
2. **[Ingesting Directories (`PutObject`)](./repository/put/main.go)**: Whole folder ingestion into new or existing OCFL objects.
3. **[Granular Updates (`UpdateObject`)](./repository/update/main.go)**: Transactional updates (byte additions, reader streaming, file renames, deletions).
4. **[Direct Reading & Streaming (`OpenFileReader`, `GetObject`)](./repository/read/main.go)**: Streaming files and version payload extraction.
5. **[Inspection & Validation (`DescribeObject`, `ValidateRepository`)](./repository/inspect/main.go)**: Lazy ID discovery, version history inspection, and validation.
6. **[Object Purging (`PurgeObject`)](./repository/purge/main.go)**: Permanent deletion of OCFL objects and their versions.
7. **[Full Lifecycle Walkthrough](./repository/lifecycle/main.go)**: Complete end-to-end archival lifecycle from bootstrap to purge.

## How to Run

Each example is a self-contained Go program that uses the local filesystem. You need to provide the path to the OCFL Storage Root via the `-path` parameter (and the Object ID via `-id`), or use the `-objectpath` parameter to point directly to an OCFL Object.

```bash
# 1. Initialize a Storage Root
go run github.com/ocfl-archive/gocfl/gocfl-core/v4/examples/storageroot_init@latest -path ./my-storage-root

# 2. Create an Object
go run github.com/ocfl-archive/gocfl/gocfl-core/v4/examples/object_add@latest -path ./my-storage-root -id my-object-1

# 3. Add and Update Content
go run github.com/ocfl-archive/gocfl/gocfl-core/v4/examples/object_upd@latest -path ./my-storage-root -id my-object-1

# 4. Validate an Object
go run github.com/ocfl-archive/gocfl/gocfl-core/v4/examples/object_validate@latest -path ./my-storage-root -id my-object-1

# 5. Extract an Object
go run github.com/ocfl-archive/gocfl/gocfl-core/v4/examples/object_extract@latest -path ./my-storage-root -id my-object-1 -dest ./extraction-dir
```

## Parameters

- `-path`: Absolute or relative path to the OCFL Storage Root.
- `-id`: (Optional for most) The OCFL Object ID to create, update, or extract. Defaults to `my-object-id`.
- `-objectpath`: (Alternative to `-path` and `-id`) Direct path to an OCFL Object directory. If used, `-path` is not required.
- `-dest`: (For extraction only) The destination directory where the object content will be extracted.

## Note on Filesystems

These examples use `vfsrw` with the `os` backend to interact with your local filesystem. You can use these examples as a starting point for building your own OCFL-aware applications.
