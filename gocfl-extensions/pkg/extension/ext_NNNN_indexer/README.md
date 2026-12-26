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
