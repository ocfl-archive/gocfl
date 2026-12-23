# OCFL fixture test results

## Run context

This report compares local runs from 2026-12-23, not a conformance claim. All
runs used the official fixture submodule at commit
`3542bce0cb10a599552cfbaf93ce2cfc057081fe` and covered OCFL 1.0 and 1.1.
Windows observations are not exhaustive; `Not recorded` means unknown, not zero
or a pass. The Windows pre-fix, Windows post-fix and WSL/Linux post-fix columns
represent different runs and, in the first case, a different code state.

| Run | Environment and checkout | Full fixture result |
| --- | --- | --- |
| Windows pre-fix | Go `go1.27.5 windows/amd64`; converted fixture line endings. | Failed. |
| Windows post-fix | Same Windows environment and converted checkout. | Failed, including digest-related diagnostics and an `E010` operation error. |
| WSL/Linux post-fix | Ubuntu 26.04, WSL 2 Linux `6.18.58.1-microsoft-standard-WSL2`, Go `go1.27.4 linux/amd64`; clean byte-preserving fixture checkout on `ext4`. | Failed, exit code 1. |

Windows line-ending conversion can change inventory and content bytes and
produce digest mismatches and related diagnostics. Those results alone do not
establish which digest failures are gocfl defects. The Linux run is the reference
for the fixture bytes, but does not by itself establish the cause of every
diagnostic.

### Commands and Linux checkout

The initial Windows fixture run used PowerShell:

```powershell
$env:OCFL_FIXTURES_REQUIRED = '1'
go test ./pkg/test -run 'TestOCFLFixtures' -v
```

The post-fix Windows required fixture run used:

```powershell
$env:OCFL_FIXTURES_REQUIRED = '1'
go test -count=1 ./pkg/test -run 'TestOCFLFixtures' -v
```

For the Linux run, the current working tree, including uncommitted changes, was
copied to an isolated directory on the Linux `ext4` filesystem. The fixture submodule was
checked out separately from the local Git object database at commit
`3542bce0cb10a599552cfbaf93ce2cfc057081fe`, with `core.autocrlf=false`.
Git reported a clean fixture checkout before and after the tests; `git ls-files
--eol` reported matching index and worktree line-ending classifications for all
1,222 tracked fixture files. The original Windows checkout was not modified.
Dependencies were downloaded by Go as needed; the fixture tests did not download
fixture data.

From the Linux copy of the project, the full run used:

```sh
OCFL_FIXTURES_REQUIRED=1 go test -count=1 ./pkg/test -run 'TestOCFLFixtures' -json
```

## Object validation

Windows aggregate pass/fail counts were not retained:

| Version | Category | Windows pre-fix passed / failed | Windows post-fix passed / failed | WSL/Linux post-fix passed / failed |
| --- | --- | ---: | ---: | ---: |
| 1.0 | bad | Not recorded | Not recorded | 51 / 1 |
| 1.0 | good | Not recorded | Not recorded | 5 / 5 |
| 1.0 | warn | Not recorded | Not recorded | 9 / 3 |
| 1.1 | bad | Not recorded | Not recorded | 54 / 1 |
| 1.1 | good | Not recorded | Not recorded | 6 / 5 |
| 1.1 | warn | Not recorded | Not recorded | 9 / 3 |

The same nine fixture names failed on Linux in **each** version. Codes below
are the distinct diagnostics reported during Linux validation, not necessarily
the complete set of messages for a code:

| Category and fixture name | Windows pre-fix | Windows post-fix | WSL/Linux post-fix (both versions) |
| --- | --- | --- | --- |
| `bad/E010_missing_versions` | In `1.0`, `E010` plus an error walking the missing version. | Still recorded as an operation-error case. | `E010` plus `cannot walk version 'v3': open .: no such file or directory`. |
| `good/minimal_mixed_digests` | Not recorded individually. | Not recorded individually. | `E050`, `E096`; the message reports the mixed-case digest as having the wrong case. |
| `good/minimal_uppercase_digests` | Not recorded individually. | Not recorded individually. | `E050`, `E096`; the message reports the uppercase digest as having the wrong case. |
| `good/minimal_no_content` | Not recorded individually. | Not recorded individually. | `E019`: `v1/content` was not found. |
| `good/spec-ex-full` | Not recorded individually. | Not recorded individually. | `E019`: `v3/content` was not found. |
| `good/updates_all_actions` | Not recorded individually. | Not recorded individually. | `E019`: `v2/content` was not found. |
| `warn/W001_W004_W005_zero_padded_versions` | Not recorded individually. | Not recorded individually. | Expected `W001`, `W004`, `W005`, plus `E019` for missing `v0002/content`. |
| `warn/W004_versions_diff_digests` | Not recorded individually. | Not recorded individually. | Expected `W004`, plus `W000`, `W011`, `E050`, `E066`, `E092`; messages include a digest not found in content/manifest and a version block not equal to the root version. |
| `warn/W011_version_inv_diff_metadata` | Not recorded individually. | Not recorded individually. | Expected `W011`, plus `E066`: the version block is reported as not equal to the root version. |

The `E010` case fails because of the separate operation error even though its
expected diagnostic is present. Good and warning cases fail because they
reported `E` codes; their appearance on an unchanged Linux checkout rules out
Windows line-ending conversion as a sufficient explanation for these results.
It does not by itself establish the root cause of every diagnostic.

### Previously investigated fixtures

| Fixture | Windows pre-fix | Windows post-fix | WSL/Linux post-fix (both versions) |
| --- | --- | --- | --- |
| `bad/E001_v2_file_in_root` | In `1.0`, expected `E001` was missing. | Expected `E001` reported. | Passed; `E001` reported during validation. |
| `bad/E003_E063_empty` | In `1.0`, loading reported `E003` but stopped before `E063`. | In `1.0`, passed: loading reported `E003` and `E063` before the missing-inventory operation error. | Passed; both codes reported during loading. |
| `bad/E023_extra_file` | In `1.0`, expected `E023` was missing. | Expected `E023` reported. | Passed; `E023` reported during validation. |
| `warn/W010_no_version_inventory` | In `1.1`, expected `W010` was missing; `E063` and `E010` were reported. | Expected `W010` reported, but the warning test failed with digest-related errors `E060`, `E092`, `E050`. | Passed; `W010` reported during validation. |
| `warn/W013_unregistered_extension` | In `1.1`, loading failed on `extensions/unregistered/config.json` before `W013`. | Expected `W013` reported, but the warning test failed with digest-related errors `E060`, `E092`, `E050`. | Passed; `W013` reported during loading. |

Other bad-fixture subtests passed on Windows before the fixes. A pass requires
the expected codes, but permits additional diagnostics: for example,
`1.0/bad-objects/E001_extra_dir_in_root` reported `E001` alongside other errors
and warnings. For bad fixtures, upstream permits short-circuiting before every
named code is found; this suite deliberately requires all named codes.

The earlier implementation treated the `v2` file in `E001_v2_file_in_root` as
a version directory, and skipped same-version physical content when checking
`E023_extra_file`. For `E003_E063_empty`, the loader stopped after choosing a
default OCFL version because the earlier error was still set; that explains the
missing second code, but does not make reporting both codes an upstream
requirement. For `W010_no_version_inventory`, the loader treated a missing
version inventory like a missing root inventory. For
`W013_unregistered_extension`, requiring an unknown extension's `config.json`
prevented the registration warning from being reached. The fixes and Linux
results above address those observed paths; Windows digest errors are a separate
limitation of that checkout.

### Causes of remaining failures

- **Missing version (`E010_missing_versions`):** the root inventory lists `v1`
  through `v4`, but the fixture has no `v3` directory. The validator reports
  `E010`, then [`walkVersionFiles`](../pkg/ocfl/object/objectimpl/validator.go)
  iterates the inventory's versions and returns an error when it cannot walk
  `v3`. The [test harness](../pkg/test/fixture_validation_test.go) treats a
  validation operation error as a test failure even for a bad fixture. Thus the
  expected diagnosis is present; the extra operation error, not a missing code,
  causes the failure.
- **Missing physical content directory (`E019`):** `minimal_no_content` has an
  empty manifest and state; `spec-ex-full` in `v3`, `updates_all_actions` in
  `v2`, and `W001_W004_W005_zero_padded_versions` in `v0002` have no manifest
  paths for new physical content in those versions. The validator's
  [`processVersionContent`](../pkg/ocfl/object/objectimpl/validator.go) emits
  `E019` whenever `content` is absent, without checking that distinction.
  OCFL [1.0](../pkg/ocfl/version/ocfl_spec_1.0.md#331-content-directory) and
  [1.1](../pkg/ocfl/version/ocfl_spec_1.1.md#331-content-directory) require a
  content directory when that version contains files to preserve and recommend
  omitting it otherwise. The good and warning fixtures therefore fail because
  the validator treats these absent directories as errors; the expected warning
  codes in the zero-padded case were nevertheless emitted.
- **Digest letter case (`minimal_mixed_digests` and
  `minimal_uppercase_digests`):** the fixture inventories use the same digest
  spelling in their manifest and state. However,
  [`InventoryBase.CheckFiles`](../pkg/ocfl/inventory/inventoryimpl/inventorybase.go)
  passes computed content digests to the state check instead of the inventory's
  manifest keys. The [state check](../pkg/ocfl/inventory/inventoryimpl/statebase.go)
  compares their spelling exactly and reports `E050` and `E096` when the case
  differs. The fixtures have only one manifest entry for that digest; `E096`
  concerns duplicate digest keys, not a difference in case from a computed
  value. OCFL's notes on base16 digests describe case-insensitive comparison
  for [1.0](../pkg/ocfl/version/ocfl_spec_1.0.md#34-digest-algorithms) and
  [1.1](../pkg/ocfl/version/ocfl_spec_1.1.md#34-digests).
- **Different algorithms (`W004_versions_diff_digests`):** the `v1` inventory
  uses `sha256`, while the root inventory uses `sha512` for the same content;
  `W004` is expected for `sha256`. The validator's `createContentManifest`
  calculates only the root inventory's primary and fixity algorithms. Here it
  has no `sha256` results for the version inventory; `CheckFiles` uses an empty
  map and the manifest and state checks emit `E092` and `E050`. A direct
  algorithm comparison also emits `W000`. The versions are compared using
  [`Equals`](../pkg/ocfl/inventory/inventoryimpl/versionbase.go), which includes
  digest-keyed state, leading to `E066` and `W011` despite the equivalent
  content and matching metadata in this fixture. An algorithm change between
  inventories is permitted; differing digest strings alone do not prove a
  different logical state.
- **Changed metadata (`W011_version_inv_diff_metadata`):** the `v1` state is
  the same in the root and version inventories, but `created`, `message` and
  `user` differ, so `W011` is expected. The validator uses the same complete
  version `Equals` check when emitting `E066`; because it also compares those
  metadata fields, it reports an error for a metadata-only difference.

These explanations combine the recorded Linux diagnostics with inspection of
the fixtures and current code, rather than a new traced run. The report did not
retain every individual diagnostic message, and the content digests were not
independently recalculated for this analysis.

## Content operations

| Case | Windows pre-fix | Windows post-fix | WSL/Linux post-fix |
| --- | --- | --- | --- |
| `spec-ex-full` creation and extraction | In both versions, creation failed in `v3` when re-adding `image.tiff`; checksum lookup had an empty version. | Targeted cases passed in both versions, including the `v3` re-add. | Both cases passed; three generated versions per OCFL version were extracted. |
| `cf1` and `cf2` creation and extraction | A separate targeted `1.1` run passed. | Not recorded individually. | Passed in both versions. |
| All creation and extraction cases | Not recorded. | Not recorded. | All 14 passed: seven fixtures and 13 generated version extractions per OCFL version. |
| Reference extraction | In `1.0`, loading `spec-ex-full` reported `E060`; extraction reported digest mismatches for `foo/bar.xml` in `v1`–`v3`. The converted checkout is a possible contributor. Missing references such as `of1` were logged without extraction. | Not recorded. | All 14 subtests returned successfully, but only `spec-ex-full` had a matching reference object: `v1`–`v3` were extracted in both versions. `cf1`–`cf4`, `spec-ex-diff-paths` and `spec-ex-minimal` had no matching reference object; the test logged this and returned without extraction or a skip. |

The Linux content run logged no OCFL diagnostic codes, but repeatedly warned
that it could not check whether the in-memory storage sub-filesystem was empty.

These are operation checks, not content or inventory comparisons, full
round-trip checks, or additional validation runs. A passing content subtest
does not prove that the extracted content is complete or identical.

## Other checks

| Check | Windows pre-fix | Windows post-fix | WSL/Linux post-fix |
| --- | --- | --- | --- |
| Availability policy, diagnostic policy, content-version order | Targeted tests and subtests passed. | Not recorded separately. | Passed in the fixture run. |
| GitHub Actions skip | With `GITHUB_ACTIONS=true` and required mode, fixture operations were skipped as intended; not a conformance run. | Not recorded separately. | Not recorded separately. |
| Focused inventory, extension, validator and loader package tests | Not recorded. | Passed. | Not run separately for this report. |
| Repository-wide tests | `go test ./...` failed on fixture tests, missing diagnostic context in two extension validation tests and missing `ocfl_spec_2.0.md` in `pkg/test`. | `go test -count=1 ./...` passed all reported packages except `pkg/test`, which failed on fixtures and the missing `ocfl_spec_2.0.md`; the extension diagnostic-context failure was no longer reported. | Not run. |

## Follow-up

Investigate the remaining Linux diagnostics and the missing-version operation
error individually, without assuming that they share a cause. The Linux run
above covers the fixture suite, not a new `go test ./...` run. Setup and test
interpretation are described in the
[fixture test guide](ocfl_fixture_tests.md).