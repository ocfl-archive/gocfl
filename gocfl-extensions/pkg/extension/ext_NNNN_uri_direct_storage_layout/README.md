# NNNN: URI Direct Storage Layout

This repository provides an implementation of the OCFL Community Extension **`NNNN-uri-direct-storage-layout`** for the [`gocfl`](https://github.com/ocfl-archive/gocfl) library.

The extension defines a transparent storage layout for OCFL storage roots where object identifiers are URIs or IRIs. Identifier components are mapped directly to directory hierarchies under the storage root, making the directory structure directly reflect the object identifiers while preventing forbidden OCFL object nesting.

Full specification details are available in [NNNN-uri-direct-storage-layout.md](NNNN-uri-direct-storage-layout.md).

---

## Table of Contents

- [Overview & Key Concepts](#overview--key-concepts)
- [How It Works](#how-it-works)
  - [Architecture & Storage Hierarchy](#architecture--storage-hierarchy)
  - [Mapping Flowchart](#mapping-flowchart)
- [Configuration](#configuration)
  - [Parameters](#parameters)
  - [Configuration Files](#configuration-files)
- [Mapping Procedure](#mapping-procedure)
- [Validation & Error Rules](#validation--error-rules)
- [Examples](#examples)
  - [Example 1: Default Suffix (`/__object__`)](#example-1-default-suffix-__object__)
  - [Example 2: Custom Suffix (`.object`)](#example-2-custom-suffix-object)
- [Usage in Go](#usage-in-go)
  - [Activation](#activation)
  - [Programmatic Usage](#programmatic-usage)
- [Limitations & Considerations](#limitations--considerations)

---

## Overview & Key Concepts

OCFL objects in a repository need a deterministic mapping from their unique identifier to a directory path under the storage root. When identifiers are URIs (such as `https://example.org/collections/item-1` or `arcp://name,repo/dataset/42`), mapping them directly creates an intuitive, browsable hierarchy.

### Preventing Object Nesting (OCFL E001 / E085)

In OCFL, an object root directory must not be located within the directory hierarchy of another object root. If identifiers share prefixes (e.g. `https://example.org/a` and `https://example.org/a/b`), simple direct mapping would place `a/b` inside `a`.

To solve this, `NNNN-uri-direct-storage-layout` appends a **`suffix`** (by default `/__object__`):
- `https://example.org/a` maps to `https_example.org/a/__object__`
- `https://example.org/a/b` maps to `https_example.org/a/b/__object__`

Because the object marker `__object__` sits at the leaf level, `a` becomes a plain parent directory rather than an object root, allowing both objects to coexist safely.

---

## How It Works

### Mapping Flowchart

```mermaid
flowchart TD
    Start(["Input: Identifier (id)"]) --> V_Unicode{"Valid UTF-8 & NFC?<br/>No lone surrogates?"}
    V_Unicode -- No --> Err(["Return Error (E2/E12)"])
    V_Unicode -- Yes --> V_Chars{"No disallowed chars?<br/>No query '?' or frag '#'?"}

    V_Chars -- Disallowed --> Err
    V_Chars -- Valid --> V_Percent{"Percent escapes valid?<br/>Uppercase hex & reserved only?"}

    V_Percent -- Invalid --> Err
    V_Percent -- Valid --> Split["Split Scheme, Authority (Host), Path<br/>(RFC 3986 Appendix B)"]

    Split --> V_Scheme{"Scheme valid ASCII?<br/>Authority has no userinfo/port/IP?"}
    V_Scheme -- No --> Err
    V_Scheme -- Yes --> LowerScheme["Lowercase Scheme (ASCII)"]

    LowerScheme --> CheckHost{"Scheme in http, https,<br/>ws, wss, ftp?"}
    CheckHost -- Yes --> LowerHost["Lowercase Host"]
    CheckHost -- No --> CheckArcp{"Scheme == 'arcp'?"}
    LowerHost --> CheckArcp

    CheckArcp -- Yes --> HandleArcp["Format ARCP prefix:<br/>name_, uuid_, ni_&lt;alg&gt;/&lt;hash&gt;"]
    CheckArcp -- No --> BuildPrefix["Form Prefix:<br/>Host present ? scheme_host : scheme"]
    HandleArcp --> BuildPrefix

    BuildPrefix --> CleanPath["Trim leading '/' and single trailing '/'"]
    CleanPath --> V_Empty{"Host empty AND path empty?"}
    V_Empty -- Yes --> Err
    V_Empty -- No --> ConcatPath["Combine Prefix + Path + Suffix"]

    ConcatPath --> V_Segments{"Segments valid?<br/>No '.' or '..', &lt;= 255 bytes,<br/>Root not 'extensions' / 'ocfl_*',<br/>Parent dir does not end in suffix?"}
    V_Segments -- Invalid --> Err
    V_Segments -- Valid --> Output(["Return Object Root Path"])
```

---

## Configuration

### Parameters

| Name | Type | Default | Description | Constraints |
| :--- | :--- | :--- | :--- | :--- |
| `suffix` | `string` | `"/__object__"` | Appended to the mapped path to mark the object root. | Must be either `/` followed by a name (adds a subdirectory) or a name alone (appends extension). Name must use only `[A-Za-z0-9._-]`, must not end with `.`, and after a leading `/` must not start with `.`. |

### Configuration Files

#### `ocfl_layout.json` (in storage root)
```json
{
   "extension": "NNNN-uri-direct-storage-layout",
   "description": "URI direct storage layout"
}
```

#### `extensions/NNNN-uri-direct-storage-layout/config.json`
```json
{
   "extensionName": "NNNN-uri-direct-storage-layout",
   "suffix": "/__object__"
}
```

---

## Mapping Procedure

When mapping an OCFL object URI identifier to a storage root relative path, the following steps are executed:

1. **Split URI:** Split into scheme, authority (host), and path according to RFC 3986 Appendix B.
2. **Scheme Lowercasing:** Convert the scheme to lowercase ASCII.
3. **Host Normalization:** For `http`, `https`, `ws`, `wss`, and `ftp`, convert the host to lowercase ASCII (including percent escapes). Other hosts preserve their case.
4. **ARCP Processing:** For the `arcp` scheme:
   - `name,` $\rightarrow$ `name_`
   - `uuid,` $\rightarrow$ `uuid_`
   - `ni,` $\rightarrow$ replace the first `;` (after algorithm) with `/` (`ni_sha-256/...`)
5. **Form Root Prefix:** If host is non-empty, use `<scheme>_<host>`; otherwise, use `<scheme>`.
6. **Path Trimming:** Strip leading `/` and at most one trailing `/`.
7. **Append Suffix:** Append the configured `suffix` to yield the final relative object root path.
8. **Validation:** Check against all 14 error rules.

---

## Validation & Error Rules

An identifier is rejected with an error if it meets any of the following criteria:

| Error # | Condition / Rule | Example Invalid Identifier |
| :---: | :--- | :--- |
| **1** | Identifier does not start with `<scheme>:` (RFC 3986 §3.1). | `a/b/c` |
| **2** | Contains disallowed URI characters (spaces, `"`, `<`, `>`, `\`, `^`, `` ` ``, `{`, `\|`, `}`, controls `U+0000..U+001F`, `U+007F`, or `[` / `]` outside host), or invalid UTF-8/lone surrogates. | `C:\data\x`, `https://example.org/a\xed\xa0\x80` |
| **3** | Contains `%` not followed by two hex digits. | `https://example.org/a%2` |
| **4** | Contains lowercase percent hex (`%2f`) or encodes unreserved characters (`%41` for `A`, `%2E` for `.`). | `https://example.org/a%2fb`, `https://example.org/a%41` |
| **5** | Contains a query (`?`) or fragment (`#`), even if empty. | `https://example.org/a?v=1`, `https://example.org/a#top` |
| **6** | Authority contains userinfo (`@`), port (`:`), or IP-literal (`[...]`). | `https://user@example.org/a`, `https://example.org:8080/a` |
| **7** | Path contains an empty segment (e.g. `//`). | `https://example.org/a//b`, `https://example.org//a` |
| **8** | Any path segment in the resulting root is `.` or `..`. | `https://example.org/a/../b` |
| **9** | Scheme is `arcp` with empty `name,` / `uuid,` or invalid `ni,` algorithm/value. | `arcp://name,/a`, `arcp://ni,sha-256;/a` |
| **10** | Has no host and path is empty after trimming. | `urn:`, `arcp://`, `file:///` |
| **11** | First segment of object root path is `extensions` or starts with `ocfl_` (case-insensitive). | `ocfl://layout.json`, `extensions://item1` |
| **12** | Identifier is not in Unicode Normalization Form C (NFC). | `https://example.org/café` (NFD `e` + `\u0301`) |
| **13** | Any segment of the object root path exceeds 255 bytes in UTF-8. | Segment with 256+ bytes |
| **14** | A parent directory above the object root ends with the suffix. | `https://example.org/a/__object__/b` |

---

## Examples

### Example 1: Default Suffix (`/__object__`)

| Object ID | Mapped Storage Root Path |
| :--- | :--- |
| `arcp://name,corpus-a` | `arcp_name_corpus-a/__object__` |
| `arcp://name,corpus-a/item-1` | `arcp_name_corpus-a/item-1/__object__` |
| `arcp://name,smith,jones/letters` | `arcp_name_smith,jones/letters/__object__` |
| `arcp://ni,sha-256;f4OxZX_x_FO5LcGBSKHWXfwtSx-j1ncoSt3SABJtkGk/` | `arcp_ni_sha-256/f4OxZX_x_FO5LcGBSKHWXfwtSx-j1ncoSt3SABJtkGk/__object__` |
| `HTTPS://Example.COM/a/B.c` | `https_example.com/a/B.c/__object__` |
| `https://doi.org/10.3897/rio.8.e93937` | `https_doi.org/10.3897/rio.8.e93937/__object__` |
| `https://bücher.example/a` | `https_bücher.example/a/__object__` |
| `file:///data/a/b` | `file/data/a/b/__object__` |
| `urn:isbn:9780141036144` | `urn/isbn:9780141036144/__object__` |

### Example 2: Custom Suffix (`.object`)

Configured with `{"suffix": ".object"}`:

| Object ID | Mapped Storage Root Path |
| :--- | :--- |
| `https://example.org/a` | `https_example.org/a.object` |
| `https://example.org/a/b` | `https_example.org/a/b.object` |
| `https://example.org/a/b/c` | `https_example.org/a/b/c.object` |

---

## Usage in Go

### Activation

Import the package for its side effects to register the storage layout with `gocfl`:

```go
import _ "github.com/ocfl-archive/gocfl-extensions/pkg/extension/ext_NNNN_uri_direct_storage_layout"
```

### Programmatic Usage

```go
package main

import (
    "fmt"
    "log"

    ext "github.com/ocfl-archive/gocfl-extensions/pkg/extension/ext_NNNN_uri_direct_storage_layout"
)

func main() {
    layout, err := ext.NewStorageLayoutURIDirect()
    if err != nil {
        log.Fatalf("failed to create layout: %v", err)
    }

    uriID := "https://example.org/collections/item-1"
    path, err := layout.BuildStorageRootPath(nil, uriID)
    if err != nil {
        log.Fatalf("mapping failed: %v", err)
    }

    fmt.Printf("URI:  %s\nPath: %s\n", uriID, path)
    // Output:
    // URI:  https://example.org/collections/item-1
    // Path: https_example.com/collections/item-1/__object__
}
```

---

## Limitations & Considerations

- **Cross-Platform Filesystem Restrictions:** Characters like `:` or `*` are valid in URIs (e.g. `urn:isbn:...`), but are not permitted in filenames on Windows. Repositories targeting Windows or FAT/NTFS filesystems should be aware of this limitation.
- **Case-Insensitive Filesystems:** On macOS (APFS default) and Windows (NTFS), identifiers differing only in case (e.g. `item1` vs `Item1`) may collide if mapped to the same folder.
- **Path Length Limits:** Operating system path limits (such as `MAX_PATH` 260 characters on older Windows APIs) may apply to deep URI paths combined with the storage root location.
- **Performance:** In repositories with very large numbers of objects sharing a single shallow path prefix, directory size could impact filesystem performance.
