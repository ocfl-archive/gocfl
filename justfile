# CLI helpers

set shell := ["bash", "-uc"]
set windows-shell := ["powershell.exe", "-NoLogo", "-NoProfile", "-Command"]

# get help
help:
  @just -l

# fix imports
imports:
  goimports -w ./gocfl-core ./gocfl-extensions ./gocfl-cli

# run tests
test:
  go test ./gocfl-core/... ./gocfl-extensions/... ./gocfl-cli/...

# run tests with coverage (requires version alignment)
test-cov:
  go test -coverprofile=coverage.out ./gocfl-core/... ./gocfl-extensions/... ./gocfl-cli/...

# clear test cache
rm-test-cache:
  go clean -testcache

# docs
docs:
  godoc -http=localhost:6060

# init-submodules
init-sub:
  git submodule update --init --recursive

# sync internal submodule versions in go.mod from latest git tags
[unix]
sync-deps:
  @set -e; \
  CORE_TAG=$(git tag -l 'gocfl-core/v*' --sort=-v:refname | head -n1 | sed 's|^gocfl-core/||'); \
  if [ -n "$CORE_TAG" ]; then \
    echo "gocfl-core -> $CORE_TAG"; \
    (cd gocfl-extensions && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core/v4@${CORE_TAG}"); \
    (cd gocfl-extensions/govips && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core/v4@${CORE_TAG}"); \
    (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core/v4@${CORE_TAG}"); \
  else \
    echo "gocfl-core: no tag found (skipped)"; \
  fi; \
  EXT_TAG=$(git tag -l 'gocfl-extensions/v*' --sort=-v:refname | head -n1 | sed 's|^gocfl-extensions/||'); \
  if [ -n "$EXT_TAG" ]; then \
    echo "gocfl-extensions -> $EXT_TAG"; \
    (cd gocfl-extensions/govips && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions/v4@${EXT_TAG}"); \
    (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions/v4@${EXT_TAG}"); \
  else \
    echo "gocfl-extensions: no tag found (skipped)"; \
  fi; \
  GOVIPS_TAG=$(git tag -l 'gocfl-extensions/govips/v*' --sort=-v:refname | head -n1 | sed 's|^gocfl-extensions/govips/||'); \
  if [ -n "$GOVIPS_TAG" ]; then \
    echo "gocfl-extensions/govips -> $GOVIPS_TAG"; \
    (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4@${GOVIPS_TAG}"); \
  else \
    echo "gocfl-extensions/govips: no tag found (skipped)"; \
  fi

# sync internal submodule versions in go.mod from latest git tags
[windows]
sync-deps:
  @$ErrorActionPreference = 'Stop'; \
  $coreTag = (git tag -l 'gocfl-core/v*' --sort=-v:refname | Select-Object -First 1) -replace '^gocfl-core/', ''; \
  if ($coreTag) { \
    Write-Host "gocfl-core -> $coreTag"; \
    Push-Location gocfl-extensions; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-core/v4@$coreTag" } finally { Pop-Location }; \
    Push-Location gocfl-extensions/govips; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-core/v4@$coreTag" } finally { Pop-Location }; \
    Push-Location gocfl-cli; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-core/v4@$coreTag" } finally { Pop-Location }; \
  } else { \
    Write-Host 'gocfl-core: no tag found (skipped)'; \
  }; \
  $extTag = (git tag -l 'gocfl-extensions/v*' --sort=-v:refname | Select-Object -First 1) -replace '^gocfl-extensions/', ''; \
  if ($extTag) { \
    Write-Host "gocfl-extensions -> $extTag"; \
    Push-Location gocfl-extensions/govips; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-extensions/v4@$extTag" } finally { Pop-Location }; \
    Push-Location gocfl-cli; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-extensions/v4@$extTag" } finally { Pop-Location }; \
  } else { \
    Write-Host 'gocfl-extensions: no tag found (skipped)'; \
  }; \
  $govipsTag = (git tag -l 'gocfl-extensions/govips/v*' --sort=-v:refname | Select-Object -First 1) -replace '^gocfl-extensions/govips/', ''; \
  if ($govipsTag) { \
    Write-Host "gocfl-extensions/govips -> $govipsTag"; \
    Push-Location gocfl-cli; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4@$govipsTag" } finally { Pop-Location }; \
  } else { \
    Write-Host 'gocfl-extensions/govips: no tag found (skipped)'; \
  }

# update dependencies and tidy go.mod/go.sum in all submodules
[unix]
update:
  @set -e; \
  for mod in gocfl-core gocfl-extensions gocfl-extensions/govips gocfl-cli; do \
    echo "=== $mod ==="; \
    (cd "$mod" && go get -u ./... && go mod tidy); \
  done

# update dependencies and tidy go.mod/go.sum in all submodules
[windows]
update:
  @$ErrorActionPreference = 'Stop'; \
  foreach ($mod in @('gocfl-core', 'gocfl-extensions', 'gocfl-extensions/govips', 'gocfl-cli')) { \
    Write-Host "=== $mod ==="; \
    Push-Location $mod; \
    try { \
      go get -u ./...; \
      if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; \
      go mod tidy; \
      if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; \
    } finally { Pop-Location }; \
  }

# show latest git tags for all submodules
[unix]
gettag:
  @for mod in gocfl-core gocfl-extensions gocfl-extensions/govips gocfl-cli; do \
    t=$(git tag -l "${mod}/v*" --sort=-v:refname | head -n1 | sed "s|^${mod}/||"); \
    echo "${mod}: ${t:-none}"; \
  done

# show latest git tags for all submodules
[windows]
gettag:
  @foreach ($mod in @('gocfl-core', 'gocfl-extensions', 'gocfl-extensions/govips', 'gocfl-cli')) { \
    $t = git tag -l "$mod/v*" --sort=-v:refname | Select-Object -First 1; \
    if ($t) { $t = $t -replace "^$mod/", '' } else { $t = 'none' }; \
    Write-Host "${mod}: $t"; \
  }

# sync internal deps and tag submodules in order (core -> extensions -> govips -> cli); use 'x' to skip; no args behaves like gettag
[unix]
tag core="" extensions="" govips="" cli="":
  @set -euo pipefail; \
  if [ -z "{{core}}" ] && [ -z "{{extensions}}" ] && [ -z "{{govips}}" ] && [ -z "{{cli}}" ]; then \
    just gettag; \
    exit 0; \
  fi; \
  check() { \
    local name="$1" val="$2" mod="$3"; \
    [[ "$val" =~ ^[xX]$ ]] && return 0; \
    [[ "$val" == v* ]] || { echo "Invalid version '$val' for $name. Use v* (e.g. v0.0.2) or 'x'." >&2; exit 1; }; \
    git rev-parse -q --verify "refs/tags/${mod}/${val}" >/dev/null && { echo "Tag '${mod}/${val}' already exists." >&2; exit 1; }; \
    return 0; \
  }; \
  latest() { git tag -l "$1/v*" --sort=-v:refname | head -n1 | sed "s|^$1/||"; }; \
  warn_outdated() { \
    local mod="$1"; shift; \
    for dep in "$@"; do \
      local want="$(latest "$dep")"; \
      [ -z "$want" ] && continue; \
      local have="$(grep -E "github\\.com/ocfl-archive/gocfl/${dep}/v4[[:space:]]+" "${mod}/go.mod" | awk '{print $2}' | head -n1)"; \
      if [ -n "$have" ] && [ "$have" != "$want" ]; then \
        echo "Warning: ${mod}/go.mod requires ${dep} ${have}, latest tag is ${want} (skipped with 'x')." >&2; \
      fi; \
    done; \
  }; \
  tidy_and_commit() { \
    local mod="$1" msg="$2"; \
    (cd "$mod" && GOWORK=off go mod tidy); \
    if ! git diff --quiet -- "${mod}/go.mod" "${mod}/go.sum"; then \
      git add "${mod}/go.mod" "${mod}/go.sum"; \
      git commit -m "$msg"; \
      committed=1; \
    fi; \
  }; \
  check core "{{core}}" gocfl-core; \
  check extensions "{{extensions}}" gocfl-extensions; \
  check govips "{{govips}}" gocfl-extensions/govips; \
  check cli "{{cli}}" gocfl-cli; \
  if [[ "{{core}}" =~ ^[xX]$ && "{{extensions}}" =~ ^[xX]$ && "{{govips}}" =~ ^[xX]$ && "{{cli}}" =~ ^[xX]$ ]]; then \
    echo "Nothing to release (all arguments are x)."; exit 0; \
  fi; \
  dirty="$(git status --porcelain --untracked-files=no)"; \
  if [ -n "$dirty" ]; then \
    echo "Error: Working tree has uncommitted changes to tracked files:" >&2; \
    printf '  %s\n' "$dirty" | sed '2,$s/^/  /' >&2; \
    echo "Please commit or stash these changes before running 'just tag'." >&2; \
    exit 1; \
  fi; \
  tags=(); committed=0; \
  if [[ ! "{{core}}" =~ ^[xX]$ ]]; then \
    t="gocfl-core/{{core}}"; echo "=== Tagging $t ==="; \
    git tag -a "$t" -m "gocfl-core {{core}}"; tags+=("$t"); \
  fi; \
  if [[ ! "{{extensions}}" =~ ^[xX]$ ]]; then \
    core_tag="$(latest gocfl-core)"; \
    if [ -n "$core_tag" ]; then \
      echo "gocfl-extensions: require gocfl-core $core_tag"; \
      (cd gocfl-extensions && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core/v4@${core_tag}"); \
      tidy_and_commit gocfl-extensions "chore(gocfl-extensions): require gocfl-core ${core_tag}"; \
    fi; \
    t="gocfl-extensions/{{extensions}}"; echo "=== Tagging $t ==="; \
    git tag -a "$t" -m "gocfl-extensions {{extensions}}"; tags+=("$t"); \
  else \
    warn_outdated gocfl-extensions gocfl-core; \
  fi; \
  if [[ ! "{{govips}}" =~ ^[xX]$ ]]; then \
    updates=(); \
    core_tag="$(latest gocfl-core)"; \
    if [ -n "$core_tag" ]; then \
      echo "gocfl-extensions/govips: require gocfl-core $core_tag"; \
      (cd gocfl-extensions/govips && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core/v4@${core_tag}"); \
      updates+=("gocfl-core ${core_tag}"); \
    fi; \
    ext_tag="$(latest gocfl-extensions)"; \
    if [ -n "$ext_tag" ]; then \
      echo "gocfl-extensions/govips: require gocfl-extensions $ext_tag"; \
      (cd gocfl-extensions/govips && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions/v4@${ext_tag}"); \
      updates+=("gocfl-extensions ${ext_tag}"); \
    fi; \
    msg="$(printf '%s, ' "${updates[@]}")"; msg="${msg%, }"; \
    tidy_and_commit gocfl-extensions/govips "chore(gocfl-extensions/govips): require ${msg}"; \
    t="gocfl-extensions/govips/{{govips}}"; echo "=== Tagging $t ==="; \
    git tag -a "$t" -m "gocfl-extensions/govips {{govips}}"; tags+=("$t"); \
  else \
    warn_outdated gocfl-extensions/govips gocfl-core gocfl-extensions; \
  fi; \
  if [[ ! "{{cli}}" =~ ^[xX]$ ]]; then \
    updates=(); \
    core_tag="$(latest gocfl-core)"; \
    if [ -n "$core_tag" ]; then \
      echo "gocfl-cli: require gocfl-core $core_tag"; \
      (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core/v4@${core_tag}"); \
      updates+=("gocfl-core ${core_tag}"); \
    fi; \
    ext_tag="$(latest gocfl-extensions)"; \
    if [ -n "$ext_tag" ]; then \
      echo "gocfl-cli: require gocfl-extensions $ext_tag"; \
      (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions/v4@${ext_tag}"); \
      updates+=("gocfl-extensions ${ext_tag}"); \
    fi; \
    govips_tag="$(latest gocfl-extensions/govips)"; \
    if [ -n "$govips_tag" ]; then \
      echo "gocfl-cli: require gocfl-extensions/govips $govips_tag"; \
      (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4@${govips_tag}"); \
      updates+=("gocfl-extensions/govips ${govips_tag}"); \
    fi; \
    msg="$(printf '%s, ' "${updates[@]}")"; msg="${msg%, }"; \
    tidy_and_commit gocfl-cli "chore(gocfl-cli): require ${msg}"; \
    echo "gocfl-cli: verifying build with GOWORK=off"; \
    (cd gocfl-cli && GOWORK=off go build -o /dev/null ./gocfl); \
    t="gocfl-cli/{{cli}}"; echo "=== Tagging $t ==="; \
    git tag -a "$t" -m "gocfl-cli {{cli}}"; tags+=("$t"); \
  else \
    warn_outdated gocfl-cli gocfl-core gocfl-extensions gocfl-extensions/govips; \
  fi; \
  echo ""; echo "Created tags: ${tags[*]}"; \
  if [ "$committed" -eq 1 ]; then echo "Push with: git push origin HEAD ${tags[*]}"; else echo "Push with: git push origin ${tags[*]}"; fi

# sync internal deps and tag submodules in order (core -> extensions -> govips -> cli); use 'x' to skip; no args behaves like gettag
[windows]
tag core="" extensions="" govips="" cli="":
  @$ErrorActionPreference = 'Stop'; \
  $c = '{{core}}'; $e = '{{extensions}}'; $g = '{{govips}}'; $l = '{{cli}}'; \
  if (-not $c -and -not $e -and -not $g -and -not $l) { just gettag; exit $LASTEXITCODE }; \
  function Fail($msg) { [Console]::Error.WriteLine("Error: $msg"); exit 1 }; \
  function Check($name, $val, $mod) { \
    if ($val -eq 'x' -or $val -eq 'X') { return }; \
    if (-not $val.StartsWith('v')) { Fail "Invalid version '$val' for $name. Use v* (e.g. v0.0.2) or 'x'." }; \
    git rev-parse -q --verify "refs/tags/$mod/$val" *> $null; \
    if ($LASTEXITCODE -eq 0) { Fail "Tag '$mod/$val' already exists." }; \
  }; \
  function Latest($mod) { $t = git tag -l "$mod/v*" --sort=-v:refname | Select-Object -First 1; if ($t) { return ($t -replace "^$mod/", '') }; return '' }; \
  function Require($dir, $path, $ver) { Push-Location $dir; try { go mod edit "-require=$path@$ver"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } } finally { Pop-Location } }; \
  function TidyAndCommit($mod, $msg) { \
    $old = $env:GOWORK; $env:GOWORK = 'off'; \
    Push-Location $mod; \
    try { go mod tidy; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } } \
    finally { Pop-Location; if ($null -eq $old) { Remove-Item Env:GOWORK -ErrorAction SilentlyContinue } else { $env:GOWORK = $old } }; \
    git diff --quiet -- "$mod/go.mod" "$mod/go.sum"; \
    if ($LASTEXITCODE -ne 0) { GitOk add "$mod/go.mod" "$mod/go.sum"; GitOk commit -m $msg; return $true }; \
    return $false; \
  }; \
  function WarnOutdated($mod, $deps) { \
    $lines = Get-Content -LiteralPath "$mod/go.mod"; \
    foreach ($dep in $deps) { \
      $want = Latest $dep; if (-not $want) { continue }; \
      $pat = "github\.com/ocfl-archive/gocfl/$([regex]::Escape($dep))/v4\s+(\S+)"; \
      foreach ($line in $lines) { \
        if ($line -match $pat -and $Matches[1] -ne $want) { \
          [Console]::Error.WriteLine("Warning: $mod/go.mod requires $dep $($Matches[1]), latest tag is $want (skipped with 'x')."); \
          break; \
        }; \
      }; \
    }; \
  }; \
  function GitOk { & git @args; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }; \
  Check 'core' $c 'gocfl-core'; Check 'extensions' $e 'gocfl-extensions'; Check 'govips' $g 'gocfl-extensions/govips'; Check 'cli' $l 'gocfl-cli'; \
  if ($c -in @('x','X') -and $e -in @('x','X') -and $g -in @('x','X') -and $l -in @('x','X')) { Write-Host 'Nothing to release (all arguments are x).'; exit 0 }; \
  $dirty = git status --porcelain --untracked-files=no; \
  if ($dirty) { \
    [Console]::Error.WriteLine('Error: Working tree has uncommitted changes to tracked files:'); \
    foreach ($line in @($dirty)) { [Console]::Error.WriteLine("  $line") }; \
    [Console]::Error.WriteLine("Please commit or stash these changes before running 'just tag'."); \
    exit 1; \
  }; \
  $tags = @(); $committed = $false; \
  if ($c -notin @('x','X')) { \
    $t = "gocfl-core/$c"; Write-Host "=== Tagging $t ==="; \
    GitOk tag -a $t -m "gocfl-core $c"; $tags += $t; \
  }; \
  if ($e -notin @('x','X')) { \
    $coreTag = Latest 'gocfl-core'; \
    if ($coreTag) { \
      Write-Host "gocfl-extensions: require gocfl-core $coreTag"; \
      Require 'gocfl-extensions' 'github.com/ocfl-archive/gocfl/gocfl-core/v4' $coreTag; \
      if (TidyAndCommit 'gocfl-extensions' "chore(gocfl-extensions): require gocfl-core $coreTag") { $committed = $true }; \
    }; \
    $t = "gocfl-extensions/$e"; Write-Host "=== Tagging $t ==="; \
    GitOk tag -a $t -m "gocfl-extensions $e"; $tags += $t; \
  } else { WarnOutdated 'gocfl-extensions' @('gocfl-core') }; \
  if ($g -notin @('x','X')) { \
    $updates = @(); \
    $coreTag = Latest 'gocfl-core'; \
    if ($coreTag) { Write-Host "gocfl-extensions/govips: require gocfl-core $coreTag"; Require 'gocfl-extensions/govips' 'github.com/ocfl-archive/gocfl/gocfl-core/v4' $coreTag; $updates += "gocfl-core $coreTag" }; \
    $extTag = Latest 'gocfl-extensions'; \
    if ($extTag) { Write-Host "gocfl-extensions/govips: require gocfl-extensions $extTag"; Require 'gocfl-extensions/govips' 'github.com/ocfl-archive/gocfl/gocfl-extensions/v4' $extTag; $updates += "gocfl-extensions $extTag" }; \
    $msg = $updates -join ', '; \
    if (TidyAndCommit 'gocfl-extensions/govips' "chore(gocfl-extensions/govips): require $msg") { $committed = $true }; \
    $t = "gocfl-extensions/govips/$g"; Write-Host "=== Tagging $t ==="; \
    GitOk tag -a $t -m "gocfl-extensions/govips $g"; $tags += $t; \
  } else { WarnOutdated 'gocfl-extensions/govips' @('gocfl-core', 'gocfl-extensions') }; \
  if ($l -notin @('x','X')) { \
    $updates = @(); \
    $coreTag = Latest 'gocfl-core'; \
    if ($coreTag) { Write-Host "gocfl-cli: require gocfl-core $coreTag"; Require 'gocfl-cli' 'github.com/ocfl-archive/gocfl/gocfl-core/v4' $coreTag; $updates += "gocfl-core $coreTag" }; \
    $extTag = Latest 'gocfl-extensions'; \
    if ($extTag) { Write-Host "gocfl-cli: require gocfl-extensions $extTag"; Require 'gocfl-cli' 'github.com/ocfl-archive/gocfl/gocfl-extensions/v4' $extTag; $updates += "gocfl-extensions $extTag" }; \
    $govipsTag = Latest 'gocfl-extensions/govips'; \
    if ($govipsTag) { Write-Host "gocfl-cli: require gocfl-extensions/govips $govipsTag"; Require 'gocfl-cli' 'github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4' $govipsTag; $updates += "gocfl-extensions/govips $govipsTag" }; \
    $msg = $updates -join ', '; \
    if (TidyAndCommit 'gocfl-cli' "chore(gocfl-cli): require $msg") { $committed = $true }; \
    Write-Host 'gocfl-cli: verifying build with GOWORK=off'; \
    $old = $env:GOWORK; $env:GOWORK = 'off'; $tmp = [System.IO.Path]::GetTempFileName(); \
    Push-Location 'gocfl-cli'; \
    try { go build -o $tmp ./gocfl; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } } \
    finally { Pop-Location; if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp -Force }; if ($null -eq $old) { Remove-Item Env:GOWORK -ErrorAction SilentlyContinue } else { $env:GOWORK = $old } }; \
    $t = "gocfl-cli/$l"; Write-Host "=== Tagging $t ==="; \
    GitOk tag -a $t -m "gocfl-cli $l"; $tags += $t; \
  } else { WarnOutdated 'gocfl-cli' @('gocfl-core', 'gocfl-extensions', 'gocfl-extensions/govips') }; \
  Write-Host ''; Write-Host "Created tags: $($tags -join ', ')"; \
  if ($committed) { Write-Host "Push with: git push origin HEAD $($tags -join ' ')" } else { Write-Host "Push with: git push origin $($tags -join ' ')" }

# automatically bump lockstep patch tag (v4.x.y) across all modules
[windows]
tag-auto:
  @powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File scripts/auto-tag.ps1

# build gocfl with libvips and bundle required shared libraries into a zip under dist/
[unix]
build-vips-zip version="" include_modules="true":
  @set -euo pipefail; \
  if ! command -v go >/dev/null 2>&1 && [ -x /usr/local/go/bin/go ]; then \
    export PATH="/usr/local/go/bin:$PATH"; \
  fi; \
  missing=(); \
  for cmd in go gcc pkg-config zip; do \
    command -v "$cmd" >/dev/null 2>&1 || missing+=("$cmd"); \
  done; \
  if ! pkg-config --exists vips 2>/dev/null; then \
    missing+=("libvips-dev"); \
  fi; \
  if [ "${#missing[@]}" -gt 0 ]; then \
    echo "Fehlende Abhängigkeiten: ${missing[*]}" >&2; \
    echo "Unter Ubuntu/Debian/WSL installieren mit: sudo apt update && sudo apt install -y build-essential pkg-config libvips-dev zip" >&2; \
    exit 1; \
  fi; \
  ver="{{version}}"; \
  if [ -z "$ver" ]; then \
    ver="$(git tag -l 'gocfl-cli/v*' --sort=-v:refname | head -n1 | sed 's|^gocfl-cli/||')"; \
    ver="${ver:-dev}"; \
  fi; \
  os="$(go env GOOS)"; \
  arch="$(go env GOARCH)"; \
  out_name="gocfl_${ver}_${os}_${arch}_vips"; \
  stage="dist/${out_name}"; \
  zip_path="dist/${out_name}.zip"; \
  rm -rf "$stage" "$zip_path"; \
  mkdir -p "$stage/lib"; \
  echo "=== Building gocfl (${ver}, ${os}/${arch}, vips) ==="; \
  if [ "$os" = "linux" ]; then \
    (cd gocfl-cli && CGO_ENABLED=1 go build -tags=govips -ldflags='-s -w -extldflags "-Wl,-rpath,$ORIGIN/lib"' -o "../${stage}/gocfl" ./gocfl); \
  else \
    (cd gocfl-cli && CGO_ENABLED=1 go build -tags=govips -ldflags='-s -w' -o "../${stage}/gocfl" ./gocfl); \
  fi; \
  collect_targets=("${stage}/gocfl"); \
  if [ "{{include_modules}}" = "true" ]; then \
    libdir="$(pkg-config --variable=libdir vips)"; \
    moddir="$(find "$libdir" -maxdepth 1 -type d -name 'vips-modules-*' | head -n1 || true)"; \
    if [ -n "$moddir" ]; then \
      echo "=== Including vips modules from $moddir ==="; \
      cp -rL "$moddir" "$stage/lib/"; \
      while IFS= read -r -d '' mod; do \
        collect_targets+=("$mod"); \
      done < <(find "$moddir" -maxdepth 1 -type f -name '*.so*' -print0); \
    fi; \
  fi; \
  echo "=== Collecting shared libraries ==="; \
  if [ "$os" = "linux" ]; then \
    for target in "${collect_targets[@]}"; do \
      ldd "$target" | awk '/=> \// {print $3}'; \
    done | sort -u | while IFS= read -r lib; do \
      case "$(basename "$lib")" in \
        libc.so*|libpthread.so*|libdl.so*|libm.so*|librt.so*|libresolv.so*|ld-linux*) ;; \
        *) cp -L "$lib" "$stage/lib/" ;; \
      esac; \
    done; \
  elif [ "$os" = "darwin" ]; then \
    prefix="$(pkg-config --variable=prefix vips)"; \
    otool -L "${stage}/gocfl" | awk 'NR>1 {print $1}' | grep -E "^(${prefix}|/opt/homebrew|/usr/local)" | while IFS= read -r lib; do \
      cp -L "$lib" "$stage/lib/" || true; \
    done; \
  fi; \
  echo "=== Creating ${zip_path} ==="; \
  (cd dist && zip -r -q "${out_name}.zip" "${out_name}"); \
  rm -rf "$stage"; \
  echo "Done: ${zip_path}"

# build gocfl with libvips inside WSL (Linux) and bundle required shared libraries into a zip under dist/
[windows]
build-vips-zip-wsl version="" include_modules="true":
  @wsl -- bash -lc "just build-vips-zip '{{version}}' '{{include_modules}}'"

# build gocfl with libvips and bundle required DLLs into a zip under dist/
[windows]
build-vips-zip version="" include_modules="true":
  @$ErrorActionPreference = 'Stop'; \
  $ver = '{{version}}'; \
  if (-not $ver) { \
    $t = git tag -l 'gocfl-cli/v*' --sort=-v:refname | Select-Object -First 1; \
    if ($t) { $ver = $t -replace '^gocfl-cli/', '' } else { $ver = 'dev' }; \
  }; \
  $os = (go env GOOS).Trim(); \
  $arch = (go env GOARCH).Trim(); \
  $outName = "gocfl_${ver}_${os}_${arch}_vips"; \
  $stage = Join-Path 'dist' $outName; \
  $zipPath = Join-Path 'dist' "${outName}.zip"; \
  if (Test-Path -LiteralPath $stage) { Remove-Item -LiteralPath $stage -Recurse -Force }; \
  if (Test-Path -LiteralPath $zipPath) { Remove-Item -LiteralPath $zipPath -Force }; \
  New-Item -ItemType Directory -Path $stage -Force | Out-Null; \
  Write-Host "=== Building gocfl ($ver, $os/$arch, vips) ==="; \
  $oldCgo = $env:CGO_ENABLED; \
  $env:CGO_ENABLED = '1'; \
  $exePath = Join-Path (Resolve-Path $stage).Path 'gocfl.exe'; \
  Push-Location gocfl-cli; \
  try { \
    go build -tags=govips '-ldflags=-s -w' -o $exePath ./gocfl; \
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; \
  } finally { \
    Pop-Location; \
    if ($null -eq $oldCgo) { Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue } else { $env:CGO_ENABLED = $oldCgo }; \
  }; \
  $rawPrefix = (pkg-config --variable=prefix vips); \
  if ($LASTEXITCODE -ne 0 -or -not $rawPrefix) { Write-Error 'pkg-config could not locate vips'; exit 1 }; \
  $prefix = (Resolve-Path $rawPrefix.Trim()).Path; \
  $binDir = Join-Path $prefix 'bin'; \
  $startFiles = @($exePath); \
  if ('{{include_modules}}' -eq 'true') { \
    $modDir = Get-ChildItem (Join-Path $prefix 'lib') -Directory -Filter 'vips-modules-*' -ErrorAction SilentlyContinue | Select-Object -First 1; \
    if ($modDir) { \
      Write-Host "=== Including vips modules ($($modDir.Name)) ==="; \
      $modDest = Join-Path (Join-Path $stage 'lib') $modDir.Name; \
      New-Item -ItemType Directory -Path $modDest -Force | Out-Null; \
      $mods = Get-ChildItem $modDir.FullName -Filter '*.dll'; \
      foreach ($m in $mods) { \
        Copy-Item -LiteralPath $m.FullName -Destination $modDest -Force; \
        $startFiles += $m.FullName; \
      }; \
    }; \
  }; \
  Write-Host "=== Collecting DLLs from $binDir ==="; \
  $visited = [System.Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase); \
  $queue = [System.Collections.Generic.Queue[string]]::new(); \
  foreach ($f in $startFiles) { $queue.Enqueue($f) }; \
  while ($queue.Count -gt 0) { \
    $cur = $queue.Dequeue(); \
    foreach ($line in (objdump -p $cur 2>$null)) { \
      if ($line -match 'DLL Name:\s*(.+)$') { \
        $name = $Matches[1].Trim(); \
        $cand = Join-Path $binDir $name; \
        if ((Test-Path -LiteralPath $cand) -and $visited.Add($name)) { \
          $queue.Enqueue($cand); \
        }; \
      }; \
    }; \
  }; \
  foreach ($dll in $visited) { \
    Copy-Item -LiteralPath (Join-Path $binDir $dll) -Destination $stage -Force; \
  }; \
  Write-Host "Copied $($visited.Count) DLLs"; \
  Write-Host "=== Creating $zipPath ==="; \
  Compress-Archive -Path $stage -DestinationPath $zipPath -Force; \
  Remove-Item -LiteralPath $stage -Recurse -Force; \
  $sizeMb = [math]::Round((Get-Item -LiteralPath $zipPath).Length / 1MB, 1); \
  Write-Host "Done: $zipPath ($sizeMb MB)"
