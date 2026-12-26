# OCFL Fixture Test Results

## Overview

| Property | Value |
| --- | --- |
| Overall status | **PASS** |
| Generated (UTC) | `2026-12-24T13:01:46Z` |
| `gocfl-cli` commit | `e893ccd` |
| `github.com/ocfl-archive/gocfl/v3` version | `v3.0.21` |
| OCFL fixtures version | `1.1.1` |
| Source | `https://github.com/OCFL/fixtures/archive/refs/tags/1.1.1.zip` |
| Source type | `url-zip` |
| Platform | `windows/amd64` |
| Go version | `go1.27.5` |
| Content tests | enabled |

This run was executed with:

```sh
go run ./gocfl test https://github.com/OCFL/fixtures/archive/refs/tags/1.1.1.zip --report-md <report.md> --log-level ERROR
```

Passing this suite verifies `gocfl-cli` against the OCFL 1.0 and 1.1 fixtures using raw archive blobs via `zipfs` (avoiding Windows Git `core.autocrlf=true` modifications); it is not a formal OCFL conformance claim. For command usage and test semantics, see [Test](test.md).

## Summary

| Total | Passed | Failed | Skipped |
| ---: | ---: | ---: | ---: |
| 168 | 168 | 0 | 0 |

### Breakdown by Suite

| Suite | Passed | Failed | Skipped |
| --- | ---: | ---: | ---: |
| content/create-and-extract (1.0) | 7 | 0 | 0 |
| content/create-and-extract (1.1) | 7 | 0 | 0 |
| content/reference-extract (1.0) | 1 | 0 | 0 |
| content/reference-extract (1.1) | 1 | 0 | 0 |
| validation (1.0/bad) | 52 | 0 | 0 |
| validation (1.0/good) | 10 | 0 | 0 |
| validation (1.0/warn) | 12 | 0 | 0 |
| validation (1.1/bad) | 55 | 0 | 0 |
| validation (1.1/good) | 11 | 0 | 0 |
| validation (1.1/warn) | 12 | 0 | 0 |

## Detailed Results

| Status | Type | Fixture | Diagnostics | Details |
| --- | --- | --- | --- | --- |
| PASS | `validation` | `1.0/bad/E001_extra_dir_in_root` | `E001`, `W007` |  |
| PASS | `validation` | `1.0/bad/E001_extra_file_in_root` | `E001`, `W007` |  |
| PASS | `validation` | `1.0/bad/E001_invalid_version_format` | `E001`, `E014` |  |
| PASS | `validation` | `1.0/bad/E001_v2_file_in_root` | `E001` |  |
| PASS | `validation` | `1.0/bad/E003_E063_empty` | `E003`, `E063` |  |
| PASS | `validation` | `1.0/bad/E003_no_decl` | `E000`, `E003` |  |
| PASS | `validation` | `1.0/bad/E007_bad_declaration_contents` | `E000`, `E007`, `W007` |  |
| PASS | `validation` | `1.0/bad/E008_E036_no_versions_no_head` | `E008`, `E036`, `E040` |  |
| PASS | `validation` | `1.0/bad/E010_missing_versions` | `E010`, `W010` |  |
| PASS | `validation` | `1.0/bad/E010_skipped_versions` | `E010` |  |
| PASS | `validation` | `1.0/bad/E011_E013_invalid_padded_head_version` | `E011`, `E012`, `E013`, `E023`, `E066`, `E092`, `W001` |  |
| PASS | `validation` | `1.0/bad/E015_content_not_in_content_dir` | `E015`, `E092` |  |
| PASS | `validation` | `1.0/bad/E017_invalid_content_dir` | `E017`, `E092`, `W002` |  |
| PASS | `validation` | `1.0/bad/E019_inconsistent_content_dir` | `E019`, `E092` |  |
| PASS | `validation` | `1.0/bad/E023_extra_file` | `E023`, `W007`, `W009` |  |
| PASS | `validation` | `1.0/bad/E023_old_manifest_missing_entries` | `E023` |  |
| PASS | `validation` | `1.0/bad/E025_wrong_digest_algorithm` | `E025` |  |
| PASS | `validation` | `1.0/bad/E036_no_head` | `E036`, `E040` |  |
| PASS | `validation` | `1.0/bad/E036_no_id` | `E036` |  |
| PASS | `validation` | `1.0/bad/E037_inconsistent_id` | `E037` |  |
| PASS | `validation` | `1.0/bad/E040_head_not_most_recent` | `E040`, `E064` |  |
| PASS | `validation` | `1.0/bad/E040_wrong_head_doesnt_exist` | `E040`, `W007` |  |
| PASS | `validation` | `1.0/bad/E040_wrong_head_format` | `E008`, `E010`, `E036`, `E040`, `E046` |  |
| PASS | `validation` | `1.0/bad/E040_wrong_version_in_version_dir` | `E040` |  |
| PASS | `validation` | `1.0/bad/E041_no_manifest` | `E041`, `W007` |  |
| PASS | `validation` | `1.0/bad/E046_root_not_most_recent` | `E010`, `E046` |  |
| PASS | `validation` | `1.0/bad/E049_E050_E054_bad_version_block_values` | `E049`, `E050`, `E054`, `E064`, `E094`, `E107`, `W007` |  |
| PASS | `validation` | `1.0/bad/E049_created_no_timezone` | `E049`, `E064` |  |
| PASS | `validation` | `1.0/bad/E049_created_not_to_seconds` | `E049`, `E064` |  |
| PASS | `validation` | `1.0/bad/E050_manifest_digest_wrong_case` |  | classification exception: OCFL Base16 digests are case-insensitive |
| PASS | `validation` | `1.0/bad/E053_E052_invalid_logical_paths` | `E052`, `E053` |  |
| PASS | `validation` | `1.0/bad/E058_no_sidecar` | `E058` |  |
| PASS | `validation` | `1.0/bad/E060_E064_root_inventory_digest_mismatch` | `E060`, `E064`, `W011` |  |
| PASS | `validation` | `1.0/bad/E060_version_inventory_digest_mismatch` | `E060`, `W011` |  |
| PASS | `validation` | `1.0/bad/E061_invalid_sidecar` | `E061` |  |
| PASS | `validation` | `1.0/bad/E063_no_inv` | `E063` |  |
| PASS | `validation` | `1.0/bad/E064_different_root_and_latest_inventories` | `E064` |  |
| PASS | `validation` | `1.0/bad/E066_E092_old_manifest_digest_incorrect` | `E066`, `E092` |  |
| PASS | `validation` | `1.0/bad/E066_algorithm_change_state_mismatch` | `E066`, `W004` |  |
| PASS | `validation` | `1.0/bad/E066_inconsistent_version_state` | `E066` |  |
| PASS | `validation` | `1.0/bad/E067_file_in_extensions_dir` | `E067`, `W007`, `W013` |  |
| PASS | `validation` | `1.0/bad/E092_E093_content_path_does_not_exist` | `E092`, `E093` |  |
| PASS | `validation` | `1.0/bad/E092_algorithm_change_incorrect_digest` | `E066`, `E092`, `W004` |  |
| PASS | `validation` | `1.0/bad/E092_content_file_digest_mismatch` | `E092` |  |
| PASS | `validation` | `1.0/bad/E093_fixity_digest_mismatch` | `E093` |  |
| PASS | `validation` | `1.0/bad/E095_conflicting_logical_paths` | `E095` |  |
| PASS | `validation` | `1.0/bad/E095_non_unique_logical_paths` | `E095` |  |
| PASS | `validation` | `1.0/bad/E096_manifest_duplicate_digests` | `E096`, `E101` |  |
| PASS | `validation` | `1.0/bad/E097_fixity_duplicate_digests` | `E097` |  |
| PASS | `validation` | `1.0/bad/E100_E099_fixity_invalid_content_paths` | `E023`, `E092`, `E093`, `E099`, `E100` |  |
| PASS | `validation` | `1.0/bad/E100_E099_manifest_invalid_content_paths` | `E023`, `E092`, `E099`, `E100` |  |
| PASS | `validation` | `1.0/bad/E101_non_unique_content_paths` | `E101` |  |
| PASS | `validation` | `1.0/good/minimal_content_dir_called_stuff` |  |  |
| PASS | `validation` | `1.0/good/minimal_logs_directory_one_log_file` |  |  |
| PASS | `validation` | `1.0/good/minimal_mixed_digests` |  |  |
| PASS | `validation` | `1.0/good/minimal_no_content` |  |  |
| PASS | `validation` | `1.0/good/minimal_one_version_one_file` |  |  |
| PASS | `validation` | `1.0/good/minimal_uppercase_digests` |  |  |
| PASS | `validation` | `1.0/good/ocfl_object_all_fixity_digests` |  |  |
| PASS | `validation` | `1.0/good/spec-ex-full` |  |  |
| PASS | `validation` | `1.0/good/updates_all_actions` |  |  |
| PASS | `validation` | `1.0/good/updates_three_versions_one_file` |  |  |
| PASS | `validation` | `1.0/warn/W001_W004_W005_zero_padded_versions` | `W001`, `W004`, `W005` |  |
| PASS | `validation` | `1.0/warn/W001_zero_padded_versions` | `W001` |  |
| PASS | `validation` | `1.0/warn/W002_extra_dir_in_version_dir` | `W002` |  |
| PASS | `validation` | `1.0/warn/W004_uses_sha256` | `W004` |  |
| PASS | `validation` | `1.0/warn/W004_versions_diff_digests` | `W004` |  |
| PASS | `validation` | `1.0/warn/W005_id_not_uri` | `W005` |  |
| PASS | `validation` | `1.0/warn/W007_no_message_or_user` | `W007` |  |
| PASS | `validation` | `1.0/warn/W008_user_no_address` | `W008` |  |
| PASS | `validation` | `1.0/warn/W009_user_address_not_uri` | `W009` |  |
| PASS | `validation` | `1.0/warn/W010_no_version_inventory` | `W010` |  |
| PASS | `validation` | `1.0/warn/W011_version_inv_diff_metadata` | `W011` |  |
| PASS | `validation` | `1.0/warn/W013_unregistered_extension` | `W013` |  |
| PASS | `validation` | `1.1/bad/E001_extra_dir_in_root` | `E001`, `W007` |  |
| PASS | `validation` | `1.1/bad/E001_extra_file_in_root` | `E001`, `W007` |  |
| PASS | `validation` | `1.1/bad/E001_invalid_version_format` | `E001`, `E014` |  |
| PASS | `validation` | `1.1/bad/E001_v2_file_in_root` | `E001` |  |
| PASS | `validation` | `1.1/bad/E003_E063_empty` | `E003`, `E063` |  |
| PASS | `validation` | `1.1/bad/E003_no_decl` | `E003` |  |
| PASS | `validation` | `1.1/bad/E007_bad_declaration_contents` | `E007`, `W007` |  |
| PASS | `validation` | `1.1/bad/E008_E036_no_versions_no_head` | `E008`, `E036`, `E040` |  |
| PASS | `validation` | `1.1/bad/E010_missing_versions` | `E010`, `W010` |  |
| PASS | `validation` | `1.1/bad/E010_skipped_versions` | `E010` |  |
| PASS | `validation` | `1.1/bad/E011_E013_invalid_padded_head_version` | `E011`, `E012`, `E013`, `E023`, `E066`, `E092`, `W001` |  |
| PASS | `validation` | `1.1/bad/E015_content_not_in_content_dir` | `E015`, `E092` |  |
| PASS | `validation` | `1.1/bad/E017_invalid_content_dir` | `E017`, `E092`, `W002` |  |
| PASS | `validation` | `1.1/bad/E019_inconsistent_content_dir` | `E019`, `E092` |  |
| PASS | `validation` | `1.1/bad/E023_extra_file` | `E023`, `W007`, `W009` |  |
| PASS | `validation` | `1.1/bad/E023_old_manifest_missing_entries` | `E023` |  |
| PASS | `validation` | `1.1/bad/E025_wrong_digest_algorithm` | `E025` |  |
| PASS | `validation` | `1.1/bad/E036_no_head` | `E036`, `E040` |  |
| PASS | `validation` | `1.1/bad/E036_no_id` | `E036` |  |
| PASS | `validation` | `1.1/bad/E037_inconsistent_id` | `E037` |  |
| PASS | `validation` | `1.1/bad/E040_head_not_most_recent` | `E040`, `E064` |  |
| PASS | `validation` | `1.1/bad/E040_wrong_head_doesnt_exist` | `E040`, `W007` |  |
| PASS | `validation` | `1.1/bad/E040_wrong_head_format` | `E008`, `E010`, `E036`, `E040`, `E046` |  |
| PASS | `validation` | `1.1/bad/E040_wrong_version_in_version_dir` | `E040` |  |
| PASS | `validation` | `1.1/bad/E041_no_manifest` | `E041`, `W007` |  |
| PASS | `validation` | `1.1/bad/E046_root_not_most_recent` | `E010`, `E046` |  |
| PASS | `validation` | `1.1/bad/E049_E050_E054_bad_version_block_values` | `E049`, `E050`, `E054`, `E064`, `E094`, `E107`, `W007` |  |
| PASS | `validation` | `1.1/bad/E049_created_no_timezone` | `E049`, `E064` |  |
| PASS | `validation` | `1.1/bad/E049_created_not_to_seconds` | `E049`, `E064` |  |
| PASS | `validation` | `1.1/bad/E050_manifest_digest_wrong_case` |  | classification exception: OCFL Base16 digests are case-insensitive |
| PASS | `validation` | `1.1/bad/E050_state_digest_not_in_manifest` | `E050` |  |
| PASS | `validation` | `1.1/bad/E053_E052_invalid_logical_paths` | `E052`, `E053` |  |
| PASS | `validation` | `1.1/bad/E058_no_sidecar` | `E058` |  |
| PASS | `validation` | `1.1/bad/E060_E064_root_inventory_digest_mismatch` | `E060`, `E064`, `W011` |  |
| PASS | `validation` | `1.1/bad/E060_version_inventory_digest_mismatch` | `E060` |  |
| PASS | `validation` | `1.1/bad/E061_invalid_sidecar` | `E061` |  |
| PASS | `validation` | `1.1/bad/E063_no_inv` | `E063` |  |
| PASS | `validation` | `1.1/bad/E064_different_root_and_latest_inventories` | `E064` |  |
| PASS | `validation` | `1.1/bad/E066_E092_old_manifest_digest_incorrect` | `E066`, `E092` |  |
| PASS | `validation` | `1.1/bad/E066_algorithm_change_state_mismatch` | `E066`, `W004` |  |
| PASS | `validation` | `1.1/bad/E066_inconsistent_version_state` | `E066` |  |
| PASS | `validation` | `1.1/bad/E067_file_in_extensions_dir` | `E067`, `W007`, `W013` |  |
| PASS | `validation` | `1.1/bad/E092_E093_content_path_does_not_exist` | `E092`, `E093` |  |
| PASS | `validation` | `1.1/bad/E092_algorithm_change_incorrect_digest` | `E066`, `E092`, `W004` |  |
| PASS | `validation` | `1.1/bad/E092_content_file_digest_mismatch` | `E092` |  |
| PASS | `validation` | `1.1/bad/E093_fixity_digest_mismatch` | `E093` |  |
| PASS | `validation` | `1.1/bad/E095_conflicting_logical_paths` | `E095` |  |
| PASS | `validation` | `1.1/bad/E095_non_unique_logical_paths` | `E095` |  |
| PASS | `validation` | `1.1/bad/E096_manifest_duplicate_digests` | `E096`, `E101` |  |
| PASS | `validation` | `1.1/bad/E097_fixity_duplicate_digests` | `E097` |  |
| PASS | `validation` | `1.1/bad/E100_E099_fixity_invalid_content_paths` | `E023`, `E092`, `E093`, `E099`, `E100` |  |
| PASS | `validation` | `1.1/bad/E100_E099_manifest_invalid_content_paths` | `E023`, `E092`, `E099`, `E100` |  |
| PASS | `validation` | `1.1/bad/E101_non_unique_content_paths` | `E101` |  |
| PASS | `validation` | `1.1/bad/E103_older_spec_v2` | `E000`, `E103` |  |
| PASS | `validation` | `1.1/bad/E107_file_in_manifest_not_used` | `E107`, `W007`, `W009` |  |
| PASS | `validation` | `1.1/good/diff_files_same_md5` |  |  |
| PASS | `validation` | `1.1/good/minimal_content_dir_called_stuff` |  |  |
| PASS | `validation` | `1.1/good/minimal_logs_directory_one_log_file` |  |  |
| PASS | `validation` | `1.1/good/minimal_mixed_digests` |  |  |
| PASS | `validation` | `1.1/good/minimal_no_content` |  |  |
| PASS | `validation` | `1.1/good/minimal_one_version_one_file` |  |  |
| PASS | `validation` | `1.1/good/minimal_uppercase_digests` |  |  |
| PASS | `validation` | `1.1/good/ocfl_object_all_fixity_digests` |  |  |
| PASS | `validation` | `1.1/good/spec-ex-full` |  |  |
| PASS | `validation` | `1.1/good/updates_all_actions` |  |  |
| PASS | `validation` | `1.1/good/updates_three_versions_one_file` |  |  |
| PASS | `validation` | `1.1/warn/W001_W004_W005_zero_padded_versions` | `W001`, `W004`, `W005` |  |
| PASS | `validation` | `1.1/warn/W001_zero_padded_versions` | `W001` |  |
| PASS | `validation` | `1.1/warn/W002_extra_dir_in_version_dir` | `W002` |  |
| PASS | `validation` | `1.1/warn/W004_uses_sha256` | `W004` |  |
| PASS | `validation` | `1.1/warn/W004_versions_diff_digests` | `W004` |  |
| PASS | `validation` | `1.1/warn/W005_id_not_uri` | `W005` |  |
| PASS | `validation` | `1.1/warn/W007_no_message_or_user` | `W007` |  |
| PASS | `validation` | `1.1/warn/W008_user_no_address` | `W008` |  |
| PASS | `validation` | `1.1/warn/W009_user_address_not_uri` | `W009` |  |
| PASS | `validation` | `1.1/warn/W010_no_version_inventory` | `W010` |  |
| PASS | `validation` | `1.1/warn/W011_version_inv_diff_metadata` | `W011` |  |
| PASS | `validation` | `1.1/warn/W013_unregistered_extension` | `W013` |  |
| PASS | `content/create-and-extract` | `1.0/content/cf1` |  |  |
| PASS | `content/create-and-extract` | `1.0/content/cf2` |  |  |
| PASS | `content/create-and-extract` | `1.0/content/cf3` |  |  |
| PASS | `content/create-and-extract` | `1.0/content/cf4` |  |  |
| PASS | `content/create-and-extract` | `1.0/content/spec-ex-diff-paths` |  |  |
| PASS | `content/create-and-extract` | `1.0/content/spec-ex-full` |  |  |
| PASS | `content/reference-extract` | `1.0/content/spec-ex-full` |  |  |
| PASS | `content/create-and-extract` | `1.0/content/spec-ex-minimal` |  |  |
| PASS | `content/create-and-extract` | `1.1/content/cf1` |  |  |
| PASS | `content/create-and-extract` | `1.1/content/cf2` |  |  |
| PASS | `content/create-and-extract` | `1.1/content/cf3` |  |  |
| PASS | `content/create-and-extract` | `1.1/content/cf4` |  |  |
| PASS | `content/create-and-extract` | `1.1/content/spec-ex-diff-paths` |  |  |
| PASS | `content/create-and-extract` | `1.1/content/spec-ex-full` |  |  |
| PASS | `content/reference-extract` | `1.1/content/spec-ex-full` |  |  |
| PASS | `content/create-and-extract` | `1.1/content/spec-ex-minimal` |  |  |
