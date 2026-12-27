# GOCFL

Go OCFL implementation.

## Installation

### Via go ecosystem

`go install github.com/ocfl-archive/gocfl/gocfl-cli/gocfl@latest`

### Via GitHub repository

* navigate to the `gocfl` directory (you should see `main.go`).
* run `go mod tidy` to update local dependencies.
* run `go build -o gocfl` to create a locally compiled `gocfl` binary.

> Standard release builds use `CGO_ENABLED=0`. Optional build tags `imagick` and `vips` are available if the corresponding C libraries are installed.

### Configuration

GOCFL relies on a configuration file to activate, among other things, indexing,
and migration capabilities of the tool.

You can generate a local configuration file (along with default extension
templates and helper scripts) using `gocfl initconfig` (see [initconfig](docs/initconfig.md)).
A sample configuration file can also be found at [gocfl2.toml][config-1].

[config-1]: ./config/gocfl2.toml

#### Pointing to a custom configuration

GOCFL is compiled with an embedded base configuration file located at
`./internal/base.toml`. If no `--config` flag is given, GOCFL also checks
`~/gocfl/gocfl.toml`, `/etc/gocfl.toml`, and `/opt/gocfl/gocfl.toml` in that
order. Optionally, you can supply your own configuration file, e.g. for an `add`
command:

```sh
./gocfl add \
 ./storage_root /tmp/ocfltest1/ \
 -u "Jane Doe" \
 -a "mailto:user@domain" \
 -m "initial add" \
 --object-id 'id:abc123' \
 --config custom-config.toml
```

#### Built-in extension profiles (`--profile`)

For `init`, `create`, `add`, and `initconfig`, you can select a built-in
profile without creating an external TOML file. Profiles are embedded under
`./internal/profiles/*.toml` and configure `[defaultextensions]`
(`storageroot` / `object`) as well as related parameters such as `[indexer]`
and `[thumbnail]`:

| Profile | Description |
| --- | --- |
| `default` | Standard storage root/object extensions (`NNNN-filesystem` enabled), indexer and thumbnail disabled. |
| `minimal` | Core layout/manager extensions only; indexer, indexer checksum, and thumbnail disabled. |
| `full` | Common object extensions including `NNNN-content-subpath`, `NNNN-filesystem`, `NNNN-indexer`, and `NNNN-thumbnail`, with indexer (`sha512` checksum) and thumbnail enabled. |

Example:

```sh
gocfl create ./ocfl_create.zip /tmp/testdata \
  -u "Jane Doe" \
  -a "mailto:user@domain" \
  -m "initial add" \
  --object-id 'id:abc123' \
  --profile full
```

By default, extension `config.json` files for a profile are loaded from the
embedded `data/defaults/` directories of the registered Go extension packages
(unless `--storageroot-extension-folder` or `--object-extension-folder` is set).

If you pass `--profile` and an explicit (`--config`) or auto-discovered
(`~/gocfl/gocfl.toml`, `/etc/gocfl.toml`, `/opt/gocfl/gocfl.toml`) TOML file
defines any key that is also set by the selected profile (case-insensitive),
`gocfl` aborts with an error listing the conflicting keys. Non-overlapping keys
in the external TOML file continue to work normally.

#### Extension Configuration Validation

By default, extension configurations (`config.json` files within extension folders) are strictly validated against their respective schemas. Any unknown, missing, or malformed configuration properties will cause validation or execution to fail immediately.

To disable strict validation and allow lazy mode (e.g. for backward compatibility with non-standard configurations), you can:
- Pass the global command line flag `--lazy-extension-config`
- Set `lazyextensionconfig = true` in your configuration file:

```toml
# gocfl.toml
lazyextensionconfig = true
```

### Additional tools

GOCFL is optimized next to the following Windows utilities and you will find
references to them under Indexer and Migration settings in the config toml file:

* `magick.exe convert` via [ImageMagick](https://imagemagick.org/)
* `magick.exe identify` via [ImageMagick](https://imagemagick.org/)
* `ffmpeg.exe` via [FFmpeg](https://ffmpeg.org/)
* `ffprobe.exe` via [FFmpeg](https://ffmpeg.org/)
* `gswin64.exe` via [Ghostscript](https://www.ghostscript.com/)
* `powershell.exe` via [Windows Powershell](https://learn.microsoft.com/en-us/powershell/)

With the exception of Powershell (discussed below) you should be able to find
drop-in replacements in 'nix-like systems, e.g. `magick.exe convert` becomes `magick convert`
in Linux, `magick.exe identify` becomes `magick identify`, and `gswin64` becomes `gs`.

#### Thumbnail Scripts

Helper scripts used to generate thumbnails for video and PDF are embedded in the
`ext_NNNN_thumbnail` extension (in `gocfl-extensions`) and extracted to the
configured `--script-folder` when running `gocfl initconfig --scripts`.

### Invoking indexing and migration

Select which embedded default extensions to use in the `[defaultextensions]`
section of your TOML configuration file (or via `--profile`), or point directly
to an external extension directory with `--storageroot-extension-folder` /
`--object-extension-folder`. You can extract the default extension templates
with `gocfl initconfig --extensions`.

```toml
[defaultextensions]
storageroot = [
    "initial",
    "0004-hashed-n-tuple-storage-layout",
    "0009-digest-algorithms",
    "NNNN-gocfl-extension-manager",
]
object = [
    "initial",
    "0009-digest-algorithms",
    "0011-direct-clean-path-layout",
    "NNNN-gocfl-extension-manager",
    "NNNN-filesystem",
]
```

Providing the additional tools are configured correctly, and the respective
feature is enabled in the config (e.g. `enabled = true` under `[indexer]` or
`[thumbnail]`, or `enable = true` under `[migration]`), they will run during
GOCFL activities such as `add`.

## GOCFL Functionality

This tool provides a command line interface for the Oxford Common Filesystem Layout ([OCFL][ocfl-1]) and
focuses on `creation`, `update`, `validation` and `extraction` of OCFL
StorageRoots and Objects using the [GOCFL library](https://github.com/ocfl-archive/gocfl).

[ocfl-1]: https://ocfl.io/

GOCFL supports the following subcommands

* [init](docs/init.md)
* [initconfig](docs/initconfig.md)
* [add](docs/add.md)
* [create](docs/create.md)
* [update](docs/update.md)
* [validate](docs/validate.md)
* [stat](docs/stat.md)
* [extract](docs/extract.md)
* [extractmeta](docs/extractmeta.md)
* [display](docs/display.md)
* [test](docs/test.md) ([latest fixture test report](docs/ocfl_fixture_test_results.md))
* `version`

There's a [quickstart guide](docs/quickstart.md) available.

For developers, package documentation is available in the [GOCFL library repository](https://github.com/ocfl-archive/gocfl).

### Why GOCFL

There are several [OCFL tools & libraries][ocfl-2] that already exist. This
software is built with the following motivation (leveraging the [GOCFL library](https://github.com/ocfl-archive/gocfl)):

* I/O performance.
* Containers.
* Encryption.
* Extensions.
* Indexing.

[ocfl-2]: https://github.com/OCFL/spec/wiki/Implementations#code-libraries-validators-and-other-tools

#### I/O Performance

Regarding performance, Storage I/O generates the main performance issues.
Therefore, every file should be read and written only once. Only in case of
deduplication, the checksum of a file is calculated before ingest and a second
time while ingesting.

#### Containers

Serialization of an OCFL Storage Root into a container format like ZIP must not
generate overhead on disk I/O. Therefor generation of an OCFL Container is
possible without an intermediary OCFL Storage Root on a filesystem.

#### Encryption

For storing OCFL containers in low-security locations (cloud storage, etc.),
it's possible to create an AES-256 encrypted container on ingest.

#### Extensions

The extensions described in the OCFL standard are quite open in their
functionality and may belong to the [Storage Root][ext-1] or [Object][ext-2].
Since there's no specification of a generic extension api, it's difficult to
integrate specific extension hooks into other libraries. This library identifies
7 different extension hooks so far.

[ext-1]: https://ocfl.io/1.1/spec/#storage-root-extensions
[ext-2]: https://ocfl.io/1.1/spec/#object-extensions

#### Indexer

When content is ingested into OCFL objects, technical metadata should be
extracted and stored alongside the manifest data. This allows technical metadata
to be extracted alongside the content. Since the OCFL structure is quite rigid,
there's a need for a special extension to support this.

### GOCFL Functionality List

<!--markdownlint-disable-->

* [x] Supports local filesystems
* [x] Supports S3 Cloud Storage (via [MinIO Client SDK](https://github.com/minio/minio-go))
* [ ] SFTP Storage
* [ ] Google Cloud Storage
* [x] Serialization into ZIP Container
* [x] AES Encryption of Container
* [x] Supports mixing of source and target storage systems
* [x] Non blocking validation (does not stop on validation errors)
* [x] Support for OCFL v1.0 and v1.1
* [ ] Documentation for API
* [x] Digest Algorithms for Manifest: SHA512, SHA256
* [x] Fixity Algorithms: SHA1, SHA256, SHA512, BLAKE2b-160, BLAKE2b-256, BLAKE2b-384, BLAKE2b-512, MD5
* [x] Concurrent checksum generation on ingest/extract (multi-threaded)
* [x] Minimized I/O (data is read and written only once on Object creation)
* [x] Update strategy echo (incl. deletions) and contribute
* [x] Deduplication (needs double read of all content files, switchable)
* [x] Nearly full coverage of validation errors and warnings
* [x] Content information
* [x] Extraction with version selection
* [x] Display of content via Webserver
* [x] Report generation
* [Community Extensions](https://github.com/OCFL/extensions/docs)
  * [x] initial
  * [x] 0001-digest-algorithms
  * [x] 0002-flat-direct-storage-layout
  * [x] 0003-hash-and-id-n-tuple-storage-layout
  * [x] 0004-hashed-n-tuple-storage-layout
  * [ ] 0005-mutable-head
  * [x] 0006-flat-omit-prefix-storage-layout
  * [x] 0007-n-tuple-omit-prefix-storage-layout
  * [ ] 0008-schema-registry
  * [x] 0009-digest-algorithms
  * [ ] 0010-differential-n-tuple-omit-prefix-storage-layout.md
  * [x] 0011-direct-clean-path-layout
* Local Extensions
  * [x] [NNNN-pairtree-storage-layout](https://pythonhosted.org/Pairtree/pairtree.pairtree_client.PairtreeStorageClient-class.html)
  * [x] NNNN-content-subpath (integration of non-payload files in content)
  * [x] NNNN-metafile (integration of a metadata file)
  * [x] NNNN-mets (generation of mets and premis files)
  * [x] NNNN-indexer (technical metadata indexing)
  * [x] NNNN-migration (migration of file formats)
  * [x] NNNN-gocfl-extension-manager (initial extension for sorted exclusion and sorted execution)
  * [x] NNNN-filesystem (filesystem metadata extension)
  * [x] NNNN-thumbnail (generation of thumbnails)

<!--markdownlint-enable-->

### Command Line Interface

```text
A fast and reliable OCFL creator, extractor and validator.
source code is available at: https://github.com/ocfl-archive/gocfl/tree/main/gocfl-cli

by Jürgen Enge (University Library Basel, juergen@info-age.net)

Usage:
  gocfl [flags]
  gocfl [command]

Available Commands:
  add         adds new object to existing ocfl structure
  completion  Generate the autocompletion script for the specified shell
  create      creates a new ocfl structure with initial content of one object
  display     show content of ocfl object in webbrowser
  extract     extract version of ocfl content
  extractmeta extract metadata from ocfl structure
  help        Help about any command
  init        initializes an empty ocfl structure
  initconfig  store configuration of gocfl in toml format
  stat        statistics of an ocfl structure
  test        check ocfl fixtures
  update      update object in existing ocfl structure
  validate    validates an ocfl structure
  version     show version details and direct module dependencies

Flags:
      --autoconfig[=true|false]              enable automatic configuration
      --config string                        config file (default is embedded)
      --error-config string                  error config file (default is embedded)
  -h, --help[=true|false]                    help for gocfl
      --lazy-extension-config[=true|false]   disable strict extension config validation and allow lazy mode
      --log-file string                      log output file (default is console)
      --log-level string                     log level (CRITICAL|ERROR|WARNING|NOTICE|INFO|DEBUG)
      --s3-access-key-id string              Access Key ID for S3 Buckets
      --s3-endpoint string                   Endpoint for S3 Buckets
      --s3-region string                     Region for S3 Access
      --s3-secret-access-key string          Secret Access Key for S3 Buckets
  -v, --version[=true|false]                 version for gocfl

Use "gocfl [command] --help" for more information about a command.
```

## Development

### Goreleaser

Builds are done using goreleaser. A GitHub workflow will take care of this,
that being said, you can run goreleaser as follows:

> NB. Builds will land in the `dist/` directory.

#### Update or install goreleaser

```sh
go install github.com/goreleaser/goreleaser/v2@latest
```

#### Create a snapshot

E.g. if you haven't a tag of your current repository state.

```sh
goreleaser build --snapshot --single-target --clean -f gocfl-cli/.goreleaser.yml
```

#### Create a release build

To create a release build for the local operating system and architecture:

```sh
  goreleaser build --single-target --clean -f gocfl-cli/.goreleaser.yml
```

#### Create a release

```sh
goreleaser release --skip=publish --clean -f gocfl-cli/.goreleaser.yml
```
