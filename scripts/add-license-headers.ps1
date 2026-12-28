<#
.SYNOPSIS
    Applies the standard Apache 2.0 license header and copyright notice to all Go source files.
.DESCRIPTION
    Scans the repository for all .go files (excluding dist/, vendor/, and hidden directories),
    skips generated files ("// Code generated ... DO NOT EDIT."), and ensures the Apache 2.0
    license header is present with a trailing blank line (required before //go:build and package).
#>

[CmdletBinding()]
param(
    [string]$RootDir = ""
)

if (-not $RootDir) {
    if ($PSScriptRoot) {
        $RootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
    } else {
        $RootDir = (Get-Location).Path
    }
}

$header = @"
// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

"@

# Normalize header to LF line endings with a single trailing blank line
# (PowerShell here-strings omit the newline immediately before the closing "@)
$headerLf = ($header -replace "`r`n", "`n").TrimEnd("`n") + "`n`n"
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)

$goFiles = Get-ChildItem -Path $RootDir -Filter "*.go" -Recurse | Where-Object {
    $_.FullName -notmatch '[\\/](dist|vendor|\.git|\.idea)[\\/]'
}

$updatedCount = 0
$skippedGeneratedCount = 0
$unchangedCount = 0

foreach ($file in $goFiles) {
    $rawBytes = [System.IO.File]::ReadAllBytes($file.FullName)
    $content = [System.Text.Encoding]::UTF8.GetString($rawBytes)

    # Skip generated Go files
    if ($content -match '(?m)^// Code generated .* DO NOT EDIT\.$') {
        $skippedGeneratedCount++
        continue
    }

    $contentLf = $content -replace "`r`n", "`n"

    # Strip any existing leading license header block (// or /* ... */) if present,
    # without swallowing subsequent //go:build tags or package doc comments
    $stripped = $contentLf
    if ($stripped -match '(?s)^// Copyright [^\n]*\n(?://[^\n]*\n)*?// limitations under the License\.\n*') {
        $stripped = $stripped.Substring($Matches[0].Length)
    } elseif ($stripped -match '^/\*[\s\S]*?Licensed under the Apache License[\s\S]*?\*/\n*') {
        $stripped = $stripped -replace '^/\*[\s\S]*?Licensed under the Apache License[\s\S]*?\*/\n*', ''
    }

    # Ensure there are no extra leading newlines between header and file content
    $stripped = $stripped.TrimStart("`r`n")

    $newContent = $headerLf + $stripped

    if ($newContent -ceq $content) {
        $unchangedCount++
        continue
    }

    $newBytes = $utf8NoBom.GetBytes($newContent)
    [System.IO.File]::WriteAllBytes($file.FullName, $newBytes)
    $updatedCount++
}

Write-Host "`nLicense header application completed." -ForegroundColor Cyan
Write-Host "Updated files: $updatedCount" -ForegroundColor Green
Write-Host "Unchanged files: $unchangedCount" -ForegroundColor Gray
Write-Host "Skipped generated files: $skippedGeneratedCount" -ForegroundColor Yellow
