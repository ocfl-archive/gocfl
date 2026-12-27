# OCFL Community Extension NNNN: Indexer

* **Extension Name:** NNNN-indexer
* **Authors:** Jürgen Enge (Basel)
* **Minimum OCFL Version:** 1.0
* **OCFL Community Extensions Version:** 1.0
* **Obsoletes:** n/a
* **Obsoleted by:** n/a

## Overview

This object extension integrates technical metadata extraction during the ingest process.
It uses an apps for different media types, that provides the required functionality. The technical 
metadata is stored as newline delimited JSON format. 

### Usage Scenario

In order to have a better overview of the content contained in an OCFL object structure, technical metadata is very 
helpful. It is an aid to reporting as well as to preservation management.

## Parameters

### Summary

* **Name:** `storageType`
    * **Description:** Location Type where the technical metadata is stored. Possible values are
        `area`, `path` or `extension`. 
      * **area:** within an `area` defined by [NNNN-content-subpath](NNNN-content-subpath.md)
        extension
      * **path:** directly within content folder
      * **extension:** within the extension subfolder  
    * **Type:** string
    * **Default:** 

* **Name:** `storageName`
    * **Description:** Location within the specified Type 
        * **area:** area name
        * **path:** subfolder within content folder
        * **extension:** subfolder within extension folder
    * **Type:** string
    * **Default:**

* **Name:** `compress`
    * **Description:** Compression type for JSONL file
        * **none:** no compression
        * **gzip:** [gzip compression](https://en.wikipedia.org/wiki/Gzip) 
        * **brotli:** [brotli compression](https://en.wikipedia.org/wiki/Brotli)
    * **Type:** string
    * **Default:**

* **Name:** `actions`
    * **Description:** actions to extract technical metadata. Capabilities depend on the indexer service.
        * **siegfried:** mimetype and pronom recognition using [Siegfried](https://www.itforarchivists.com/siegfried/) 
          library.
        * **ffprobe:** [ffmpeg](https://ffmpeg.org/) for audio/video metadata extraction
        * **identify:** [ImageMagick](https://imagemagick.org/) (default) or optional [`govips`](https://github.com/davidbyttow/govips) (`libvips`) for image metadata extraction (see [README.md](README.md#optional-govips-libvips-support))
        * **exif:** pure-Go EXIF metadata extraction for JPEG, TIFF, PNG, and WebP images (see [README.md](README.md#exif-action))
        * **tika:** [Tika](https://tika.apache.org/) for metadata extraction of office files, pdf etc.
        * **fulltext:** [Tika](https://tika.apache.org/) for fulltext extraction of pdf files
        * **yarax:** [YARA-X](https://virustotal.github.io/yara-x/) rule matching and metadata extraction (optional module import, CGO, `yarax` build tag and native library required; see [YARA-X action documentation](https://github.com/ocfl-archive/indexer/blob/v3.0.52/docs/actions/yarax.md))
        * **...**
    * **Type:** array of strings
    * **Default:**



## Caveat

Make sure, that there's an indexer service available to use this extension for ingest.
[gocfl](https://github.com/ocfl-archive/gocfl) comes with a build in service.

### Optional YARA-X Support

YARA-X is optional and is not required for the standard Windows or other non-YARA-X build. Keep `[Indexer.YaraX].enabled` false (the default) and do not import the optional module to run without YARA-X.

To enable scanning, both configuration layers must opt in: enable YARA-X and configure its rules in the indexer service configuration, and include `yarax` in this extension's `actions` list. For example, the indexer configuration can contain:

```toml
[Indexer.YaraX]
enabled = true
rulesfiles = ["/path/to/rules/*.yar"]
```

The extension's object configuration must include:

```json
{"actions": ["yarax"]}
```

The application must also import the optional provider:

```go
import _ "github.com/ocfl-archive/indexer/yarax/v3"
```

Then compile with CGO enabled and the `yarax` build tag:

```bash
CGO_ENABLED=1 go build -tags=yarax ...
```

The core Indexer `v3.0.52` release and the optional `yarax` module are separate Go modules. The `v3.0.52` core tag does not itself provide a version tag for the nested module; no `yarax/*` module release tag was found when this documentation was updated. Do not assume that `@v3.0.52` is a usable version for the optional module: use a published `yarax` module version when one is available, or use the module from a local workspace. The native `yara_x_capi` library and its `pkg-config` metadata must be installed and discoverable. Enabling YARA-X without a registered provider fails during extension initialization with the underlying error.

For supported rule formats, configuration fields, result structure and further setup details, see the [Indexer YARA-X action documentation](https://github.com/ocfl-archive/indexer/blob/v3.0.52/docs/actions/yarax.md).

## Procedure

Every entry within the [OCFL Object Manifest](https://ocfl.io/1.1/spec/#manifest) that is processed during object ingestion or update is represented by a JSON line in a file called `indexer_<version>.jsonl[.gz|.br]`. Since this file is immutable, every version of the OCFL object receives its own indexer file.

The following steps define how the extension processes content files and manages the resulting technical metadata:

1. **Configuration validation:**
   * All entries in `actions` are normalized to lowercase and validated against the list of supported actions. An unknown action MUST result in an error.
   * If `compress` is empty or omitted, it defaults to `none`. Otherwise, it is normalized to lowercase and MUST be one of `none`, `gzip`, or `brotli`; any other value MUST result in an error.

2. **Streaming and indexing during ingest/update:**
   * For each content file streamed into the current OCFL head version, the extension requires an initialized indexer service and executes the configured `actions` against the file content (either directly on the input stream or via a temporary local copy when file-based access is enabled).
   * If indexing produces a non-null result, a single newline-delimited JSON (JSONL) entry is constructed with the following fields:
     * `path`: the forward-slash-normalized OCFL manifest path of the content file (`<version>/content/...`).
     * `indexer`: the technical metadata object returned by the indexer service.
   * Each JSONL entry is appended to a version-scoped buffer keyed by the current OCFL head version identifier.

3. **Finalization and storage:**
   * After all content files of the version have been processed, if no entries were buffered for the current head version, no output file is written.
   * Otherwise, the buffered JSONL content is written according to the configured `compress` setting:
     * `none`: uncompressed (`indexer_<version>.jsonl`)
     * `gzip`: gzip-compressed (`indexer_<version>.jsonl.gz`)
     * `brotli`: brotli-compressed (`indexer_<version>.jsonl.br`)
   * The output file is placed according to `storageType` (evaluated case-insensitively on write) and `storageName`:
     * `area`: within the area path resolved via the `NNNN-content-subpath` extension for `storageName` (`<version>/content/<areaPath>/indexer_<version>.jsonl[.gz|.br]`), recorded in the version manifest.
     * `path`: within the `storageName` subfolder under the object's `content` area (`<version>/content/<storageName>/indexer_<version>.jsonl[.gz|.br]`), recorded in the version manifest.
     * `extension`: within the extension directory (`extensions/NNNN-indexer/<storageName>/indexer_<version>.jsonl[.gz|.br]`), outside the versioned content directory.
     * Any unsupported `storageType` MUST result in an error.

4. **Metadata retrieval:**
   * When reading metadata for an OCFL object, each finalized version (excluding versions still in creation) is inspected in order.
   * The JSONL payload for a version is obtained from the in-memory buffer if present, or read and decompressed from the corresponding `indexer_<version>.jsonl[.gz|.br]` file resolved via `storageType`, `storageName`, and `compress`.
   * Each JSON line is unmarshaled into `path` and `indexer`, and the `indexer` result is mapped to the content file's digest using the OCFL object manifest.
   * If obfuscation is applied to a result, its `metadata` and `errors` fields are cleared while leaving the remaining fields intact.

## Examples

JSON Entry for an Image
```json
{
  "Path": "v1/content/data/together.png",
  "Indexer": {
    "mimetype": "image/png",
    "mimetypes": [
      "image/png"
    ],
    "pronom": "fmt/12",
    "pronoms": [
      "fmt/12"
    ],
    "width": 1920,
    "height": 1080,
    "size": 645553,
    "metadata": {
      "identify": {
        "magick": {
          "version": "1.0",
          "image": {
            "name": "together.png",
            "permissions": 666,
            "format": "PNG",
            "formatDescription": "Portable Network Graphics",
            "mimeType": "image/png",
            "class": "DirectClass",
            "geometry": {
              "width": 1920,
              "height": 1080
            },
            "resolution": {
              "x": 37.79,
              "y": 37.79
            },
            "printSize": {
              "x": 50.8071,
              "y": 28.579
            },
            "units": "PixelsPerCentimeter",
            "type": "TrueColor",
            "baseType": "Undefined",
            "endianness": "Undefined",
            "colorspace": "sRGB",
            "depth": 8,
            "baseDepth": 8,
            "channelDepth": {
              "blue": 1,
              "green": 8,
              "red": 8
            },
            "pixels": 6220800,
            "imageStatistics": {
              "Overall": {
                "max": 255,
                "mean": 205.498,
                "median": 219,
                "standardDeviation": 69.5403,
                "kurtosis": 3.43043,
                "skewness": -2.16984,
                "entropy": 0.369045
              }
            },
            "channelStatistics": {
            [...]
```

### Result

