# GOCFL — Go OCFL Multi-Module Repository

`gocfl` is a high-performance Go implementation of the [Oxford Common File Layout (OCFL)](https://ocfl.io/). It provides everything needed to create, update, validate, inspect, display, and extract OCFL Storage Roots and Objects—both as a reusable Go library ecosystem and as a ready-to-use command-line tool.

> **New to `gocfl`?** Start with the **[CLI Quickstart Guide](./gocfl-cli/docs/quickstart.md)** to initialize a repository, add objects, validate integrity, and extract files in minutes.
>
> Embedding `gocfl` in a Go application? See the **[Core Library Quickstart](./gocfl-core/docs/quickstart.md)** and the **[Repository Facade Guide](./gocfl-core/docs/repository_facade.md)**.

## Table of Contents

- [What is `gocfl`?](#what-is-gocfl)
- [The Three Parts of `gocfl`](#the-three-parts-of-gocfl)
  - [1. `gocfl-core` — Core Library](#1-gocfl-core--core-library)
  - [2. `gocfl-extensions` — OCFL Extensions](#2-gocfl-extensions--ocfl-extensions)
  - [3. `gocfl-cli` — Command-Line Interface](#3-gocfl-cli--command-line-interface)
- [How the Modules Work Together](#how-the-modules-work-together)
- [Typical CLI Workflow](#typical-cli-workflow)
- [Installation](#installation)
- [Local Development](#local-development)
- [Versioning & Tags](#versioning--tags)
- [Former Standalone Repositories](#former-standalone-repositories)
- [License](#license)

## What is `gocfl`?

The [Oxford Common File Layout (OCFL)](https://ocfl.io/) is an application-independent specification for storing digital objects on filesystems and object stores in a transparent, versioned, and long-term preservable way.

`gocfl` implements OCFL **v1.0** and **v1.1** (with experimental **v2.0** support) and is designed around five core principles:

- **I/O Efficiency:** Storage I/O is usually the primary bottleneck in digital preservation workflows. On object creation, files are read and written as few times as possible (only a single pass when deduplication is disabled), with concurrent, multi-threaded checksum calculation.
- **Direct Container Serialization:** OCFL Storage Roots can be streamed directly into container formats such as ZIP without creating an intermediate Storage Root on disk.
- **Encryption:** For storing OCFL containers in lower-trust environments (such as external cloud storage), containers can be AES-256 encrypted during ingest.
- **Storage Backend Abstraction:** Powered by [`ocfl-archive/filesystem`](https://github.com/ocfl-archive/filesystem), `gocfl` works across local filesystems, S3-compatible object storage (via MinIO SDK), and ZIP containers, and supports mixing source and target storage backends.
- **True Extensibility:** Because the OCFL specification defines Storage Root and Object extensions without prescribing a code-level API, `gocfl` introduces a unified extension manager and hook system (7 extension hooks) that lets developers plug in storage layouts, digest algorithms, metadata extractors, format migrations, and more.

This repository is organized as a **Go multi-module monorepo** so that you only depend on the layers you actually need.

## The Three Parts of `gocfl`

```mermaid
flowchart TB
    subgraph Monorepo["gocfl Monorepo (go.work)"]
        CLI["gocfl-cli<br/>Command-Line Interface &amp; Web Display"]
        EXT["gocfl-extensions<br/>22 Official &amp; Local OCFL Extensions"]
        CORE["gocfl-core<br/>Core OCFL Library (no CGO required)"]
    end

    CLI --> EXT
    CLI --> CORE
    EXT --> CORE

    CORE --> FS["Storage Backends<br/>Local FS · S3 / MinIO · ZIP / AES"]
    CORE --> COORD["Concurrency &amp; Caching<br/>In-Process · SQL · Redis · Otter"]
    EXT --> TOOLS["Optional External Tools<br/>ImageMagick · FFmpeg · Ghostscript"]
```

| Part | Directory | Module Path | Responsibility |
| --- | --- | --- | --- |
| **Core Library** | [`gocfl-core/`](./gocfl-core/README.md) | `github.com/ocfl-archive/gocfl/gocfl-core/v4` | Core OCFL engine: Storage Roots, Objects, Inventories, Versions, Validation, high-level `Repository` facade, locking, caching, and the extension API/manager. No CGO required. |
| **Extensions** | [`gocfl-extensions/`](./gocfl-extensions/README.md) | `github.com/ocfl-archive/gocfl/gocfl-extensions/v4` | Modular OCFL extension implementations: 10 officially registered community extensions and 12 local/experimental extensions (storage layouts, digest algorithms, indexer, migration, thumbnails, METS/PREMIS, RO-Crate, etc.). |
| **CLI** | [`gocfl-cli/`](./gocfl-cli/README.md) | `github.com/ocfl-archive/gocfl/gocfl-cli/v4` | Standalone `gocfl` binary (Cobra-based) for creating, updating, validating, inspecting, displaying, and extracting OCFL repositories. |

---

### 1. `gocfl-core` — Core Library

[`gocfl-core`](./gocfl-core/README.md) is the foundation of the repository. It has **no CGO requirement** and depends on neither `gocfl-extensions` nor `gocfl-cli`.

**Key capabilities:**

- **OCFL Specification Support:** Full OCFL v1.0 and v1.1 support, experimental v2.0 support, plus transparent "Upgrade on Write" (`WithUpgradeOnWrite`) and explicit migrations (`UpgradeObject`).
- **Two API Levels:**
  - **High-Level `Repository` Facade** (inspired by `ocfl-java`): transactional object updates (`UpdateObject`), folder ingest (`PutObject`), streaming file reads (`OpenFileReader`), listing, validation, and extraction. See the [Repository Facade Guide](./gocfl-core/docs/repository_facade.md).
  - **Low-Level Component APIs:** direct control over `StorageRoot`, `Object`, `Inventory`, `Version`, and `Factory` types. See the [Package Overview](./gocfl-core/pkg/README.md).
- **Non-Blocking Validation:** Reports validation errors and warnings without aborting on the first issue.
- **Concurrency & Distributed Locking:** In-process read/write semaphores, distributed SQL database leases (`DbObjectLock`), and Redis cluster locks (`RedisObjectLock`). See the [Concurrency & Locking Guide](./gocfl-core/docs/locking.md).
- **Caching & Indexing:** In-memory Otter (S3-FIFO) and Redis inventory caching with SQL metadata indexing. See the [Caching & Indexing Guide](./gocfl-core/docs/caching_and_indexing.md).
- **Extension Framework:** Defines the `Extension`, `ObjectExtensionManager`, and `StorageRootExtensionManager` interfaces, configuration validation (JSON Schema), and built-in base extensions (`ext_initial`, `ext_NNNN_gocfl_extension_manager`). See the [Extension Architecture Docs](./gocfl-core/pkg/ocfl/extension/docs/ARCHITECTURE.md) and [Custom Extensions Guide](./gocfl-core/docs/custom_extensions.md).

---

### 2. `gocfl-extensions` — OCFL Extensions

[`gocfl-extensions`](./gocfl-extensions/README.md) builds on `gocfl-core` and provides **22 modular OCFL extension implementations** split into two categories. All 22 packages embed default configuration templates under `data/defaults/` and implement `extension.DefaultConfigProvider`.

| Category | Extensions |
| --- | --- |
| **Registered Community Extensions** (10) | `0001-digest-algorithms`, `0002-flat-direct-storage-layout`, `0003-hash-and-id-n-tuple-storage-layout`, `0004-hashed-n-tuple-storage-layout`, `0006-flat-omit-prefix-storage-layout`, `0007-n-tuple-omit-prefix-storage-layout`, `0009-digest-algorithms`, `0010-differential-n-tuple-omit-prefix-storage-layout`, `0011-direct-clean-path-layout`, `0012-hash-and-no-prefix-id-n-tuple-storage-layout` |
| **Local / Unregistered (`NNNN`) Extensions** (12) | `NNNN-content-subpath`, `NNNN-direct-path-layout`, `NNNN-filesystem`, `NNNN-indexer`, `NNNN-metafile`, `NNNN-mets`, `NNNN-migration`, `NNNN-pairtree-storage-layout`, `NNNN-ro-crate`, `NNNN-thumbnail`, `NNNN-timestamp`, `NNNN-uri-direct-storage-layout` |

**Digest algorithms supported** via core and extensions include manifest digests (`SHA-512`, `SHA-256`) and fixity digests (`SHA-1`, `SHA-256`, `SHA-512`, `BLAKE2b-160/256/384/512`, `MD5`).

**Optional integrations:** Some active extensions can leverage external utilities (ImageMagick, FFmpeg, Ghostscript) or optional build tags (e.g., `CGO_ENABLED=1 go build -tags yarax` for YARA-X in `ext_NNNN_indexer`).

For the full list and default config details, see the [Extensions Overview](./gocfl-extensions/pkg/extension/README.md) and [Defaults, InitConfig, and Autoconfig](./gocfl-extensions/pkg/extension/DEFAULTS_AND_AUTOCONFIG.md).

---

### 3. `gocfl-cli` — Command-Line Interface

[`gocfl-cli`](./gocfl-cli/README.md) combines `gocfl-core` and `gocfl-extensions` into the standalone `gocfl` executable. It provides TOML-based configuration (with an embedded default config and `gocfl initconfig` scaffolding), strict extension config validation (or `--lazy-extension-config`), S3 flags, and a built-in web server for inspecting object contents.

**Available subcommands:**

| Area | Commands |
| --- | --- |
| **Setup & Configuration** | `init`, `initconfig`, `version`, `completion`, `help` |
| **Ingest & Versioning** | `create`, `add`, `update` |
| **Verification & Inspection** | `validate`, `stat`, `display`, `test` |
| **Export** | `extract`, `extractmeta` |

👉 **Get started fast:** Follow the **[CLI Quickstart Guide (`gocfl-cli/docs/quickstart.md`)](./gocfl-cli/docs/quickstart.md)** for step-by-step commands covering installation, initialization, adding and updating objects, validation, extraction, and metadata export.

## How the Modules Work Together

In `gocfl`, extensions are **opt-in**. Simple extensions (storage layouts, digest algorithms) and read-only operations (validation, extraction) only require a blank side-effect import. Active write operations (`init`, `add`, `update`) with complex extensions (such as `indexer`, `metafile`, `migration`, or `thumbnail`) additionally call `Init(...)` to supply runtime configuration, caches, filesystems, and loggers.

```mermaid
sequenceDiagram
    participant App as gocfl-cli / Go Application
    participant Ext as gocfl-extensions
    participant Mgr as gocfl-core ExtensionManager
    participant Core as gocfl-core StorageRoot / Object

    Note over App,Ext: Startup & Registration
    App->>Ext: Blank import (_ "...")
    Ext-->>Mgr: Register extension factory (init)
    opt Active write with complex extension
        App->>Ext: ext_NNNN_*.Init(config, fs/cache, logger)
        Ext-->>Mgr: Register initialized runtime extension
    end

    Note over App,Core: Repository Operation
    App->>Core: Create / Load / Update / Validate / Extract
    Core->>Mgr: Invoke lifecycle hooks (up to 7 hooks)
    Mgr->>Ext: Map paths, compute digests, index metadata, generate thumbnails/METS
    Ext-->>Core: Return hook results & extension artifacts
    Core-->>App: Persist inventory & return result / validation report
```

## Typical CLI Workflow

The diagram below illustrates the standard lifecycle when using the `gocfl` CLI. See the **[CLI Quickstart Guide](./gocfl-cli/docs/quickstart.md)** for copy-pasteable examples targeting both directories and ZIP containers.

```mermaid
flowchart LR
    INIT["gocfl init<br/>(empty Storage Root)"] --> ADD["gocfl add<br/>(ingest object v1)"]
    CREATE["gocfl create<br/>(new root + object v1)"] --> UPD["gocfl update<br/>(new version v2, ...)"]
    ADD --> UPD
    UPD --> VAL["gocfl validate<br/>(integrity check)"]
    VAL --> STAT["gocfl stat / display<br/>(inspect or browse)"]
    VAL --> EXT["gocfl extract / extractmeta<br/>(export content or metadata)"]
```

## Installation

### Core Library
```bash
go get github.com/ocfl-archive/gocfl/gocfl-core/v4
```

### Extensions
```bash
go get github.com/ocfl-archive/gocfl/gocfl-extensions/v4
```

### CLI
```bash
go install github.com/ocfl-archive/gocfl/gocfl-cli/v4/gocfl@latest
```

Pre-built CLI binaries are also available on the [GitHub releases page](https://github.com/ocfl-archive/gocfl/releases/latest). For full CLI setup and first steps, see the **[CLI Quickstart Guide](./gocfl-cli/docs/quickstart.md)**.

## Local Development

A `go.work` file at the repository root links all three modules for simultaneous local development:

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

Common repository tasks are also defined in [`justfile`](./justfile) (e.g. `just test`, `just sync-deps`, `just update`, `just tag`).

## Versioning & Tags

All modules share a common lockstep release version with module-prefixed Git tags, released in dependency order (`gocfl-core` → `gocfl-extensions` → `gocfl-extensions/govips` → `gocfl-cli`):

- `gocfl-core/v4.x.y`
- `gocfl-extensions/v4.x.y`
- `gocfl-extensions/govips/v4.x.y`
- `gocfl-cli/v4.x.y`

## Former Standalone Repositories

The former standalone repositories have been deprecated and merged into this monorepo:

- `https://github.com/ocfl-archive/gocfl-extensions` → [`./gocfl-extensions/`](./gocfl-extensions/)
- `https://github.com/ocfl-archive/gocfl-cli` → [`./gocfl-cli/`](./gocfl-cli/)

## License

GOCFL is licensed under the Apache License, Version 2.0. See [LICENSE](./LICENSE) for details.
