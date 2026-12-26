# Default Configs, InitConfig, and Autoconfig

This document explains how the `extension` package defines and exposes:

1. **Embedded default OCFL extension configurations** via `DefaultConfigProvider`
2. **Environment initialization and script extraction** via `InitializableConfig`
3. **Runtime environment probing** via `Autoconfigurable`
4. **Structured diagnostic feedback** via `AutoconfigResult` and `ConfigNotice`
5. **Lazy registry iteration** via `GetRegisteredExtensions`

All three interfaces are **optional** extensions on top of the core `extension.Extension` interface.

## System Overview

```mermaid
flowchart LR
    subgraph gocfl["gocfl (core interfaces & built-ins)"]
        EXT["extension.Extension"]
        REG["GetRegisteredExtensions()\niter.Seq2[RegisteredExtension, error]"]
        DCP["DefaultConfigProvider\nGetDefaultConfigs() (fs.FS, error)"]
        IC["InitializableConfig\nInitConfig(scriptFolder, logger) (*AutoconfigResult, error)"]
        AC["Autoconfigurable\nAutoconfig(logger) (*AutoconfigResult, error)"]
        RES["AutoconfigResult\nValues + []ConfigNotice"]
        BUILTINS["ext_initial\next_NNNN_gocfl_extension_manager"]
    end

    subgraph exts["gocfl-extensions (22 packages)"]
        LAYOUTS["Storage layouts & digests\n(data/defaults/)"]
        IDX["ext_NNNN_indexer\n(data/defaults/ + Autoconfig)"]
        THUMB["ext_NNNN_thumbnail\n(data/defaults/ + InitConfig + Autoconfig)"]
        OTHER["Metadata, migration, mets,\nro-crate, timestamp, ..."]
    end

    subgraph cli["gocfl-cli"]
        CMD["gocfl initconfig\nwriteDefaultExtensionConfigs()\nrunExtensionsInitConfig()"]
        ROOT["root.go startup\nrunExtensionsAutoconfig()"]
        OUT_EXT["extensions/\n  storageroot/<name>/config.json\n  object/<name>/config.json"]
        OUT_SCR["scripts/\n  extracted helper scripts"]
        OUT_TOML["gocfl.toml\n  (minimal or --fullconfig)"]
    end

    BUILTINS -. implements .-> DCP
    LAYOUTS -. implements .-> DCP
    OTHER -. implements .-> DCP
    IDX -. implements .-> DCP
    IDX -. implements .-> AC
    THUMB -. implements .-> DCP
    THUMB -. implements .-> IC
    THUMB -. implements .-> AC

    IC --> RES
    AC --> RES

    CMD --> REG
    ROOT --> REG
    REG --> EXT
    CMD -- "--extensions" --> OUT_EXT
    CMD -- "--scripts" --> OUT_SCR
    CMD --> OUT_TOML
```

## Two Distinct Configuration Layers

`gocfl` separates two different configuration concerns that must not be confused:

| Layer | Interface | Output | Purpose |
| --- | --- | --- | --- |
| OCFL extension `config.json` | `DefaultConfigProvider` | `extensions/storageroot/<name>/config.json` and `extensions/object/<name>/config.json` | Declares which OCFL extensions and options are written into a storage root or object. |
| Tool / runtime config | `InitializableConfig` / `Autoconfigurable` | `gocfl.toml` entries (e.g. `indexer.*`, `thumbnail.*`) + optional helper scripts | Adapts local tools, endpoints, and helper scripts to the host environment. |

## Optional Interfaces

### `DefaultConfigProvider`

```go
type DefaultConfigProvider interface {
    GetDefaultConfigs() (fs.FS, error)
}
```

Implementations embed their default OCFL extension JSON templates under `data/defaults/` and return the sub-filesystem rooted at `data/defaults/`:

```text
pkg/extensions/ext_<name>/
└── data/
    └── defaults/
        ├── storageroot/
        │   └── <extensionName>/
        │       └── config.json
        └── object/
            └── <extensionName>/
                └── config.json
```

Rules for the returned `fs.FS`:

- The root of the returned `fs.FS` **must** contain `storageroot/` and/or `object/` subdirectories.
- Extensions that only apply to one scope provide only the corresponding directory.
- Additional supporting files (such as JSON schemas like `gocfl-info-1.0.json`) may sit next to `config.json` and are copied alongside it.

### `InitializableConfig`

```go
type InitializableConfig interface {
    InitConfig(scriptFolder string, logger ocfllogger.OCFLLogger) (*AutoconfigResult, error)
}
```

Intended for environment initialization (such as `gocfl initconfig --scripts`):

- Generates default runtime configuration values for `gocfl.toml`.
- Extracts embedded helper scripts (if any) into `scriptFolder`, adjusts placeholders to discovered tool paths, and rewrites command strings to reference the extracted scripts.
- Emits structured `ConfigNotice` entries for unavailable tools, skipped scripts, or removed functions.

### `Autoconfigurable`

```go
type Autoconfigurable interface {
    Autoconfig(logger ocfllogger.OCFLLogger) (*AutoconfigResult, error)
}
```

Intended for dynamic host probing without extracting files:

- Probes installed binaries (e.g., `ffprobe`, `convert`, `identify`), local signature files, or HTTP services (e.g., Apache Tika).
- Returns adjusted key/value settings in `Values` and diagnostic hints in `Notices`.

## Structured Diagnostics: `AutoconfigResult` and `ConfigNotice`

Instead of returning only `map[string]string`, both `InitializableConfig` and `Autoconfigurable` return `*AutoconfigResult`:

```go
type AutoconfigResult struct {
    Values  map[string]string `json:"values,omitempty"`
    Notices []ConfigNotice    `json:"notices,omitempty"`
}
```

Each entry in `Notices` is a `ConfigNotice`:

| Field | Type | Description |
| --- | --- | --- |
| `Level` | `NoticeLevel` | Severity: `NoticeInfo` (`"info"`), `NoticeWarning` (`"warning"`), or `NoticeError` (`"error"`). |
| `Component` | `string` | Affected sub-component (e.g., `"siegfried"`, `"ffmpeg"`, `"imagemagick"`, `"tika"`, `"function.pdf"`). |
| `Message` | `string` | Human-readable summary of what happened. |
| `Hint` | `string` | Optional actionable detail (e.g., expected file path, missing binary name, or unreachable URL). |

Helper methods on `*AutoconfigResult`:

- `AddNotice(level, component, message, hint)`
- `AddInfo(component, message, hint)`
- `AddWarning(component, message, hint)`
- `AddError(component, message, hint)`
- `HasWarnings() bool` — returns `true` if any notice has level `NoticeWarning` or `NoticeError`.

`ConfigNotice.String()` formats entries consistently for logs:

```text
<level>: [<component>] <message> (<hint>)
```

## InitConfig & Autoconfig Sequence

```mermaid
sequenceDiagram
    participant CLI as gocfl-cli
    participant Reg as extension.GetRegisteredExtensions
    participant Ext as Registered Extension
    participant FS as Filesystem

    CLI->>Reg: range extension.GetRegisteredExtensions(logger)
    loop For each registered extension (sorted, lazy)
        Reg-->>CLI: RegisteredExtension{Name, Extension}
        alt Extracting defaults (--extensions)
            CLI->>Ext: type-assert DefaultConfigProvider
            Ext-->>CLI: fs.FS (data/defaults/)
            CLI->>FS: Copy storageroot/* and object/* to extension-folder
        end
        alt InitConfig with scripts enabled
            CLI->>Ext: type-assert InitializableConfig
            Ext->>FS: Write helper scripts to scriptFolder
            Ext-->>CLI: *AutoconfigResult{Values, Notices}
        else Autoconfig fallback / runtime startup
            CLI->>Ext: type-assert Autoconfigurable
            Ext-->>CLI: *AutoconfigResult{Values, Notices}
        end
        CLI->>CLI: Log Notices by Level (info / warn / error)
        CLI->>CLI: Merge Values into TOML config under prefix
    end
```

## Registry Iteration: `GetRegisteredExtensions`

`GetRegisteredExtensions(logger ocfllogger.OCFLLogger) iter.Seq2[RegisteredExtension, error]` (defined in `pkg/ocfl/extension/registration.go`) exposes all registered extensions in sorted order:

- **Lazy instantiation:** Each extension's `BuilderFunc` is called only when iteration reaches it.
- **Per-entry error handling:** A failing builder yields `(RegisteredExtension{}, err)` without aborting the entire iteration; callers decide whether to stop or continue.
- **Logger binding:** When `logger != nil`, the returned instance has `WithLogger(logger)` applied.
- **Duplicate names:** Extensions registered for both `storageroot` and `object` appear twice; callers that only inspect `DefaultConfigProvider` deduplicate by `RegisteredExtension.Name`.

## Built-in Default Configurations in `gocfl`

The two built-in extensions in `pkg/extensions/` provide embedded defaults under `data/defaults/`:

| Package | Extension Name | Scope | Default File | Key Settings & Purpose |
| --- | --- | --- | --- | --- |
| `ext_initial` | `initial` | `storageroot`, `object` | `data/defaults/<scope>/initial/config.json` | Points `"extension"` to `"NNNN-gocfl-extension-manager"` so `gocfl` activates its extension manager as the primary coordinator. |
| `ext_NNNN_gocfl_extension_manager` | `NNNN-gocfl-extension-manager` | `storageroot` | `data/defaults/storageroot/NNNN-gocfl-extension-manager/config.json` | `sort.StorageRootPath`: `["NNNN-direct-clean-path-layout"]`. `exclusion.StorageRootPath`: marks all 12 storage-root layout extensions mutually exclusive so layouts cannot chain accidentally (`NNNN-direct-clean-path-layout`, `0011`, `0003`, `0004`, `0002`, `0006`, `0007`, `0010`, `0012`, `NNNN-pairtree-storage-layout`, `NNNN-direct-path-layout`, `NNNN-uri-direct-storage-layout`). |
| `ext_NNNN_gocfl_extension_manager` | `NNNN-gocfl-extension-manager` | `object` | `data/defaults/object/NNNN-gocfl-extension-manager/config.json` | `sort.ObjectContentPath`: `["NNNN-direct-clean-path-layout", "NNNN-content-subpath"]`. `sort.ObjectChange`: `["NNNN-indexer", "NNNN-metafile"]`. `exclusion.ObjectContentPath`: excludes `["NNNN-direct-clean-path-layout", "NNNN-direct-path-layout"]`. |

---
- [Back to Extension Documentation](README.md)
- [Extension Interface](EXTENSION.md)
- [Custom Extensions Guide](../../../docs/custom_extensions.md)
