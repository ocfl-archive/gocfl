# Default Configurations, InitConfig, and Autoconfig

All **22 extension packages** in `gocfl-extensions` embed their default OCFL extension JSON templates under `data/defaults/` and implement `extension.DefaultConfigProvider` (`GetDefaultConfigs() (fs.FS, error)`).

Two extensions additionally implement runtime configuration probing and/or script extraction:

- `ext_NNNN_indexer` implements `extension.Autoconfigurable`
- `ext_NNNN_thumbnail` implements both `extension.InitializableConfig` and `extension.Autoconfigurable`

## Capability Overview

```mermaid
flowchart TB
    DCP["extension.DefaultConfigProvider\n(all 22 packages)"]
    AC["extension.Autoconfigurable"]
    IC["extension.InitializableConfig"]

    SR["Storage-root layouts (11)\n0002, 0003, 0004, 0006, 0007, 0010,\n0012, NNNN-direct-path, NNNN-pairtree,\nNNNN-uri-direct, 0011 (also object)"]
    DIG["Digest algorithms (2)\n0001 (both), 0009 (object)"]
    OBJ["Object extensions (7)\ncontent-subpath, filesystem, metafile,\nmets, migration, ro-crate, timestamp"]
    IDX["ext_NNNN_indexer (object)"]
    THUMB["ext_NNNN_thumbnail (object)"]

    SR --> DCP
    DIG --> DCP
    OBJ --> DCP
    IDX --> DCP
    IDX --> AC
    THUMB --> DCP
    THUMB --> AC
    THUMB --> IC
```

## Runtime Probing & Script Extraction

### `ext_NNNN_indexer` — `Autoconfig`

```mermaid
flowchart TD
    START["(*Indexer).Autoconfig(logger)\n→ autoconfigWithNotices(conf, logger)"]
    SF{"Siegfried.SignatureFile\nempty?"}
    SF_FOUND["Use ~/siegfried/default.sig"]
    SF_FALL["Set 'internal'\nAdd NoticeInfo (siegfried)"]
    FF{"FFMPEG.Enabled?"}
    FF_CHK["detectprg.CheckProgram(ffprobe)"]
    FF_OFF["Disable FFMPEG\nAdd NoticeWarning (ffmpeg)"]
    IM{"ImageMagick.Enabled?"}
    IM_CHK["Check convert & identify"]
    IM_OFF["Disable ImageMagick\nAdd NoticeWarning (imagemagick)"]
    TK{"Tika.Enabled?"}
    TK_DEF["Default AddressMeta:\nhttp://localhost:9998/meta"]
    TK_PUT["HTTP PUT 10x10 PNG (3s timeout)\nExpect HTTP 200, JSON Width=10, Height=10"]
    TK_OFF["Disable Tika\nAdd NoticeWarning (tika + reason)"]
    OUT["Return *AutoconfigResult\n(Values + Notices, optimize=false)"]

    START --> SF
    SF -- "yes & file exists" --> SF_FOUND --> FF
    SF -- "yes & missing" --> SF_FALL --> FF
    SF -- "no" --> FF

    FF -- "yes" --> FF_CHK
    FF_CHK -- "missing" --> FF_OFF --> IM
    FF_CHK -- "found" --> IM
    FF -- "no" --> IM

    IM -- "yes" --> IM_CHK
    IM_CHK -- "missing" --> IM_OFF --> TK
    IM_CHK -- "found" --> TK
    IM -- "no" --> TK

    TK -- "yes" --> TK_DEF --> TK_PUT
    TK_PUT -- "error / bad status / bad JSON" --> TK_OFF --> OUT
    TK_PUT -- "valid" --> OUT
    TK -- "no" --> OUT
```

> **Note:** `(*Indexer).Autoconfig` only probes components whose `Enabled` flag is `true` on the initialized `ironmaiden.Config`. A freshly constructed default instance (`&ironmaiden.Config{}`) has `FFMPEG.Enabled`, `ImageMagick.Enabled`, and `Tika.Enabled` set to `false`; callers such as `gocfl-cli` initialize it with `ext_NNNN_indexer.Init(conf.Indexer, false, log)` before calling `Autoconfig`.

### `ext_NNNN_thumbnail` — `InitConfig` vs. `Autoconfig`

```mermaid
flowchart TD
    MODE{"Called via"}
    INIT["InitConfig(scriptFolder, logger)"]
    AUTO["Autoconfig(logger)"]

    DETECT["DetectPrg(logger)\nDecode embedded data/thumbnail.toml"]
    EXTRACT["Read embedded scripts from\nthumbnaildata.ThumbnailFS ('scripts')"]
    MKDIR["os.MkdirAll(scriptFolder, 0755)"]
    FILTER{"SWAvailable for script?"}
    WRITE["SWDoReplace placeholders\nWrite script (0755) to scriptFolder"]
    SKIP["Skip script\nAdd NoticeInfo/NoticeWarning"]
    REWRITE["formatScriptCommand():\nWindows: powershell -File #quot;#lt;path#gt;#quot; ...\nUnix: bash -c '#lt;path#gt; ...'"]

    FN{"For each function:\nSWAvailable?"}
    DEL["Delete function\nAdd NoticeWarning (function.<key>)"]
    KEEP["Add command, id, title,\npronoms, mime, timeout to Values"]
    OUT["Return *AutoconfigResult"]

    MODE -- "gocfl initconfig --scripts" --> INIT --> DETECT --> EXTRACT --> MKDIR --> FILTER
    FILTER -- "yes" --> WRITE --> REWRITE --> FN
    FILTER -- "no" --> SKIP --> FN

    MODE -- "--scripts=false / startup" --> AUTO --> FN
    FN -- "no" --> DEL --> OUT
    FN -- "yes" --> KEEP --> OUT
```

> **Platform quoting fix:** On Unix, `formatScriptCommand` quotes the extracted `scriptPath` inside `scriptFolder` (not the original template `fn.Command`) when building `bash -c ...`.

## Reference of Embedded `data/defaults/` Templates

Every package stores its files under `pkg/extension/ext_<name>/data/defaults/<scope>/<extensionName>/config.json`.

### Storage-Root Layout Extensions

| Package | Extension Name | Scope | Default Key Values | Notes |
| --- | --- | --- | --- | --- |
| `ext_0002_flat_direct_storage_layout` | `0002-flat-direct-storage-layout` | `storageroot` | `extensionName` only | Direct flat mapping of object IDs. |
| `ext_0003_hash_and_id_n_tuple_storage_layout` | `0003-hash-and-id-n-tuple-storage-layout` | `storageroot` | `digestAlgorithm: "sha256"`, `tupleSize: 3`, `numberOfTuples: 3` | Hash prefix tuples followed by object ID. |
| `ext_0004_hashed_n_tuple_storage_layout` | `0004-hashed-n-tuple-storage-layout` | `storageroot` | `digestAlgorithm: "sha256"`, `tupleSize: 3`, `numberOfTuples: 3`, `shortObjectRoot: false` | Pure hashed n-tuple layout. |
| `ext_0006_flat_omit_prefix_storage_layout` | `0006-flat-omit-prefix-storage-layout` | `storageroot` | `delimiter: ":"` | Strips prefix up to `:` for flat directory names. |
| `ext_0007_n_tuple_omit_prefix_storage_layout` | `0007-n-tuple-omit-prefix-storage-layout` | `storageroot` | `delimiter: ":"`, `tupleSize: 3`, `numberOfTuples: 3`, `zeroPadding: "left"`, `reverseObjectRoot: false` | Splits prefix-omitted ID into n-tuples with left zero-padding. |
| `ext_0010_differential_n_tuple_omit_prefix_storage_layout` | `0010-differential-n-tuple-omit-prefix-storage-layout` | `storageroot` | `delimiter: ":"`, `tupleSegmentSizes: [2, 3, 2, 4]`, `fullIdentifierAsObjectRoot: false` | Example segment sizes from the specification; adjust to match your ID length. |
| `ext_0011_direct_clean_path_layout` | `0011-direct-clean-path-layout` | `storageroot` | `maxPathnameLen: 32000`, `maxPathSegmentLen: 127`, `replacementString: "_"`, `whitespaceReplacementString: " "`, `utfEncode: false` | Also inherited by legacy alias `NNNN-direct-clean-path-layout`. |
| `ext_0011_direct_clean_path_layout` | `0011-direct-clean-path-layout` | `object` | `maxPathnameLen: 32000`, `maxPathSegmentLen: 127`, `replacementString: "_"`, `whitespaceReplacementString: " "`, `utfEncode: true` | Note that `utfEncode` defaults to `true` for object paths and `false` for storage-root paths. |
| `ext_0012_hash_and_no_prefix_id_n_tuple_storage_layout` | `0012-hash-and-no-prefix-id-n-tuple-storage-layout` | `storageroot` | `digestAlgorithm: "sha256"`, `tupleSize: 3`, `numberOfTuples: 3`, `delimiters: []` | Hash tuples plus prefix-stripped object ID. |
| `ext_NNNN_direct_path_layout` | `NNNN-direct-path-layout` | `storageroot` | `extensionName` only | Simple direct path mapping. |
| `ext_NNNN_pairtree_storage_layout` | `NNNN-pairtree-storage-layout` | `storageroot` | `uriBase: ""`, `storeDir: ""`, `shortyLength: 2`, `digestAlgorithm: "sha512"` | Pairtree layout using 2-character shorties. |
| `ext_NNNN_uri_direct_storage_layout` | `NNNN-uri-direct-storage-layout` | `storageroot` | `suffix: "/__object__"` | Direct URI mapping with `/__object__` suffix. |

### Digest Algorithm Extensions

| Package | Extension Name | Scope | Default Key Values | Notes |
| --- | --- | --- | --- | --- |
| `ext_0001_digest_algorithms` | `0001-digest-algorithms` | `storageroot`, `object` | `extensionName` only | Enables additional OCFL fixity digest algorithms. |
| `ext_0009_digest_algorithms` | `0009-digest-algorithms` | `object` | `extensionName` only | Enables extended digest algorithms on OCFL objects. |

### Object Feature & Metadata Extensions

| Package | Extension Name | Scope | Default Key Values | Notes |
| --- | --- | --- | --- | --- |
| `ext_NNNN_content_subpath` | `NNNN-content-subpath` | `object` | `subPath`: `content` → `data`, `metadata` → `meta`, `index` → `index` | Separates payload, semantic metadata, and technical metadata under object content. |
| `ext_NNNN_filesystem` | `NNNN-filesystem` | `object` | `folders: ""`, `storageType: "extension"`, `storageName: "metadata"`, `compress: "gzip"` | Captures filesystem metadata in gzip-compressed extension storage. |
| `ext_NNNN_indexer` | `NNNN-indexer` | `object` | `storageType: "extension"`, `storageName: "metadata"`, `actions: ["siegfried", "xml", "json", "checksum"]`, `compress: "gzip"` | Also implements `Autoconfigurable` for host tool/service probing. |
| `ext_NNNN_metafile` | `NNNN-metafile` | `object` | `storageType: "extension"`, `storageName: ""`, `name: "info.json"`, `schema: "gocfl-info-1.0.json"`, `schemaUrl: "https://raw.githubusercontent.com/ocfl-archive/gocfl/main/gocfl-info-1.0.json"` | Also embeds `gocfl-info-1.0.json` (JSON Schema Draft 2020-12) alongside `config.json`. |
| `ext_NNNN_mets` | `NNNN-mets` | `object` | `storageType: "area"`, `storageName: "metadata"`, `primaryDescriptiveMetadata: "info:metadata:info.json"`, `metsFile: "mets.xml"`, `premisFile: "premis.xml"` | Writes METS/PREMIS files into the `metadata` area. |
| `ext_NNNN_migration` | `NNNN-migration` | `object` | `storageType: "extension"`, `storageName: "metadata"`, `compress: "gzip"` | Stores migration metadata compressed with gzip. |
| `ext_NNNN_ro_crate` | `NNNN-ro-crate` | `object` | `storageType: "extension"`, `storageName: ""`, `metaFileName: "info.json"` | Generates RO-Crate metadata from `info.json`. |
| `ext_NNNN_thumbnail` | `NNNN-thumbnail` | `object` | `storageType: "extension"`, `storageName: "metadata"`, `compress: "gzip"`, `width: 256`, `height: 256`, `singleDirectory: false` | Also implements `InitializableConfig` and `Autoconfigurable`. |
| `ext_NNNN_timestamp` | `NNNN-timestamp` | `object` | `Authority: {}`, `CertChain: false` | `Authority` is intentionally empty to avoid unintended external HTTP requests with defaults. |

---
- [Back to Extensions Overview](README.md)
