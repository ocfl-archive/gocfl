# OCFL fixture test results

## Run context

This is a snapshot of local results from 2026-12-23, not a conformance claim.
The tests used Go `go1.27.5 windows/amd64` and the official fixture submodule at
commit `3542bce0cb10a599552cfbaf93ce2cfc057081fe`. Both OCFL 1.0 and 1.1 were
included. The full fixture run used PowerShell:

```powershell
$env:OCFL_FIXTURES_REQUIRED = '1'
go test ./pkg/test -run 'TestOCFLFixtures' -v
```

**Result: failed.** The checkout had converted line endings. This can change
inventory and content bytes and therefore produce digest mismatches and related
diagnostics. These results do not establish which digest-related failures are
gocfl defects. A byte-preserving Linux reference run has not yet been performed.
The examples below are not an exhaustive listing of failures.

## Object validation

The run reported errors for good and warning fixtures in both versions, and
missing expected codes or operation errors for some bad fixtures. Examples:

| Fixture path relative to `test/fixtures/ocfl` | Observation |
| --- | --- |
| `1.0/bad-objects/E001_v2_file_in_root` | Expected `E001` was not reported. |
| `1.0/bad-objects/E003_E063_empty` | Loading reported `E003` and stopped; expected `E063` was not reported. |
| `1.0/bad-objects/E010_missing_versions` | `E010` was reported, but validation also returned an error walking the missing version. |
| `1.0/bad-objects/E023_extra_file` | Expected `E023` was not reported. |
| `1.1/warn-objects/W010_no_version_inventory` | Expected `W010` was not reported; error diagnostics included `E063` and `E010`. |
| `1.1/warn-objects/W013_unregistered_extension` | Loading failed while reading `extensions/unregistered/config.json`; expected `W013` was not reported. |

Other bad-fixture subtests passed. A pass requires the expected codes but does
not mean no additional diagnostics were emitted; for example,
`1.0/bad-objects/E001_extra_dir_in_root` reported `E001` along with other
errors and warnings. Digest-related diagnostics such as `E060`, `E092`, and
`E050` also appeared on this checkout.

## Content operations

- For `1.0/content/spec-ex-full` and `1.1/content/spec-ex-full`, creation
  failed during the `v3` add operation when reintroducing `image.tiff`; the
  reported checksum lookup had an empty version.
- Loading the `1.0` `spec-ex-full` reference object reported `E060`, and
  extraction reported digest mismatches for `foo/bar.xml` in versions `v1`,
  `v2`, and `v3`. The converted checkout is a possible contributor.
- A separate targeted run of the `1.1` `cf1` and `cf2` create-and-extract
  subtests passed. Missing reference objects such as `of1` are logged; the
  reference subtest returns successfully without extracting an object.

Content tests report immediate operation errors and diagnostics; they do not
compare contents or inventories or perform an additional validation run. A
passing content subtest is therefore not a complete round-trip correctness
check.

## Other checks

- The targeted availability-policy, diagnostic-policy, and content-version-order
  tests passed, including their subtests.
- With `GITHUB_ACTIONS=true` and required mode enabled, the validation and
  content fixture operations were skipped as intended; this was not a fixture
  conformance run.
- The separate `go test ./...` run failed. It reported missing diagnostic
  context in two extension validation tests and a missing `ocfl_spec_2.0.md`
  test file in `pkg/test`, in addition to fixture-suite failures.

## Follow-up

Repeat the full fixture run on Linux with a fresh, byte-preserving submodule
checkout before attributing digest failures to gocfl. Record the new environment,
fixture revision, command, and outcomes separately; investigate any remaining
missing codes and operation errors without assuming that all observed failures
have the same cause. Setup and test interpretation are described in the
[fixture test guide](ocfl_fixture_tests.md).