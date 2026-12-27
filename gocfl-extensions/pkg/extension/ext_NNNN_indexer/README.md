# NNNN-indexer

This OCFL extension provides support for indexing content.

Further information can be found in [NNNN-indexer.md](NNNN-indexer.md).

## Usage

### Activation

Extensions must be explicitly activated by importing them for their side effects (using the blank identifier `_`). This registers the extension within the `gocfl` library.

```go
import _ "github.com/ocfl-archive/gocfl-extensions/pkg/extension/ext_NNNN_indexer"
```

### Manual Initialization

For active use, this extension must be manually initialized.

```go
// Initialize the indexer extension with service address, configuration, local cache and logger
ext_NNNN_indexer.Init(addr, &conf.Indexer, localCache, logger)
```

### Optional YARA-X Support

YARA-X is optional. The standard build, including Windows builds, does not need the native YARA-X library. Leave `[Indexer.YaraX].enabled` false and do not import the optional module unless YARA-X scanning is needed.

To enable scanning, configure rules in the indexer service and add `yarax` to the `actions` list in the `NNNN-indexer` object configuration. The application must also import the optional provider for side effects:

```go
import _ "github.com/ocfl-archive/indexer/v3/yarax"
```

Then compile with CGO and the `yarax` build tag, and make the native `yara_x_capi` library available through `pkg-config`:

```bash
CGO_ENABLED=1 go build -tags=yarax ...
```

Indexer core `v3.0.52` and the nested `yarax` module are versioned separately. The core tag does not automatically make a nested-module version available, and no `yarax/*` release tag was found when this documentation was updated. Use a published `yarax` module version when available, or use the module from a local workspace; do not assume `v3.0.52` is a valid version for the optional module. Enabling YARA-X without importing a provider returns an initialization error with its cause.

See the [Indexer YARA-X action documentation](https://github.com/ocfl-archive/indexer/blob/v3.0.52/docs/actions/yarax.md) for rule formats, configuration fields, result details and additional setup information.

### Optional `govips` (`libvips`) Support

The `identify` action uses the ImageMagick CLI (`engine: "imagemagick"`) by default. An optional in-process implementation backed by [`govips`](https://github.com/davidbyttow/govips) (`libvips`, `engine: "govips"`) is provided by the separate Go module `github.com/ocfl-archive/indexer/v3/govips`. Standard builds do not require `libvips`, CGO, or the optional module.

#### 1. Native Prerequisites

`govips` compiles against `libvips` via CGO and `pkg-config`. Install a C compiler, `pkg-config`, and `libvips` 8.14+ development libraries:

- **Debian / Ubuntu:** `sudo apt-get update && sudo apt-get install -y build-essential pkg-config libvips-dev`
- **Alpine Linux:** `apk add --no-cache build-base pkgconf vips-dev`
- **macOS (Homebrew):** `brew install pkg-config vips`
- **Windows (MSYS2 / MinGW-w64):** Install `mingw-w64-x86_64-gcc`, `mingw-w64-x86_64-pkgconf`, and `mingw-w64-x86_64-vips`, and add the MSYS2 MinGW `bin` directory to `PATH`.

Verify discovery with:

```bash
pkg-config --modversion vips
```

#### 2. Module Import and Build

Add matching versions of the core indexer module and the optional `govips` module:

```bash
go get github.com/ocfl-archive/indexer/v3@vX.Y.Z
go get github.com/ocfl-archive/indexer/v3/govips@vX.Y.Z
```

The core indexer module and the nested `govips` module are versioned separately. The `v3.0.54` tag currently referenced in `gocfl-extensions/go.mod` does not yet include the `govips` module, and no `govips/*` release tag was found when this documentation was updated. Use a matching published version when available, or include the module from a local workspace (`go work use ...` / `replace`).

Import the optional provider for side effects in your application's `main` package (or the package that initializes the indexer) so its `init()` function registers it via `indexer.RegisterImageMagickActionProvider`:

```go
import _ "github.com/ocfl-archive/indexer/v3/govips"
```

Then compile with CGO enabled and the `govips` build tag:

```bash
CGO_ENABLED=1 go build -tags=govips ...
```

If `libvips` is installed outside standard paths, set `PKG_CONFIG_PATH` during the build and `LD_LIBRARY_PATH` (Linux) / `DYLD_LIBRARY_PATH` (macOS) at runtime.

> **Build tags:** The indexer `govips` module uses `-tags=govips`, while the `NNNN-thumbnail` extension uses `-tags=vips`. To combine optional features in one build, pass comma-separated tags (e.g. `-tags=govips,yarax` or `-tags=govips,vips`).

#### 3. Configuration

Both configuration layers must enable `identify`:

1. Keep `[Indexer.ImageMagick]` enabled in the indexer configuration (or `ImageMagick.Enabled = true` in Go). The CLI-specific fields `identify`, `convert`, and `wsl` are ignored by `NewActionIdentifyGoVips`:

```toml
[Indexer.ImageMagick]
enabled = true
timeout = "480s"
online = true
```

2. Include `identify` in this extension's `actions` list:

```json
{"actions": ["identify"]}
```

#### 4. Behavior and Caveats

| Build setup | `[Indexer.ImageMagick] enabled = false` | `[Indexer.ImageMagick] enabled = true` |
| --- | --- | --- |
| Core module only | Skipped | Uses ImageMagick CLI (`engine: "imagemagick"`) |
| `govips` imported, without `CGO_ENABLED=1` and `-tags=govips` | Skipped | Silently falls back to ImageMagick CLI (`engine: "imagemagick"`) |
| `govips` imported, with `CGO_ENABLED=1`, `-tags=govips`, and `libvips` | Skipped | Uses in-process `govips`/`libvips` (`engine: "govips"`) |

- **Silent fallback:** Unlike `yarax` (which returns `ErrYaraXCgoRequired` when enabled without a registered provider), a missing `govips` provider does **not** return an error. If the blank import, `CGO_ENABLED=1`, or `-tags=govips` is missing, `NewActionIdentifyV2` silently falls back to the ImageMagick CLI backend. Confirm activation by checking `metadata.identify.engine == "govips"` in the output.
- **`Autoconfig` / `OptimizeConfig`:** When `conf.ImageMagick.Enabled` is `true`, `ext_NNNN_indexer.Autoconfig` still probes for the `convert` and `identify` executables and sets `ImageMagick.Enabled = false` if either binary is missing. Do not rely on `Autoconfig` (or the deprecated `util.OptimizeConfig` in the indexer module) when running with `govips` without ImageMagick installed.
- **Metadata output:** `ResultV2.Metadata["identify"]` stores the shared `indexer.IdentifyMetadata` struct (aliased as `govips.IdentifyMetadata`) with `engine: "govips"`.

See the [Indexer `identify` / `govips` action documentation](https://github.com/ocfl-archive/indexer/blob/main/docs/actions/identify.md) for the full configuration reference and metadata fields.

### EXIF Action

The `exif` action extracts EXIF metadata in pure Go using [`github.com/jotadrilo/exif`](https://github.com/jotadrilo/exif). It is built into the core `github.com/ocfl-archive/indexer/v3` module and does **not** require CGO, a build tag, an external CLI tool, or a separate optional module import.

#### Supported Formats

Files are matched by extension or MIME type:

- **Extensions:** `.jpg`, `.jpeg`, `.jpe`, `.tif`, `.tiff`, `.png`, `.webp`
- **MIME types:** `image/jpeg`, `image/jpg`, `image/tiff`, `image/x-tiff`, `image/png`, `image/webp`

#### Configuration

Both configuration layers must enable `exif`:

1. Enable `[Indexer.Exif]` in the indexer configuration (disabled by default):

```toml
[Indexer.Exif]
enabled = true
includetags = false   # Include all decoded EXIF tags in metadata output
maxmetadata = 0       # Max EXIF block size in bytes for PNG, WebP, or raw EXIF streams (0 = library default 4 MiB)
maxtiff = 0           # Max TIFF file size in bytes (0 = library default 64 MiB)
maxscan = 0           # Max bytes skipped while searching for metadata (0 = library default 1 GiB)
```

2. Include `exif` in this extension's `actions` list:

```json
{"actions": ["exif"]}
```

#### Behavior and Metadata Output

- **Output structure:** Stored under `ResultV2.Metadata["exif"]` as `indexer.ExifMetadata` with `byte_order`, `orientation`, `width`, `height`, `make`, `model`, `datetime_original` (RFC 3339), `has_time_offset`, and optional `gps` (`latitude`, `longitude`, `altitude`, `has_altitude`). When `width` and `height` are positive, `ResultV2.Width` and `ResultV2.Height` are also populated.
- **Decoded tags:** When `includetags = true`, `tags` contains `ExifTag` entries (`ifd`, `id`, `name`, `type`, `count`, `value`). Array tag values with more than 32 entries are omitted (`value` left empty).
- **Local files vs. streams:** Supports both `ACTFILEHEAD` and `ACTSTREAM`. When invoked on a local file (`DoV2`), `*os.File` implements `io.Seeker`, so the decoder skips pixel data without reading the entire file.
- **Missing EXIF / unknown format:** `exif.ErrNoExif` returns an empty `ResultV2` without an error; `exif.ErrUnknownFormat` returns no result (`nil, nil`). Other decode errors are returned wrapped as `cannot decode EXIF metadata`.
