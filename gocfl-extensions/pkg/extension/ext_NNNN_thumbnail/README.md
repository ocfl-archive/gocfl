# NNNN-thumbnail

This OCFL extension provides support for the automatic generation of preview images (thumbnails).

Further information can be found in [NNNN-thumbnail.md](NNNN-thumbnail.md).

## Usage

### Activation

Extensions must be explicitly activated by importing them for their side effects (using the blank identifier `_`). This registers the extension within the `gocfl` library.

```go
import _ "github.com/ocfl-archive/gocfl-extensions/pkg/extension/ext_NNNN_thumbnail"
```

### Manual Initialization

For active use, this extension must be manually initialized.

```go
// Initialize the thumbnail extension with configuration and source file system
ext_NNNN_thumbnail.Init(&conf.Thumbnail, sourceFS, logger)
```

### Optional `govips` (`libvips`) Support

Image thumbnail generation during streaming uses Go's native `image` package by default (`id: "internal"`). An optional in-process implementation backed by [`govips`](https://github.com/davidbyttow/govips) (`libvips`, `id: "internal govips"`) is provided by the separate Go module `github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4`. Standard builds do not require `libvips`, CGO, or the optional module.

Import the optional provider for side effects in your application's `main` package (or the package that initializes the extension) so its `init()` function registers it via `ext_NNNN_thumbnail.RegisterImageThumbnailProvider`:

```go
import _ "github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4"
```

Then compile with CGO enabled and the `govips` build tag (identical to `github.com/ocfl-archive/indexer/govips/v3`):

```bash
CGO_ENABLED=1 go build -tags=govips ...
```

If the blank import, `CGO_ENABLED=1`, or `-tags=govips` is omitted, streaming image thumbnail generation silently falls back to the native Go decoder/resizer.

#### Native Prerequisites

`govips` compiles against `libvips` 8.14+ via CGO and `pkg-config`. Install a C compiler, `pkg-config`, and `libvips` development headers (`libvips-dev` / `vips-dev` / `vips` / MSYS2 `mingw-w64-x86_64-vips`) and verify with:

```bash
pkg-config --modversion vips
```
