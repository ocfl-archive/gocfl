# Repository Scripts

This directory contains utility scripts for maintaining the `gocfl` codebase.

## License Header Management

- **`add-license-headers.ps1`**: Applies the standard Apache 2.0 license header with copyright notice `Copyright 2022-2026 University Library Basel` to all Go source files across all modules. Generated files (`// Code generated ... DO NOT EDIT.`) as well as `dist/`, `vendor/`, `.git/`, and `.idea/` are skipped. A blank line is kept after the header so `//go:build` constraints remain valid and the header is not treated as a package doc comment.
  ```powershell
  .\scripts\add-license-headers.ps1
  ```

- **`check-license-headers.ps1`**: Verifies that all non-generated Go source files contain the required license and copyright header. Useful in CI/CD pipelines.
  ```powershell
  .\scripts\check-license-headers.ps1
  ```

## Installation

- **`install.ps1`**: Checks/installs Go, MSYS2/UCRT64, and `libvips` (via `winget` and `pacman`), then installs `gocfl` with `govips` support using `go install` (`CGO_ENABLED=1`, `-tags=govips`).
  ```powershell
  .\scripts\install.ps1
  ```
  Optional parameters: `-Version <tag|latest>`, `-Msys2Root <path>` (default `C:\msys64`), `-SkipDeps`.
