# Test

Runs validation and content fixture tests against an OCFL fixture suite provided as a local directory, a local `.zip` archive, or an HTTP(S) `.zip` URL.

```text
check gocfl against a folder, .zip archive, or HTTP(S) .zip URL with OCFL test fixtures. Supports a fixture root (with 1.0/1.1), a single version folder (with good-objects, warn-objects, bad-objects, content), GitHub archive wrapper folders, or a flat folder of fixture objects.

Usage:
  gocfl test [path or url to test fixtures] [flags]

Aliases:
  test, fixtures

Examples:
gocfl test <path or url to ocfl test fixtures>

Flags:
  -h, --help[=true|false]           help for test
  -p, --object-path string          filter to a single fixture folder name
      --report-md string            write a Markdown test report (in English) to the given file path
      --skip-content[=true|false]   skip content fixture create/extract tests

Global Flags:
      --autoconfig[=true|false]              enable automatic configuration
      --config string                        config file (default is embedded)
      --error-config string                  error config file (default is embedded)
      --lazy-extension-config[=true|false]   disable strict extension config validation and allow lazy mode
      --log-file string                      log output file (default is console)
      --log-level string                     log level (CRITICAL|ERROR|WARNING|NOTICE|INFO|DEBUG)
      --s3-access-key-id string              Access Key ID for S3 Buckets
      --s3-endpoint string                   Endpoint for S3 Buckets
      --s3-region string                     Region for S3 Access
      --s3-secret-access-key string          Secret Access Key for S3 Buckets
```

## Supported Sources

- **Local directory**: A checked-out fixture tree (or configured via `Test.FixturePath`).
- **Local `.zip` archive**: Read directly through `zipfs` without extracting the archive to disk.
- **HTTP(S) `.zip` URL**: Downloaded to a temporary file, read through `zipfs`, and deleted automatically when the command finishes.

Using a GitHub release archive (such as `https://github.com/OCFL/fixtures/archive/refs/tags/1.1.1.zip`) avoids line-ending modifications caused by Git `core.autocrlf=true` on Windows because the archive contains the raw repository blobs.

## Supported Directory Layouts

`gocfl test` automatically detects the fixture layout:

1. **Fixture root** containing OCFL version directories (`1.0`, `1.1`).
2. **Single version directory** containing category directories (`good-objects`/`objects`, `warn-objects`/`good-warn`, `bad-objects`/`bad`, `content`).
3. **GitHub archive wrapper directory** containing a single top-level folder (e.g. `fixtures-1.1.1/`) wrapping layout 1 or 2.
4. **Flat directory** where each subdirectory is a single OCFL object fixture (category is inferred from the parent directory name or prefixed `E`/`W` codes).

Non-directory entries (such as `README.md`) are skipped.

## Test Suites

### Object Validation

Each object fixture is loaded and validated with `ocfl.LoadObject` and `GetValidator().Validate()`:

- **`good`**: Must load and validate without errors or warnings.
- **`warn`**: Must load and validate without errors and report every warning code (`Wxxx`) prefixed in the folder name (including newer `main` fixtures such as `W007_spec-ex-diff-paths` and `W009_spec-ex-minimal`).
- **`bad`**: Must report every error code (`Exxx`) prefixed in the folder name (or fail to load when the fixture cannot be parsed), including `E050_manifest_digest_wrong_case` (case-exact state-to-manifest digest key matching).

### Content Tests

Unless `--skip-content` is set, fixtures under `content/` are exercised:

- **`content/create-and-extract`**: Creates a new OCFL object in a temporary storage root, applies each `v1..vN` directory in numeric order as echo updates, reloads the object, and extracts each version.
- **`content/reference-extract`**: When a matching reference object exists under the version directory (e.g. `spec-ex-full`), extracts its versions from the fixture source into a temporary directory.

## Windows and CRLF Line Endings

When running against a **local directory** on Windows, `gocfl test` prints a warning because Git `core.autocrlf=true` alters line endings of text files and causes checksum mismatches (`E060`/`E092`). For byte-exact reference runs, use either:

- A `.zip` archive or HTTP(S) `.zip` URL (the Windows warning is suppressed automatically for ZIP sources), or
- Linux/WSL with a checkout created using `git -c core.autocrlf=false`.

## Markdown Report

Pass `--report-md <path>` to write an English Markdown report containing:

- Overview metadata (overall status, UTC timestamp, source, source type, platform, Go version, content test mode, optional filter)
- Summary counts (`Total`, `Passed`, `Failed`, `Skipped`) and breakdown by suite
- Failures table (if any tests failed)
- Detailed results table for all evaluated fixtures

## Exit Codes

- `0`: All executed fixtures passed.
- Non-zero: At least one fixture failed or the source/report could not be processed.

## Examples

Run the full OCFL 1.1.1 fixture archive from GitHub and write a Markdown report:

```sh
gocfl test https://github.com/OCFL/fixtures/archive/refs/tags/1.1.1.zip --report-md ./docs/ocfl_fixture_test_results.md --log-level ERROR
```

Run against a local ZIP archive:

```sh
gocfl test ./fixtures-1.1.1.zip
```

Run only a single fixture by folder name:

```sh
gocfl test ./tests/fixtures/1.1 -p cf1 --log-level ERROR
```

Run validation only (skip content tests):

```sh
gocfl test ./fixtures-1.1.1.zip --skip-content
```

## Latest Test Results

See [OCFL Fixture Test Results](ocfl_fixture_test_results.md) for the latest recorded run and full per-fixture results.
