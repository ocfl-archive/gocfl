param(
    [switch]$Push
)

$ErrorActionPreference = 'Stop'

function Fail($msg) {
    [Console]::Error.WriteLine("Error: $msg")
    exit 1
}

function Invoke-Git {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$GitArgs)
    & git @GitArgs
    if ($LASTEXITCODE -ne 0) {
        Fail "git $($GitArgs -join ' ') failed with exit code $LASTEXITCODE"
    }
}

function Get-LatestTag($mod) {
    $t = git tag -l "$mod/v*" --sort=-v:refname | Select-Object -First 1
    if ($t) { return ($t -replace "^$([regex]::Escape($mod))/", '') }
    return ''
}

function Get-NextPatchVersion($ver) {
    if (-not $ver) { return 'v0.0.1' }
    if ($ver -notmatch '^v(\d+)\.(\d+)\.(\d+)$') {
        Fail "Cannot auto-bump non-standard version '$ver'. Expected format vX.Y.Z."
    }
    $major = [int]$Matches[1]
    $minor = [int]$Matches[2]
    $patch = [int]$Matches[3] + 1
    return "v$major.$minor.$patch"
}

function Get-ModuleRequire($mod, $dep) {
    $goModPath = Join-Path $mod 'go.mod'
    $pat = "github\.com/ocfl-archive/gocfl/$([regex]::Escape($dep))\s+(\S+)"
    foreach ($line in (Get-Content -LiteralPath $goModPath)) {
        if ($line -match $pat) {
            return $Matches[1]
        }
    }
    return ''
}

function Has-ModuleCommits($mod, $tag, $excludes) {
    if (-not $tag) { return $true }
    $pathspecs = @($mod)
    foreach ($ex in $excludes) {
        $pathspecs += ":(exclude)$ex"
    }
    $log = git log --oneline "$mod/$tag..HEAD" -- @pathspecs
    if ($LASTEXITCODE -ne 0) {
        Fail "git log failed for $mod since $mod/$tag"
    }
    return [bool]$log
}

function Invoke-GoNoWork {
    param(
        [string]$Dir,
        [string[]]$GoArgs
    )
    $oldWork = $env:GOWORK
    $oldPrivate = $env:GOPRIVATE
    $env:GOWORK = 'off'
    if ($oldPrivate) {
        if ($oldPrivate -notmatch 'github\.com/ocfl-archive/gocfl') {
            $env:GOPRIVATE = "$oldPrivate,github.com/ocfl-archive/gocfl"
        }
    } else {
        $env:GOPRIVATE = 'github.com/ocfl-archive/gocfl'
    }
    Push-Location $Dir
    try {
        & go @GoArgs
        if ($LASTEXITCODE -ne 0) {
            Fail "go $($GoArgs -join ' ') failed in $Dir with exit code $LASTEXITCODE"
        }
    } finally {
        Pop-Location
        if ($null -eq $oldWork) {
            Remove-Item Env:GOWORK -ErrorAction SilentlyContinue
        } else {
            $env:GOWORK = $oldWork
        }
        if ($null -eq $oldPrivate) {
            Remove-Item Env:GOPRIVATE -ErrorAction SilentlyContinue
        } else {
            $env:GOPRIVATE = $oldPrivate
        }
    }
}

$repoRoot = (git rev-parse --show-toplevel).Trim()
if ($LASTEXITCODE -ne 0 -or -not $repoRoot) {
    Fail 'Not inside a git repository.'
}

Set-Location -LiteralPath $repoRoot

$dirty = git status --porcelain --untracked-files=no
if ($dirty) {
    [Console]::Error.WriteLine('Error: Working tree has uncommitted changes to tracked files:')
    foreach ($line in @($dirty)) {
        [Console]::Error.WriteLine("  $line")
    }
    Fail "Please commit or stash these changes before running scripts/auto-tag.ps1."
}

$modules = @(
    @{ Name = 'gocfl-core'; Deps = @(); Excludes = @() },
    @{ Name = 'gocfl-extensions'; Deps = @('gocfl-core'); Excludes = @('gocfl-extensions/govips') },
    @{ Name = 'gocfl-extensions/govips'; Deps = @('gocfl-core', 'gocfl-extensions'); Excludes = @() },
    @{ Name = 'gocfl-cli'; Deps = @('gocfl-core', 'gocfl-extensions', 'gocfl-extensions/govips'); Excludes = @() }
)

$upstream = (git rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>$null)
$pushRef = 'HEAD'
if ($LASTEXITCODE -eq 0 -and $upstream -and $upstream.Trim().StartsWith('origin/')) {
    $pushRef = "HEAD:$($upstream.Trim() -replace '^origin/', '')"
}

$createdTags = @()
$unpushedTags = @()
$committed = $false
$unpushedCommit = $false

foreach ($m in $modules) {
    $mod = $m.Name
    $currentTag = Get-LatestTag $mod
    $hasCommits = Has-ModuleCommits $mod $currentTag $m.Excludes

    $outdatedDeps = @()
    foreach ($dep in $m.Deps) {
        $want = Get-LatestTag $dep
        if (-not $want) { continue }
        $have = Get-ModuleRequire $mod $dep
        if ($have -and $have -ne $want) {
            $outdatedDeps += @{ Dep = $dep; Have = $have; Want = $want }
        }
    }

    if (-not $hasCommits -and $outdatedDeps.Count -eq 0) {
        Write-Host "${mod}: up to date ($currentTag)"
        continue
    }

    $nextTag = Get-NextPatchVersion $currentTag
    $reasons = @()
    if ($hasCommits) { $reasons += "commits since $currentTag" }
    if ($outdatedDeps.Count -gt 0) {
        $depList = ($outdatedDeps | ForEach-Object { "$($_.Dep) $($_.Have)->$($_.Want)" }) -join ', '
        $reasons += "deps outdated ($depList)"
    }
    Write-Host "=== ${mod}: $currentTag -> $nextTag [$($reasons -join '; ')] ==="

    $needsUnpushedDep = $false
    if ($outdatedDeps.Count -gt 0) {
        $updates = @()
        foreach ($d in $outdatedDeps) {
            $depFullTag = "$($d.Dep)/$($d.Want)"
            if ($unpushedTags -contains $depFullTag) {
                $needsUnpushedDep = $true
            }
            $depPath = "github.com/ocfl-archive/gocfl/$($d.Dep)"
            Write-Host "  ${mod}: require $($d.Dep) $($d.Want)"
            Push-Location $mod
            try {
                go mod edit "-require=$depPath@$($d.Want)"
                if ($LASTEXITCODE -ne 0) { Fail "go mod edit failed in $mod" }
            } finally {
                Pop-Location
            }
            $updates += "$($d.Dep) $($d.Want)"
        }

        if ($needsUnpushedDep) {
            Write-Host "  ${mod}: skipping go mod tidy (upstream tag not pushed yet; re-run with -Push to resolve and tidy)"
        } else {
            Write-Host "  ${mod}: running go mod tidy (GOWORK=off)"
            Invoke-GoNoWork -Dir $mod -GoArgs @('mod', 'tidy')
        }

        git diff --quiet -- "$mod/go.mod" "$mod/go.sum"
        if ($LASTEXITCODE -ne 0) {
            $msg = "chore($mod): require $($updates -join ', ')"
            Invoke-Git add "$mod/go.mod" "$mod/go.sum"
            Invoke-Git commit -m $msg
            $committed = $true
            $unpushedCommit = $true
        }
    }

    if ($mod -eq 'gocfl-cli' -and -not $needsUnpushedDep) {
        Write-Host '  gocfl-cli: verifying build with GOWORK=off'
        $tmp = [System.IO.Path]::GetTempFileName()
        try {
            Invoke-GoNoWork -Dir $mod -GoArgs @('build', '-o', $tmp, './gocfl')
        } finally {
            if (Test-Path -LiteralPath $tmp) {
                Remove-Item -LiteralPath $tmp -Force
            }
        }
    }

    $fullTag = "$mod/$nextTag"
    Write-Host "  Tagging $fullTag"
    Invoke-Git tag -a $fullTag -m "$mod $nextTag"
    $createdTags += $fullTag

    if ($Push) {
        $stepTargets = @()
        if ($unpushedCommit) { $stepTargets += $pushRef }
        $stepTargets += $fullTag
        Write-Host "  Pushing: git push origin $($stepTargets -join ' ')"
        Invoke-Git push origin @stepTargets
        $unpushedCommit = $false
    } else {
        $unpushedTags += $fullTag
    }
}

Write-Host ''
if ($createdTags.Count -eq 0) {
    Write-Host 'Everything up to date. No new tags created.'
    exit 0
}

Write-Host "Created tags: $($createdTags -join ', ')"
if (-not $Push) {
    $pushTargets = @()
    if ($committed) { $pushTargets += $pushRef }
    $pushTargets += $createdTags
    Write-Host "Push with: git push origin $($pushTargets -join ' ')"
}
