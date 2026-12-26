# GOCFL - Go OCFL Multi-Module Repository

`gocfl` is a high-performance Go implementation of the [Oxford Common Filesystem Layout (OCFL)](https://ocfl.io/). This repository is organized as a Go multi-module monorepo containing the core library, extensions, and command-line interface.

## Modules

| Directory | Module Path | Description |
| --- | --- | --- |
| [`gocfl-core/`](./gocfl-core/README.md) | `github.com/ocfl-archive/gocfl/gocfl-core/v3` | Core OCFL library (Storage Roots, Objects, Repository facade, locking, caching, extension API). No CGO required. |
| [`gocfl-extensions/`](./gocfl-extensions/README.md) | `github.com/ocfl-archive/gocfl/gocfl-extensions` | Official and local OCFL extension implementations (storage layouts, digest algorithms, indexer, migration, thumbnails, METS, etc.). |
| [`gocfl-cli/`](./gocfl-cli/README.md) | `github.com/ocfl-archive/gocfl/gocfl-cli` | Command-line interface (`gocfl`) for creating, updating, validating, inspecting, displaying, and extracting OCFL structures. |

## Installation

### Core Library
```bash
go get github.com/ocfl-archive/gocfl/gocfl-core/v3
```

### Extensions
```bash
go get github.com/ocfl-archive/gocfl/gocfl-extensions
```

### CLI
```bash
go install github.com/ocfl-archive/gocfl/gocfl-cli/gocfl@latest
```

## Local Development

A `go.work` file can be used at the repository root to work across all three modules simultaneously:

```go
go 1.27.4

use (
	./gocfl-cli
	./gocfl-core
	./gocfl-extensions
)
```

Run tests for all modules:

```bash
go test ./gocfl-core/... ./gocfl-extensions/... ./gocfl-cli/...
```

## Versioning & Tags

Each module is versioned independently with a module-prefix Git tag:

- `gocfl-core/v3.x.y`
- `gocfl-extensions/v0.x.y`
- `gocfl-cli/v0.x.y`

## Former Standalone Repositories

The former standalone repositories have been deprecated and merged into this monorepo:

- `https://github.com/ocfl-archive/gocfl-extensions` → [`./gocfl-extensions/`](./gocfl-extensions/)
- `https://github.com/ocfl-archive/gocfl-cli` → [`./gocfl-cli/`](./gocfl-cli/)

## License

GOCFL is licensed under the Apache License, Version 2.0. See [LICENSE](./LICENSE) for details.
