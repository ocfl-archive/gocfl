param(
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA 'Programs\gocfl'),
    [string]$Msys2Root = 'C:\msys64',
    [switch]$SkipModules,
    [switch]$SkipDeps,
    [switch]$NoPath
)

$ErrorActionPreference = 'Stop'

function Fail($msg) {
    [Console]::Error.WriteLine("Error: $msg")
    exit 1
}

function Test-CommandExists($name) {
    return [bool](Get-Command $name -ErrorAction SilentlyContinue)
}

function Add-ToSessionPath($dir) {
    $norm = $dir.TrimEnd('\')
    $parts = $env:PATH -split ';' | Where-Object { $_ } | ForEach-Object { $_.TrimEnd('\') }
    if ($parts -notcontains $norm) {
        $env:PATH = "$dir;$env:PATH"
    }
}

function Install-WithWinget($id, $label) {
    if (-not (Test-CommandExists 'winget')) {
        Fail "$label fehlt und 'winget' ist nicht verfuegbar. Bitte manuell installieren."
    }
    Write-Host "=== Installiere $label via winget ($id) ==="
    & winget install --id $id --exact --accept-package-agreements --accept-source-agreements
    if ($LASTEXITCODE -ne 0) {
        Fail "winget install $id fehlgeschlagen (Exit-Code $LASTEXITCODE)."
    }
}

function Get-RepoRoot {
    $candidate = Split-Path -Parent $PSScriptRoot
    if (Test-Path -LiteralPath (Join-Path $candidate 'gocfl-cli\gocfl')) {
        return (Resolve-Path -LiteralPath $candidate).Path
    }
    $gitRoot = git rev-parse --show-toplevel 2>$null
    if ($LASTEXITCODE -eq 0 -and $gitRoot) {
        $gitRoot = $gitRoot.Trim()
        if (Test-Path -LiteralPath (Join-Path $gitRoot 'gocfl-cli\gocfl')) {
            return $gitRoot
        }
    }
    Fail "Repository-Wurzelverzeichnis mit 'gocfl-cli\gocfl' konnte nicht gefunden werden."
}

$repoRoot = Get-RepoRoot
$ucrtBin = Join-Path $Msys2Root 'ucrt64\bin'
$msysBash = Join-Path $Msys2Root 'usr\bin\bash.exe'

# 1. Go pruefen / ggf. installieren
if (-not (Test-CommandExists 'go')) {
    if ($SkipDeps) {
        Fail "Go wurde nicht im PATH gefunden (-SkipDeps aktiv)."
    }
    Install-WithWinget 'GoLang.Go' 'Go'
    Add-ToSessionPath 'C:\Program Files\Go\bin'
    if (-not (Test-CommandExists 'go')) {
        Fail "Go wurde installiert, ist aber noch nicht im PATH. Bitte Terminal neu starten und erneut ausfuehren."
    }
}

# 2. MSYS2 / UCRT64-Toolchain pruefen / ggf. installieren
if (-not (Test-Path -LiteralPath $msysBash)) {
    if ($SkipDeps) {
        Fail "MSYS2 wurde unter '$Msys2Root' nicht gefunden (-SkipDeps aktiv)."
    }
    Install-WithWinget 'MSYS2.MSYS2' 'MSYS2'
    if (-not (Test-Path -LiteralPath $msysBash)) {
        Fail "MSYS2 wurde installiert, aber '$msysBash' wurde nicht gefunden. Ggf. -Msys2Root angeben."
    }
}

if (Test-Path -LiteralPath $ucrtBin) {
    Add-ToSessionPath $ucrtBin
}

# 3. gcc, pkg-config, objdump und libvips pruefen / ggf. per pacman installieren
$needVipsPackages = $false
foreach ($cmd in @('gcc', 'pkg-config', 'objdump')) {
    if (-not (Test-CommandExists $cmd)) {
        $needVipsPackages = $true
        break
    }
}
if (-not $needVipsPackages) {
    & pkg-config --exists vips 2>$null
    if ($LASTEXITCODE -ne 0) {
        $needVipsPackages = $true
    }
}

if ($needVipsPackages) {
    if ($SkipDeps) {
        Fail "gcc, pkg-config, objdump oder libvips fehlen (-SkipDeps aktiv)."
    }
    Write-Host "=== Installiere MSYS2 UCRT64 Build-Abhaengigkeiten und libvips ==="
    $packages = 'mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-pkgconf mingw-w64-ucrt-x86_64-binutils mingw-w64-ucrt-x86_64-libvips'
    & $msysBash -lc "pacman -S --needed --noconfirm $packages"
    if ($LASTEXITCODE -ne 0) {
        Fail "pacman-Installation fehlgeschlagen (Exit-Code $LASTEXITCODE)."
    }
    Add-ToSessionPath $ucrtBin
}

foreach ($cmd in @('gcc', 'pkg-config', 'objdump')) {
    if (-not (Test-CommandExists $cmd)) {
        Fail "'$cmd' wurde nicht im PATH gefunden."
    }
}

$rawPrefix = (& pkg-config --variable=prefix vips 2>$null)
if ($LASTEXITCODE -ne 0 -or -not $rawPrefix) {
    Fail "pkg-config konnte 'vips' nicht finden."
}
$prefix = (Resolve-Path -LiteralPath $rawPrefix.Trim()).Path
$binDir = Join-Path $prefix 'bin'
$vipsVersion = (& pkg-config --modversion vips).Trim()

# 4. Zielverzeichnis vorbereiten und gocfl bauen
$targetDir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallDir)
New-Item -ItemType Directory -Path $targetDir -Force | Out-Null
$exePath = Join-Path $targetDir 'gocfl.exe'

$os = (go env GOOS).Trim()
$arch = (go env GOARCH).Trim()
Write-Host "=== Baue gocfl ($os/$arch, govips, libvips $vipsVersion) ==="

$oldCgo = $env:CGO_ENABLED
$env:CGO_ENABLED = '1'
Push-Location (Join-Path $repoRoot 'gocfl-cli')
try {
    & go build -tags=govips '-ldflags=-s -w' -o $exePath ./gocfl
    if ($LASTEXITCODE -ne 0) {
        Fail "go build fehlgeschlagen (Exit-Code $LASTEXITCODE)."
    }
} finally {
    Pop-Location
    if ($null -eq $oldCgo) {
        Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
    } else {
        $env:CGO_ENABLED = $oldCgo
    }
}

# 5. Optionale vips-Module und benoetigte DLLs kopieren
$startFiles = @($exePath)
if (-not $SkipModules) {
    $modDir = Get-ChildItem -LiteralPath (Join-Path $prefix 'lib') -Directory -Filter 'vips-modules-*' -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($modDir) {
        Write-Host "=== Kopiere vips-Module ($($modDir.Name)) ==="
        $modDest = Join-Path (Join-Path $targetDir 'lib') $modDir.Name
        New-Item -ItemType Directory -Path $modDest -Force | Out-Null
        $mods = Get-ChildItem -LiteralPath $modDir.FullName -Filter '*.dll'
        foreach ($m in $mods) {
            Copy-Item -LiteralPath $m.FullName -Destination $modDest -Force
            $startFiles += $m.FullName
        }
    }
}

Write-Host "=== Sammle und kopiere benoetigte DLLs aus $binDir ==="
$visited = [System.Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
$queue = [System.Collections.Generic.Queue[string]]::new()
foreach ($f in $startFiles) { $queue.Enqueue($f) }
while ($queue.Count -gt 0) {
    $cur = $queue.Dequeue()
    foreach ($line in (objdump -p $cur 2>$null)) {
        if ($line -match 'DLL Name:\s*(.+)$') {
            $name = $Matches[1].Trim()
            $cand = Join-Path $binDir $name
            if ((Test-Path -LiteralPath $cand) -and $visited.Add($name)) {
                $queue.Enqueue($cand)
            }
        }
    }
}

foreach ($dll in $visited) {
    Copy-Item -LiteralPath (Join-Path $binDir $dll) -Destination $targetDir -Force
}
Write-Host "Kopierte DLLs: $($visited.Count)"

# 6. Zielverzeichnis in den Benutzer-PATH aufnehmen
if (-not $NoPath) {
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if ($null -eq $userPath) { $userPath = '' }
    $normTarget = $targetDir.TrimEnd('\')
    $existing = $userPath -split ';' | Where-Object { $_ } | ForEach-Object { $_.TrimEnd('\') }
    if ($existing -notcontains $normTarget) {
        $newUserPath = if ($userPath) { "$($userPath.TrimEnd(';'));$targetDir" } else { $targetDir }
        [Environment]::SetEnvironmentVariable('Path', $newUserPath, 'User')
        Write-Host "=== '$targetDir' wurde zum Benutzer-PATH hinzugefuegt ==="
    } else {
        Write-Host "=== '$targetDir' ist bereits im Benutzer-PATH ==="
    }
    Add-ToSessionPath $targetDir
}

# 7. Installation pruefen
Write-Host "=== Pruefe Installation ==="
& $exePath version
if ($LASTEXITCODE -ne 0) {
    Fail "Die installierte Binary '$exePath' konnte nicht ausgefuehrt werden (Exit-Code $LASTEXITCODE)."
}

Write-Host ""
Write-Host "Fertig! gocfl (mit libvips $vipsVersion) wurde installiert nach: $targetDir"
if (-not $NoPath) {
    Write-Host "Hinweis: Oeffne ggf. ein neues Terminal, damit der aktualisierte PATH aktiv ist."
}
