# OCFL Community Extension NNNN: URI Direct Storage Layout

* **Extension Name:** `NNNN-uri-direct-storage-layout`
* **Authors:** Alvin Sebastian, Peter Sefton, John Ferlito
* **Minimum OCFL Version:** 1.0
* **OCFL Community Extensions Version:** 1.0
* **Related to:** n/a

## Overview

This storage root extension describes a transparent OCFL storage layout for objects whose identifiers are URIs. The parts of each identifier are mapped directly to a multi-level directory path under the OCFL storage root, so the storage hierarchy reads like the identifiers.

Every OCFL object identifier MUST be a URI: it starts with a scheme and `:`, as defined in [RFC 3986 §3.1](https://www.rfc-editor.org/rfc/rfc3986#section-3.1).

Each object root path ends with the `suffix` parameter, `/__object__` by default, which marks the object root (see [Details](#details)).

### Details

Marking the object root lets one identifier be the start of another (`https://example.org/a` and `https://example.org/a/b`) without one OCFL object being inside another, which OCFL forbids ([E001](https://ocfl.io/1.0/spec/#E001), [E085](https://ocfl.io/1.0/spec/#E085)). For the same reason, an identifier is an error if a directory above its object root ends with the suffix (see [Errors](#errors)): `https://example.org/a/__object__/b` would put an object inside the object root of `https://example.org/a`. The suffix can't be empty, since nesting then couldn't be ruled out from the identifier alone. The default uses double underscores because they rarely appear in real identifiers.

## Parameters

### Summary

* **Name:** `suffix`
* **Description:** Appended, as written, to the path mapped from the identifier to give the object root path. With a leading `/` it adds a directory (`/__object__`: `a/b/__object__`); without one it extends the last directory name (`.object`: `a/b.object`).
* **Type:** string
* **Constraints:** MUST be either `/` followed by a name, or a name alone. The name MUST NOT be empty, MUST use only `A`–`Z`, `a`–`z`, `0`–`9`, `.`, `_` and `-`, and MUST NOT end with `.`. After a leading `/`, the name MUST NOT start with `.`. A layout configuration whose `suffix` breaks these constraints is invalid.
* **Default:** `/__object__`

## Procedure

The following steps map an OCFL object identifier to an OCFL object root path. Only these steps apply. An implementation MUST NOT change the identifier in any other way, such as percent-encoding or decoding it, converting its host with IDNA, or removing dot segments, as URI and URL parsers often do. A segment is a part of a path between `/` characters; a leading `/` doesn't start an empty segment.

1. Split the identifier into its scheme, authority and path with the regular expression in [RFC 3986 Appendix B](https://www.rfc-editor.org/rfc/rfc3986#appendix-B). The authority is the host ([RFC 3986 §3.2.2](https://www.rfc-editor.org/rfc/rfc3986#section-3.2.2)); an identifier with userinfo, a port, a query or a fragment is an error.
2. Lower-case the scheme. Here and below, lower-casing changes only the ASCII letters `A`–`Z`. Every scheme is mapped the same way; `file` is not treated specially.
3. If the scheme is `http`, `https`, `ws`, `wss` or `ftp`, lower-case the host, including the hex digits of any percent escape in it. Every other host is kept as written.
4. If the scheme is `arcp` and the host starts with one of the prefixes `name,`, `uuid,` or `ni,` defined by the [Archive and Package (arcp) URI scheme](https://datatracker.ietf.org/doc/draft-soilandreyes-arcp/) (matched ASCII case-insensitively; the host keeps its case):
   * Replace the `,` that ends the prefix with `_`. Any later `,` is part of the value and is kept.
   * If the prefix is `ni,`, replace the first `;`, which ends the hash algorithm, with `/`.
   Every other `,` and `;` is kept, as is every host of another scheme.
5. If there is a host and it isn't empty, start the object root path with the scheme, `_` and the host. Otherwise, start it with the scheme alone.
6. Remove the leading `/` and one trailing `/` from the path, if present. If anything is left, append `/` and the rest of the path, as written.
7. Append the suffix, as written, to give the object root path.
8. If the identifier or its object root path matches any rule in [Errors](#errors), the identifier is an error: it has no object root path, and the object MUST NOT be stored.

## Errors

An identifier is an error if:

1. It doesn't start with a scheme and `:` ([RFC 3986 §3.1](https://www.rfc-editor.org/rfc/rfc3986#section-3.1): a letter, then letters, digits, `+`, `-` or `.`), so it isn't a URI.
2. It contains a character that RFC 3986 doesn't allow in a URI: space, `"`, `<`, `>`, `\`, `^`, `` ` ``, `{`, `|`, `}`, a control character (U+0000–U+001F or U+007F), or `[` or `]` outside the host, or it isn't valid Unicode (for example, it contains a lone surrogate). Every other non-ASCII character is allowed, so the identifier may be an IRI ([RFC 3987](https://www.rfc-editor.org/rfc/rfc3987)).
3. It contains a `%` that isn't followed by two hexadecimal digits.
4. It contains a percent escape with lower-case hexadecimal digits (`%2f`) or one that encodes an unreserved character (`%41` for `A`, `%2E` for `.`). [RFC 3986 §2.1](https://www.rfc-editor.org/rfc/rfc3986#section-2.1) and [§2.3](https://www.rfc-editor.org/rfc/rfc3986#section-2.3) make these equivalent to other forms, so each URI has only one form here.
5. It has a query or a fragment, even an empty one: it contains `?` or `#`.
6. Its authority has userinfo (`@`), a port (`:`, even with no number) or an IP-literal host (`[…]`).
7. Its path has an empty segment, other than the one a single trailing `/` leaves (`https://example.org/a//b`, `https://example.org//a`).
8. A segment of its object root path is `.` or `..` (`https://example.org/a/../b`, `arcp://ni,sha-256;..`).
9. Its scheme is `arcp` and its host (prefix matched ASCII case-insensitively) is `name,` or `uuid,` with nothing after it, or starts with `ni,` without a non-empty hash algorithm, `;` and a non-empty hash value.
10. It has no host, or an empty one, and nothing is left of its path after step 6 of the Procedure (`urn:`, `arcp://`, `file:///`).
11. The first segment of its object root path is `extensions` or starts with `ocfl_`, compared ASCII case-insensitively. OCFL reserves these names in the storage root.
12. It isn't in Unicode Normalization Form C (NFC), as [RFC 3987 §5.3.2.2](https://www.rfc-editor.org/rfc/rfc3987#section-5.3.2.2) recommends for IRIs.
13. A segment of its object root path is longer than 255 bytes in UTF-8.
14. The path of a directory above its object root ends with the suffix, compared ASCII case-insensitively (`https://example.org/a/__object__/b`, `https://example.org/a/__OBJECT__`). That directory could be another identifier's object root.

## Limitations

* Different identifiers can share an object root path:
  * a trailing `/`: `https://example.org/a/` and `https://example.org/a`;
  * an empty authority: `file:///data/x`, `file:/data/x` and `file:data/x` all map to `file/data/x/__object__`;
  * an arcp prefix written with `_`: `arcp://name,x` and `arcp://name_x` both map to `arcp_name_x/__object__`, and `arcp://ni,sha-256;abc` and `arcp://ni_sha-256/abc` both map to `arcp_ni_sha-256/abc/__object__`;
  * on a case-insensitive file system, such as the defaults on macOS and Windows, identifiers that differ only in case: `https://example.org/Item1` and `https://example.org/item1`, or `arcp://name,AuTS` and `arcp://name,auts`.

  This extension doesn't require an implementation to detect a shared object root; one that doesn't will write the second object into the first object's root. An implementation MAY compare the `id` in the existing object's inventory and refuse the second identifier. Whoever mints identifiers SHOULD avoid these cases.
* Identifiers that name the same resource can still be different objects: `https://bücher.example/a` and `https://xn--bcher-kva.example/a` are not converted with IDNA, so they map to different object roots.
* OCFL allows other files at the top of the storage root ([OCFL §4.1](https://ocfl.io/1.0/spec/#root-structure)). Such a file blocks identifiers whose object root path starts with its name: a file `notes.md` blocks `notes.md:x`. Implementations MAY refuse these identifiers.
* Some identifiers can't be stored on Windows, whose file names can't contain `:` or `*` (both allowed in identifiers: `urn:isbn:9780141036144` maps to `urn/isbn:9780141036144/__object__`), end in `.`, or be device names such as `CON` and `NUL`.
* The full path of an object root includes the storage root's own path, so this extension can't check it against a file system's path length limit (for example, 260 characters by default on Windows).
* Performance may degrade as a repository grows if many objects are put under a single directory.

## Examples

### Example 1: default configuration

This example shows the storage hierarchy with the default `suffix`. The [Archive and Package (arcp) URI scheme](https://datatracker.ietf.org/doc/draft-soilandreyes-arcp/) is used in most rows: it lets an archive mint URIs locally.

#### Parameters

It is not necessary to specify any parameters to use the default configuration. However, if you were to do so, it would look like the following:

```json
{
  "extensionName": "NNNN-uri-direct-storage-layout",
  "suffix": "/__object__"
}
```

#### Mappings

| Object ID | Object Root Path | Notes |
| --- | --- | --- |
| `arcp://name,corpus-a` | `arcp_name_corpus-a/__object__` | A host alone is enough. |
| `arcp://name,corpus-a/item-1` | `arcp_name_corpus-a/item-1/__object__` | Starts with the identifier above; the suffix keeps the two objects apart. |
| `arcp://name,doi10.25910%2Fjkwy-wk76/InteractiveDiscourse/6375` | `arcp_name_doi10.25910%2Fjkwy-wk76/InteractiveDiscourse/6375/__object__` | Percent escapes are kept as written. |
| `arcp://name,smith,jones/letters` | `arcp_name_smith,jones/letters/__object__` | Only the `,` after the arcp prefix becomes `_`. |
| `arcp://name,corpus;v2/item` | `arcp_name_corpus;v2/item/__object__` | `;` is kept outside `ni,` hosts. |
| `arcp://ni,sha-256;f4OxZX_x_FO5LcGBSKHWXfwtSx-j1ncoSt3SABJtkGk/` | `arcp_ni_sha-256/f4OxZX_x_FO5LcGBSKHWXfwtSx-j1ncoSt3SABJtkGk/__object__` | In a `ni,` host the `;` after the algorithm becomes `/`; a trailing `/` is dropped. |
| `ARCP://name,AuTS/Item` | `arcp_name_AuTS/Item/__object__` | Scheme lower-cased; arcp host and path kept as written. |
| `HTTPS://Example.COM/a/B.c` | `https_example.com/a/B.c/__object__` | DNS host lower-cased; path kept as written. |
| `https://doi.org/10.3897/rio.8.e93937` | `https_doi.org/10.3897/rio.8.e93937/__object__` | |
| `https://bücher.example/a` | `https_bücher.example/a/__object__` | No IDNA: Unicode hosts are kept. |
| `file:///data/a/b` | `file/data/a/b/__object__` | Empty host: `/`. `file` is not special. |
| `file://temp/a/b` | `file_temp/a/b/__object__` | |
| `urn:isbn:9780141036144` | `urn/isbn:9780141036144/__object__` | No host. `:` is not allowed on Windows (see Limitations). |

#### Storage Hierarchy

```
[storage_root]/
├── 0=ocfl_1.0
├── ocfl_layout.json
├── extensions/
│   └── NNNN-uri-direct-storage-layout/
│       └── config.json
├── arcp_name_corpus-a/
│   ├── __object__/
│   │   ├── 0=ocfl_object_1.0
│   │   ├── inventory.json
│   │   ├── inventory.json.sha512
│   │   └── v1 [...]
│   └── item-1/
│       └── __object__/
│           ├── 0=ocfl_object_1.0
│           ├── inventory.json
│           ├── inventory.json.sha512
│           └── v1 [...]
├── https_example.com/
│   └── a/
│       └── B.c/
│           └── __object__/
│               ├── 0=ocfl_object_1.0
│               ├── inventory.json
│               ├── inventory.json.sha512
│               └── v1 [...]
└── [...]
```

### Example 2: custom suffix

This example uses a `suffix` without a leading `/`, so it is appended to the last directory name.

#### Parameters

```json
{
  "extensionName": "NNNN-uri-direct-storage-layout",
  "suffix": ".object"
}
```

#### Mappings

| Object ID | Object Root Path | Notes |
| --- | --- | --- |
| `https://example.org/a` | `https_example.org/a.object` | |
| `https://example.org/a/b` | `https_example.org/a/b.object` | Sits beside `a.object`, not inside it. |
| `https://example.org/a/b/c` | `https_example.org/a/b/c.object` | |
| `https://example.org/a/b.object/c` | error | A directory above the object root ends with the suffix. |

#### Storage Hierarchy

```
[storage_root]/
├── 0=ocfl_1.0
├── ocfl_layout.json
├── extensions/
│   └── NNNN-uri-direct-storage-layout/
│       └── config.json
└── https_example.org/
    ├── a.object/
    │   ├── 0=ocfl_object_1.0
    │   ├── inventory.json
    │   ├── inventory.json.sha512
    │   └── v1 [...]
    └── a/
        ├── b.object/
        │   ├── 0=ocfl_object_1.0
        │   ├── inventory.json
        │   ├── inventory.json.sha512
        │   └── v1 [...]
        └── b/
            └── c.object/
                ├── 0=ocfl_object_1.0
                ├── inventory.json
                ├── inventory.json.sha512
                └── v1 [...]
```

### Example 3: identifiers that are errors

With the default configuration, each of these identifiers is an error, and no object root is produced.

| Object ID | Why it is an error |
| --- | --- |
| `a/b/c` | Not a URI: no scheme. |
| `C:\data\x` | A character a URI does not allow (`\`). |
| `https://example.org/a` + U+D800 | Not valid Unicode: a lone surrogate. |
| `https://example.org/a%2` | `%` not followed by two hex digits. |
| `https://example.org/a%2fb` | Percent escape with lower-case hex (`%2F` is the allowed form). Escaping an unreserved character, such as `%41` for `A`, is also an error. |
| `https://example.org/a?v=1` | Has a query or a fragment (`?` or `#`). |
| `https://example.org:8080/a` | Has userinfo, a port or an IP-literal host. |
| `https://example.org/a//b` | Empty path segment. |
| `https://example.org/a/../b` | `.` or `..` segment. |
| `arcp://name,/a` | Empty arcp `name,` value. |
| `urn:` | No host and no path. |
| `ocfl://layout.json` | Object root starts with `ocfl_` (`ocfl_layout.json`). |
| `https://example.org/café` written as `e` + U+0301 | Not in NFC. |
| `arcp://name,` + 251 × `a` | Object root segment `arcp_name_…` is over 255 bytes. |
| `https://example.org/a/__object__/b` | A directory above the object root ends with the suffix. |
