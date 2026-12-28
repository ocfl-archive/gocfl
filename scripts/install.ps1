param(
    [string]$Version = 'latest',
    [string]$Msys2Root = 'C:\msys64',
    [switch]$SkipDeps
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

# 3. gcc, pkg-config und libvips pruefen / ggf. per pacman installieren
$needVipsPackages = $false
foreach ($cmd in @('gcc', 'pkg-config')) {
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
        Fail "gcc, pkg-config oder libvips fehlen (-SkipDeps aktiv)."
    }
    Write-Host "=== Installiere MSYS2 UCRT64 Build-Abhaengigkeiten und libvips ==="
    $packages = 'mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-pkgconf mingw-w64-ucrt-x86_64-libvips'
    & $msysBash -lc "pacman -S --needed --noconfirm $packages"
    if ($LASTEXITCODE -ne 0) {
        Fail "pacman-Installation fehlgeschlagen (Exit-Code $LASTEXITCODE)."
    }
    Add-ToSessionPath $ucrtBin
}

foreach ($cmd in @('gcc', 'pkg-config')) {
    if (-not (Test-CommandExists $cmd)) {
        Fail "'$cmd' wurde nicht im PATH gefunden."
    }
}

& pkg-config --exists vips 2>$null
if ($LASTEXITCODE -ne 0) {
    Fail "pkg-config konnte 'vips' nicht finden."
}

# 4. gocfl per go install (mit govips) installieren
$pkg = "github.com/ocfl-archive/gocfl/gocfl-cli/v4/gocfl@$Version"
Write-Host "=== Installiere $pkg (CGO_ENABLED=1, -tags=govips) ==="

$oldCgo = $env:CGO_ENABLED
$oldPrivate = $env:GOPRIVATE
$env:CGO_ENABLED = '1'
if ($oldPrivate) {
    if ($oldPrivate -notmatch 'github\.com/ocfl-archive/gocfl') {
        $env:GOPRIVATE = "$oldPrivate,github.com/ocfl-archive/gocfl"
    }
} else {
    $env:GOPRIVATE = 'github.com/ocfl-archive/gocfl'
}
try {
    & go install -tags=govips '-ldflags=-s -w' $pkg
    if ($LASTEXITCODE -ne 0) {
        Fail "go install fehlgeschlagen (Exit-Code $LASTEXITCODE)."
    }
} finally {
    if ($null -eq $oldCgo) {
        Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
    } else {
        $env:CGO_ENABLED = $oldCgo
    }
    if ($null -eq $oldPrivate) {
        Remove-Item Env:GOPRIVATE -ErrorAction SilentlyContinue
    } else {
        $env:GOPRIVATE = $oldPrivate
    }
}

$gobin = (go env GOBIN).Trim()
if (-not $gobin) {
    $gobin = Join-Path (go env GOPATH).Trim() 'bin'
}
Write-Host "Fertig! gocfl wurde installiert nach: $gobin"
Write-Host "Hinweis: '$ucrtBin' muss zur Laufzeit im PATH liegen, damit die libvips-DLLs gefunden werden."
