---
name: gocfl-extension-development
description: Guide for developing custom OCFL Storage Root and Object extensions for the gocfl library in Go. Use when creating custom storage layouts, metadata extractors, path transformers, streaming hooks, content change hooks, or new version triggers in OCFL repositories.
---

# GOCFL Extension Development

This skill provides comprehensive instructions for developing custom extensions for the `gocfl` library in Go. `gocfl` provides a modular extension hook system that allows developers to customize storage root layouts, object path transformations, metadata extraction, stream processing, version lifecycle events, and fixity calculations.

---

## 1. Extension Architecture Overview

An OCFL extension in `gocfl` can apply to:
1. **Storage Roots**: Responsible for storage root layout algorithms (mapping object IDs to directory paths, e.g., PairTree or custom hash layouts).
2. **Objects**: Responsible for object-level hooks (metadata extraction, path transformation, auditing, format migrations, file streaming, fixity generation).

Every extension implements the `extension.Extension` base interface and optionally one or more **Hook Interfaces**.

### Base Interface (`pkg/ocfl/extension/extension.go`)

```go
type Extension interface {
    GetName() string
    WithLogger(logger ocfllogger.OCFLLogger) Extension
    SetParams(params map[string]string) error
    GetConfig() any
    Load(data json.RawMessage, extFS fs.FS) error
    WriteConfig(fsys appendfs.FS) error
    IsRegistered() bool
    Terminate() error
}
```

### Base Config Struct (`extension.ExtensionConfig`)

Extensions typically embed `*extension.ExtensionConfig` to automatically inherit standard configuration fields (such as `ExtensionName`).

```go
type MyExtensionConfig struct {
    *extension.ExtensionConfig
    CustomParam string `json:"customParam"`
}
```

---

## 2. Basic Extension Boilerplate

Below is the standard boilerplate for an extension:

```go
package myextension

import (
    "encoding/json"
    "io/fs"

    "emperror.dev/errors"
    "github.com/ocfl-archive/filesystem/pkg/appendfs"
    "github.com/ocfl-archive/filesystem/pkg/writefs"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const ExtensionName = "NNNN-my-extension"

type Config struct {
    *extension.ExtensionConfig
    Setting string `json:"setting"`
}

type MyExtension struct {
    *Config
    logger ocfllogger.OCFLLogger
}

// NewExtension creates an uninitialized extension instance for registration.
func NewExtension() (extension.Extension, error) {
    return &MyExtension{
        Config: &Config{
            ExtensionConfig: &extension.ExtensionConfig{
                ExtensionName: ExtensionName,
            },
        },
    }, nil
}

func (e *MyExtension) GetName() string { return ExtensionName }

func (e *MyExtension) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
    e.logger = logger.With("extension", ExtensionName)
    return e
}

func (e *MyExtension) SetParams(params map[string]string) error {
    if val, ok := params["setting"]; ok {
        e.Setting = val
    }
    return nil
}

func (e *MyExtension) GetConfig() any { return e.Config }

func (e *MyExtension) Load(data json.RawMessage, extFS fs.FS) error {
    if err := json.Unmarshal(data, e.Config); err != nil {
        return errors.Wrapf(err, "cannot unmarshal config for %s", ExtensionName)
    }
    return nil
}

func (e *MyExtension) WriteConfig(fsys appendfs.FS) error {
    writer, err := writefs.Create(fsys, "config.json")
    if err != nil {
        return errors.Wrap(err, "cannot create config.json")
    }
    defer writer.Close()
    return json.NewEncoder(writer).Encode(e.Config)
}

func (e *MyExtension) IsRegistered() bool { return true }

func (e *MyExtension) Terminate() error { return nil }
```

---

## 3. Extension Registration & CLI Parameters

Register extensions during package initialization (`init()`). You can register an extension for Storage Roots, Objects, or both.

```go
package myextension

import (
    _ "embed"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
)

//go:embed README.md
var extensionDoc string

func init() {
    // Register for Storage Root if it implements ExtensionStorageRootPath
    extension.RegisterExtensionStorageRoot(ExtensionName, NewExtension, GetExternalParams, &extensionDoc)

    // Register for Objects if it implements Object hooks
    extension.RegisterExtensionObject(ExtensionName, NewExtension, GetExternalParams, &extensionDoc)
}

func GetExternalParams() ([]*extension.ExternalParam, error) {
    return []*extension.ExternalParam{
        {
            ExtensionName: ExtensionName,
            Functions:     []string{"add", "update", "create"},
            Param:         "setting",
            Description:   "Custom configuration setting for my extension",
        },
    }, nil
}
```

---

## 4. Extension Hooks Catalog

The `ExtensionManager` checks which hook interfaces an extension implements via type assertions and calls them at specific lifecycle points.

### 4.1 Storage Root Path Hook (`storageroot.ExtensionStorageRootPath`)
Used to determine object directory layout within an OCFL Storage Root.

```go
import "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"

// Implements storageroot.ExtensionStorageRootPath
func (e *MyExtension) BuildStorageRootPath(sr storageroot.StorageRoot, id string) (string, error) {
    // Example: Hashed 2-tier path layout: e.g. "a1/b2/my-object-id"
    hash := sha256.Sum256([]byte(id))
    hashHex := hex.EncodeToString(hash[:])
    return fmt.Sprintf("%s/%s/%s", hashHex[0:2], hashHex[2:4], id), nil
}

func (e *MyExtension) WriteLayout(fsys appendfs.FS) error {
    // Write ocfl_layout.json if required by specification
    return nil
}
```

### 4.2 Object Manifest Path Hook (`object.ExtensionObjectContentPath`)
Transforms physical storage paths inside an object version's `content/` folder.

```go
// Implements object.ExtensionObjectContentPath
func (e *MyExtension) BuildObjectManifestPath(originalPath string, area string) (string, error) {
    // Example: prefix all files with a specific subfolder
    return "data/" + originalPath, nil
}
```

### 4.3 Content Change Hooks (`object.ExtensionContentChange`)
Notified before and after files are added, updated, or deleted in an object version.

```go
// Implements object.ExtensionContentChange
func (e *MyExtension) AddFileBefore(obj object.VersionWriter, sourceFS fs.FS, source, dest, area string, isDir bool) error {
    e.logger.Debug().Msgf("Adding file: %s -> %s", source, dest)
    return nil
}

func (e *MyExtension) AddFileAfter(obj object.VersionWriter, sourceFS fs.FS, source []string, internalPath, digest, area string, isDir bool) error {
    e.logger.Debug().Msgf("File added: %s (digest: %s)", internalPath, digest)
    return nil
}

func (e *MyExtension) UpdateFileBefore(obj object.VersionWriter, sourceFS fs.FS, source, dest, area string, isDir bool) error {
    return nil
}

func (e *MyExtension) UpdateFileAfter(obj object.VersionWriter, sourceFS fs.FS, source, area string, isDir bool) error {
    return nil
}

func (e *MyExtension) DeleteFileBefore(obj object.VersionWriter, dest, area string) error {
    return nil
}

func (e *MyExtension) DeleteFileAfter(obj object.VersionWriter, dest, area string) error {
    return nil
}
```

### 4.4 Object Change Hooks (`object.ExtensionObjectChange`)
Notified before and after an object version transaction starts or commits.

```go
// Implements object.ExtensionObjectChange
func (e *MyExtension) UpdateObjectBefore(obj object.VersionWriter) error {
    e.logger.Info().Msg("Starting object update transaction")
    return nil
}

func (e *MyExtension) UpdateObjectAfter(obj object.VersionWriter) error {
    e.logger.Info().Msg("Object update transaction committed successfully")
    return nil
}
```

### 4.5 Technical Metadata Hook (`object.ExtensionMetadata`)
Extracts or synthesizes custom metadata returned during object description/inspection.

```go
// Implements object.ExtensionMetadata
func (e *MyExtension) GetMetadata(sourceFS fs.FS, obj object.Object) (map[string]any, error) {
    inv := obj.GetInventory()
    return map[string]any{
        "custom-field": e.Setting,
        "head-version": inv.GetHead().String(),
        "total-files":  len(inv.GetState()),
    }, nil
}
```

### 4.6 Stream Processing Hook (`object.ExtensionStream`)
Intercepts data streams concurrently during file writes via `io.MultiWriter`. Useful for computing custom hashes, extracting metadata, or counting stream length without re-reading the file.

```go
// Implements object.ExtensionStream
func (e *MyExtension) StreamObject(obj object.VersionWriter, reader io.Reader, stateFiles []string, dest string) error {
    // reader is piped concurrently during ingestion
    hasher := md5.New()
    if _, err := io.Copy(hasher, reader); err != nil {
        return errors.Wrapf(err, "stream processing error for %s", dest)
    }
    e.logger.Debug().Msgf("Calculated MD5 for %s: %x", dest, hasher.Sum(nil))
    return nil
}
```

### 4.7 Fixity Digest Hook (`object.ExtensionFixityDigest`)
Declares additional checksum algorithms (e.g. SHA-1, SHA-256, MD5) to compute and store in the inventory's `fixity` block.

```go
import "github.com/je4/utils/v2/pkg/checksum"

// Implements object.ExtensionFixityDigest
func (e *MyExtension) GetFixityDigests() []checksum.DigestAlgorithm {
    return []checksum.DigestAlgorithm{
        checksum.DigestSHA256,
        checksum.DigestMD5,
    }
}
```

### 4.8 New Version Trigger Hook (`object.ExtensionNewVersion`)
Allows an extension to inspect the state and automatically trigger or generate subsequent version deposits (e.g., auto-generating thumbnails, METS/PREMIS manifests, or derivative formats).

```go
// Implements object.ExtensionNewVersion
func (e *MyExtension) NeedNewVersion(obj object.VersionWriter) (bool, error) {
    // Check if an additional version needs to be created
    return false, nil
}

func (e *MyExtension) DoNewVersion(obj object.VersionWriter) error {
    // Perform file additions or updates in the auto-created version
    return nil
}
```

---

## 5. Complete Example: Custom Metadata Indexing Extension

```go
package metaindexer

import (
    "encoding/json"
    "fmt"
    "io/fs"

    "emperror.dev/errors"
    "github.com/ocfl-archive/filesystem/pkg/appendfs"
    "github.com/ocfl-archive/filesystem/pkg/writefs"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
    "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const ExtensionName = "NNNN-metadata-indexer"

type Config struct {
    *extension.ExtensionConfig
    Environment string `json:"environment"`
}

type MetadataIndexerExtension struct {
    *Config
    logger ocfllogger.OCFLLogger
}

func NewMetadataIndexer() (extension.Extension, error) {
    return &MetadataIndexerExtension{
        Config: &Config{
            ExtensionConfig: &extension.ExtensionConfig{
                ExtensionName: ExtensionName,
            },
            Environment: "production",
        },
    }, nil
}

func (e *MetadataIndexerExtension) GetName() string { return ExtensionName }

func (e *MetadataIndexerExtension) WithLogger(l ocfllogger.OCFLLogger) extension.Extension {
    e.logger = l.With("extension", ExtensionName)
    return e
}

func (e *MetadataIndexerExtension) SetParams(p map[string]string) error {
    if env, ok := p["environment"]; ok {
        e.Environment = env
    }
    return nil
}

func (e *MetadataIndexerExtension) GetConfig() any { return e.Config }

func (e *MetadataIndexerExtension) Load(data json.RawMessage, extFS fs.FS) error {
    return json.Unmarshal(data, e.Config)
}

func (e *MetadataIndexerExtension) WriteConfig(fsys appendfs.FS) error {
    w, err := writefs.Create(fsys, "config.json")
    if err != nil {
        return errors.Wrap(err, "cannot create config.json")
    }
    defer w.Close()
    return json.NewEncoder(w).Encode(e.Config)
}

func (e *MetadataIndexerExtension) IsRegistered() bool { return true }
func (e *MetadataIndexerExtension) Terminate() error   { return nil }

// Implements object.ExtensionMetadata
func (e *MetadataIndexerExtension) GetMetadata(sourceFS fs.FS, obj object.Object) (map[string]any, error) {
    inv := obj.GetInventory()
    files := inv.GetStateFiles()

    return map[string]any{
        "environment": e.Environment,
        "object_id":   inv.GetID(),
        "head":        inv.GetHead().String(),
        "file_count":  len(files),
    }, nil
}

func init() {
    extension.RegisterExtensionObject(ExtensionName, NewMetadataIndexer, func() ([]*extension.ExternalParam, error) {
        return []*extension.ExternalParam{
            {
                ExtensionName: ExtensionName,
                Functions:     []string{"add", "update"},
                Param:         "environment",
                Description:   "Deployment environment tag for metadata",
            },
        }, nil
    }, nil)
}
```

---

## 6. Best Practices for GOCFL Extensions

1. **Error Handling**: Wrap errors using `emperror.dev/errors.Wrap` or `Wrapf` to preserve stack traces and contextual error information.
2. **Contextual Logging**: Always use `e.logger` created via `WithLogger`. Avoid writing directly to stdout or stderr.
3. **Idempotency**: Hooks may be called repeatedly during retry attempts or batch ingestion. Ensure operations are safe and idempotent.
4. **Performance**: Hooks such as `BuildObjectManifestPath` or `AddFileBefore` run on every single file. Keep CPU and I/O overhead minimal.
5. **Thread Safety**: Multiple goroutines or workers may interact with extension methods; protect shared mutable state with `sync.RWMutex`.
