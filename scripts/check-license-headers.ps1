<#
.SYNOPSIS
    Checks whether all Go source files contain the Apache 2.0 license header.
.DESCRIPTION
    Scans all .go files (excluding dist/, vendor/, and hidden directories), skips generated
    files ("// Code generated ... DO NOT EDIT."), and exits with code 1 if any file is
    missing the header.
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

$expectedCopyright = "Copyright 2022-2026 University Library Basel"

$goFiles = Get-ChildItem -Path $RootDir -Filter "*.go" -Recurse | Where-Object {
    $_.FullName -notmatch '[\\/](dist|vendor|\.git|\.idea)[\\/]'
}

$missing = @()
$checkedCount = 0
$skippedGeneratedCount = 0

foreach ($file in $goFiles) {
    $rawBytes = [System.IO.File]::ReadAllBytes($file.FullName)
    $content = [System.Text.Encoding]::UTF8.GetString($rawBytes)

    # Skip generated Go files
    if ($content -match '(?m)^// Code generated .* DO NOT EDIT\.$') {
        $skippedGeneratedCount++
        continue
    }

    $checkedCount++

    if (-not ($content -match 'Licensed under the Apache License' -and $content.Contains($expectedCopyright))) {
        $missing += $file.FullName.Substring($RootDir.Length + 1)
    }
}

if ($missing.Count -gt 0) {
    Write-Host "The following $($missing.Count) file(s) are missing the license header:" -ForegroundColor Red
    $missing | ForEach-Object { Write-Host " - $_" -ForegroundColor Red }
    exit 1
} else {
    Write-Host "All $checkedCount Go files have valid license headers (skipped $skippedGeneratedCount generated file(s))." -ForegroundColor Green
    exit 0
}
