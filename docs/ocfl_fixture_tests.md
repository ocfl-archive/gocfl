# OCFL fixture tests

The tests use the official [OCFL fixtures](https://github.com/OCFL/fixtures) at
submodule path `test/fixtures/ocfl`, pinned to commit
`3542bce0cb10a599552cfbaf93ce2cfc057081fe`. They cover object validation and
content creation and extraction for OCFL 1.0 and 1.1; OCFL 2.0 is not included.

## Setup and execution

Initialize the submodule without converting fixture line endings:

```sh
git -c core.autocrlf=false submodule update --init -- test/fixtures/ocfl
go test ./pkg/test -run 'TestOCFLFixtures' -v
```

Without an initialized or populated submodule the fixture operations are
skipped with an explanation. Set `OCFL_FIXTURES_REQUIRED=1` to make missing or
empty fixture data an error instead:

```sh
OCFL_FIXTURES_REQUIRED=1 go test ./pkg/test -run 'TestOCFLFixtures' -v
```

For PowerShell set `$env:OCFL_FIXTURES_REQUIRED = '1'` before running the Go
command. No test downloads data. An incomplete or unreadable checkout fails
rather than being treated as an absent submodule.

Fixture operations are **not run in GitHub Actions**, even if the submodule is
present or required mode is set; the tests report the skip explicitly. On
native Windows, fixture operations are also skipped by default because fixture
paths, filesystem behavior, or checkout line-ending conversion can distort the
results. Only operations using the official fixtures under `test/fixtures/ocfl`
are skipped; other tests, including the fixture-policy and version-order helper
tests, continue to run. Set `OCFL_FIXTURES_WINDOWS=1` to opt in to a diagnostic
run:

```sh
OCFL_FIXTURES_WINDOWS=1 go test ./pkg/test -run 'TestOCFLFixtures' -v
```

In PowerShell, set `$env:OCFL_FIXTURES_WINDOWS = '1'` before running the Go
command. If `OCFL_FIXTURES_REQUIRED=1` is set on Windows, tests fail unless the
Windows opt-in is also enabled, so required runs cannot pass by silently
skipping. Invalid Windows opt-in values are configuration errors. GitHub
Actions skips take precedence over both settings. Windows opt-in is only for
diagnostics, not a byte-preserving reference; use Linux or WSL for reference
results. `core.autocrlf=false` prevents line-ending conversion only when files
are checked out and does not repair an existing converted checkout.

## Interpretation

The pinned upstream README calls the categories `good-objects`, `warn-objects`
and `bad-objects`. The suite also recognizes `objects`, `good-warn` and `bad`
as alternative directory names. Good objects must not report error codes;
warning fixtures must report the `W` codes prefixed to their names and no error
codes; bad fixtures must report every prefixed `E` code. The prefixes are a
minimum, not an exhaustive list: extra errors in bad fixtures and extra
warnings are logged. Upstream notes that a validator may short-circuit before
finding a named error; this suite deliberately reports that as a missing code,
not as a pass. Load errors and validation diagnostics are reported separately.

One exception is `bad/E050_manifest_digest_wrong_case` in each version: the
suite treats its case-only hexadecimal digest difference as valid, requires
successful loading and no error diagnostics, and logs the exception. See the
[results report](ocfl_fixture_test_results.md) for details.

Content fixture versions are processed in numeric order using full-state echo
updates, then extracted into isolated destinations. Where a documented matching
good object exists, its versions are also extracted. The upstream README's
example mapping `cf1` to `of1` does not exist in this revision; absent matching
objects are reported. The content tests report immediate operation errors and
diagnostics, but do not validate objects, compare contents or inventories, or
run extra checksums. They are not complete round-trip correctness tests.

## Extension registration lookup

The `W013` check uses an offline snapshot of the adopted names linked from
[the OCFL extensions index](https://ocfl.github.io/extensions/), source commit
`befc324d43196d4859aee86ca9caeb0444f452ce`. Applications can replace the
built-in list through `extension.ParamRegisteredExtensions` in the
`extensionParams` map passed to `ocfl.LoadObject` or `ocfl.LoadStorageRoot`;
its value is a comma-separated list of names. This replaces, rather than
extends, the snapshot and is independent of which extensions gocfl can load.

## Observed local results

See the [local results report](ocfl_fixture_test_results.md) for the latest
byte-preserving WSL/Linux results and content-test limitations.

## Updating the fixture revision

Fetch and select a reviewed upstream commit in the submodule, then record its
gitlink in the parent repository:

```sh
git -C test/fixtures/ocfl fetch origin
git -C test/fixtures/ocfl checkout <reviewed-commit>
git add test/fixtures/ocfl
```

Update the revision documented above, review upstream naming and category
conventions and rerun the suite before committing the change. Do not edit the
fixture data.