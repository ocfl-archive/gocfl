# OCFL Repository Facade Examples

This directory contains runnable Go examples for common operations using the high-level `pkg/ocfl/repository` facade (inspired by `ocfl-java`).

The `Repository` facade provides an ergonomic, object-centric interface on top of an OCFL Storage Root. It manages storage layout routing, object locks for thread safety, inventory caching, version history, and validation.

## Examples Overview

1. **[Repository Initialization & Loading (`init`)](./init/main.go)**
   - Demonstrates creating a new OCFL Storage Root or loading an existing repository using `repository.NewFromFS` or `repository.New`.
   - Configures concurrency locks (`lock.InMemoryObjectLock`) and inventory cache (`cache.InMemoryInventoryCache`).
   - Validates repository conformance using `repo.ValidateRepository`.

2. **[Ingesting Directories (`put`)](./put/main.go)**
   - Demonstrates whole directory tree ingest into an OCFL Object via `repo.PutObject`.
   - Automatically bootstraps `v1` if the object is new or commits a new version if it already exists.

3. **[Granular Transactional Updates (`update`)](./update/main.go)**
   - Demonstrates granular modifications using `repo.UpdateObject` and `ObjectUpdater`.
   - Covers adding raw bytes (`AddData`), streaming data (`AddReader`), moving/renaming files (`RenameFile`), and deleting files (`DeleteFile`).

4. **[Direct Streaming & Extraction (`read`)](./read/main.go)**
   - Demonstrates streaming individual files directly via `repo.OpenFileReader`.
   - Demonstrates extracting full object version payloads to disk via `repo.GetObject`.

5. **[Inspection & Validation (`inspect`)](./inspect/main.go)**
   - Demonstrates discovering object identifiers via `repo.ListObjectIDs` / `repo.ObjectIDs`.
   - Inspects object metadata, version history, and active file manifests via `repo.DescribeObject`.
   - Performs spec conformance validation for individual objects and the storage root.

6. **[Object Purging (`purge`)](./purge/main.go)**
   - Demonstrates permanently deleting an object and all its versions from the storage root via `repo.PurgeObject`.

7. **[Full Lifecycle Walkthrough (`lifecycle`)](./lifecycle/main.go)**
   - Comprehensive end-to-end walkthrough covering the complete archival workflow:
     1. Storage root and repository facade initialization
     2. Initial directory ingestion (`v1`)
     3. Granular updates and deletions (`v2`)
     4. Direct file streaming
     5. Metadata and version history inspection
     6. Conformance validation
     7. Payload extraction
     8. Object listing and permanent purge

## How to Run

Each example is a self-contained Go executable:

```bash
# 1. Initialize or load repository
go run ./examples/repository/init -path ./my-repository

# 2. Ingest a folder (PutObject)
go run ./examples/repository/put -path ./my-repository -id item-001

# 3. Apply granular updates (UpdateObject)
go run ./examples/repository/update -path ./my-repository -id item-001

# 4. Read / stream files and extract payload
go run ./examples/repository/read -path ./my-repository -id item-001 -file docs/README.txt

# 5. Inspect object metadata and validate repository
go run ./examples/repository/inspect -path ./my-repository -id item-001

# 6. Purge an object
go run ./examples/repository/purge -path ./my-repository -id disposable-item-001

# 7. Run full lifecycle walkthrough
go run ./examples/repository/lifecycle -path ./my-repository -id lifecycle-item-001
```
