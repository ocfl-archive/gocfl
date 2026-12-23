# OCFL fixture test results

## Run context

The latest recorded run was on 2026-12-23 with Ubuntu 26.04 under WSL 2,
Linux `6.18.58.1-microsoft-standard-WSL2` and Go `go1.27.4 linux/amd64`.
It covered OCFL 1.0 and 1.1; passing the suite is not a conformance claim.

The working tree, including uncommitted changes, was copied to an isolated
directory on Linux `ext4`. The fixture submodule was checked out separately
from the local Git object database at commit
`3542bce0cb10a599552cfbaf93ce2cfc057081fe`, with `core.autocrlf=false`.
Git reported a clean fixture checkout before and after the tests; `git ls-files
--eol` reported matching index and worktree line-ending classifications for all
1,222 tracked fixture files. The original Windows checkout was not modified.
Dependencies were downloaded by Go as needed; the fixture tests did not download
fixture data.

The fixture and repository-wide checks were run with:

```sh
OCFL_FIXTURES_REQUIRED=1 go test -count=1 ./pkg/test -run TestOCFLFixtures
go test -count=1 ./...
```

Both commands passed. The validation run exercised all 152 object
fixtures across the six version/category groups; content creation and
extraction tests also passed.

## Object validation

| Version | Category | Passed | Failed |
| --- | --- | ---: | ---: |
| 1.0 | bad | 52 | 0 |
| 1.0 | good | 10 | 0 |
| 1.0 | warn | 12 | 0 |
| 1.1 | bad | 55 | 0 |
| 1.1 | good | 11 | 0 |
| 1.1 | warn | 12 | 0 |

Bad fixtures generally must report every prefixed error code; additional
diagnostics are permitted. Upstream allows validators to short-circuit before
finding every named code, but this suite deliberately reports missing codes.
One explicit exception is `bad/E050_manifest_digest_wrong_case` in both
versions: its manifest and state differ only in hexadecimal letter case, which
is valid according to the OCFL digest comparison rules. The suite reports this
classification exception in verbose output and requires that it produce no
error diagnostics; the fixture data themselves are unchanged.

### Selected fixture results

These results apply to both OCFL versions:

| Fixture | Result |
| --- | --- |
| `bad/E010_missing_versions` | Passed: `E010` reports the missing version. |
| `good/minimal_mixed_digests`, `good/minimal_uppercase_digests` | Passed: digest case differences do not produce errors. |
| `good/minimal_no_content`, `good/spec-ex-full`, `good/updates_all_actions` | Passed: versions without physical content may omit `content`. |
| `warn/W001_W004_W005_zero_padded_versions` | Passed: required warnings reported, without errors. |
| `warn/W004_versions_diff_digests` | Passed: `W004` reported, without errors for the algorithm change. |
| `warn/W011_version_inv_diff_metadata` | Passed: `W011` reported, without a state error for the metadata difference. |
| `bad/E001_v2_file_in_root`, `bad/E003_E063_empty`, `bad/E023_extra_file` | Passed with the expected error codes. |
| `warn/W010_no_version_inventory`, `warn/W013_unregistered_extension` | Passed with the expected warning codes and no errors. |

OCFL [1.0](../pkg/ocfl/version/ocfl_spec_1.0.md#331-content-directory) and
[1.1](../pkg/ocfl/version/ocfl_spec_1.1.md#331-content-directory) allow a
version without physical content to omit its content directory. Hexadecimal
digest comparisons are case-insensitive; see the digest sections of
[1.0](../pkg/ocfl/version/ocfl_spec_1.0.md#34-digest-algorithms) and
[1.1](../pkg/ocfl/version/ocfl_spec_1.1.md#34-digests).

## Content operations

All 14 creation-and-extraction subtests passed: seven content fixtures and 13
generated version extractions per OCFL version. All 14 reference-extraction
subtests returned successfully, but only `spec-ex-full` had a matching reference
object; its versions `v1`–`v3` were extracted in both OCFL versions. For `cf1`
through `cf4`, `spec-ex-diff-paths` and `spec-ex-minimal`, the matching object
was absent, so the subtest logged this and returned without extraction or a
skip.

These are operation checks, not content or inventory comparisons, full
round-trip checks, or additional validation runs. A passing content subtest
does not prove that the extracted content is complete or identical.

## Other checks

Availability policy, diagnostic policy and content-version order passed in the
fixture run. Inventory and object-validator package tests and the
repository-wide `go test -count=1 ./...` also passed.

Setup and test interpretation are described in the
[fixture test guide](ocfl_fixture_tests.md).