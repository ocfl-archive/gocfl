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
    (cd gocfl-extensions && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core@${CORE_TAG}"); \
    (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core@${CORE_TAG}"); \
  else \
    echo "gocfl-core: no tag found (skipped)"; \
  fi; \
  EXT_TAG=$(git tag -l 'gocfl-extensions/v*' --sort=-v:refname | head -n1 | sed 's|^gocfl-extensions/||'); \
  if [ -n "$EXT_TAG" ]; then \
    echo "gocfl-extensions -> $EXT_TAG"; \
    (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions@${EXT_TAG}"); \
  else \
    echo "gocfl-extensions: no tag found (skipped)"; \
  fi

# sync internal submodule versions in go.mod from latest git tags
[windows]
sync-deps:
  @$ErrorActionPreference = 'Stop'; \
  $coreTag = (git tag -l 'gocfl-core/v*' --sort=-v:refname | Select-Object -First 1) -replace '^gocfl-core/', ''; \
  if ($coreTag) { \
    Write-Host "gocfl-core -> $coreTag"; \
    Push-Location gocfl-extensions; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-core@$coreTag" } finally { Pop-Location }; \
    Push-Location gocfl-cli; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-core@$coreTag" } finally { Pop-Location }; \
  } else { \
    Write-Host 'gocfl-core: no tag found (skipped)'; \
  }; \
  $extTag = (git tag -l 'gocfl-extensions/v*' --sort=-v:refname | Select-Object -First 1) -replace '^gocfl-extensions/', ''; \
  if ($extTag) { \
    Write-Host "gocfl-extensions -> $extTag"; \
    Push-Location gocfl-cli; try { go mod edit "-require=github.com/ocfl-archive/gocfl/gocfl-extensions@$extTag" } finally { Pop-Location }; \
  } else { \
    Write-Host 'gocfl-extensions: no tag found (skipped)'; \
  }

# update dependencies and tidy go.mod/go.sum in all submodules
[unix]
update:
  @set -e; \
  for mod in gocfl-core gocfl-extensions gocfl-cli; do \
    echo "=== $mod ==="; \
    (cd "$mod" && go get -u ./... && go mod tidy); \
  done

# update dependencies and tidy go.mod/go.sum in all submodules
[windows]
update:
  @$ErrorActionPreference = 'Stop'; \
  foreach ($mod in @('gocfl-core', 'gocfl-extensions', 'gocfl-cli')) { \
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
  @for mod in gocfl-core gocfl-extensions gocfl-cli; do \
    t=$(git tag -l "${mod}/v*" --sort=-v:refname | head -n1 | sed "s|^${mod}/||"); \
    echo "${mod}: ${t:-none}"; \
  done

# show latest git tags for all submodules
[windows]
gettag:
  @foreach ($mod in @('gocfl-core', 'gocfl-extensions', 'gocfl-cli')) { \
    $t = git tag -l "$mod/v*" --sort=-v:refname | Select-Object -First 1; \
    if ($t) { $t = $t -replace "^$mod/", '' } else { $t = 'none' }; \
    Write-Host "${mod}: $t"; \
  }

# sync internal deps and tag submodules in order (core -> extensions -> cli); use 'x' to skip
[unix]
tag core extensions cli:
  @set -euo pipefail; \
  check() { \
    local name="$1" val="$2" mod="$3"; \
    [[ "$val" =~ ^[xX]$ ]] && return 0; \
    [[ "$val" == v* ]] || { echo "Invalid version '$val' for $name. Use v* (e.g. v0.0.2) or 'x'." >&2; exit 1; }; \
    git rev-parse -q --verify "refs/tags/${mod}/${val}" >/dev/null && { echo "Tag '${mod}/${val}' already exists." >&2; exit 1; }; \
    return 0; \
  }; \
  latest() { git tag -l "$1/v*" --sort=-v:refname | head -n1 | sed "s|^$1/||"; }; \
  check core "{{core}}" gocfl-core; \
  check extensions "{{extensions}}" gocfl-extensions; \
  check cli "{{cli}}" gocfl-cli; \
  if [[ "{{core}}" =~ ^[xX]$ && "{{extensions}}" =~ ^[xX]$ && "{{cli}}" =~ ^[xX]$ ]]; then \
    echo "Nothing to release (all arguments are x)."; exit 0; \
  fi; \
  dirty="$(git status --porcelain --untracked-files=no)"; \
  if [ -n "$dirty" ]; then echo "Working tree has uncommitted changes to tracked files:" >&2; echo "$dirty" >&2; exit 1; fi; \
  tags=(); committed=0; \
  if [[ ! "{{core}}" =~ ^[xX]$ ]]; then \
    t="gocfl-core/{{core}}"; echo "=== Tagging $t ==="; \
    git tag -a "$t" -m "gocfl-core {{core}}"; tags+=("$t"); \
  fi; \
  if [[ ! "{{extensions}}" =~ ^[xX]$ ]]; then \
    core_tag="$(latest gocfl-core)"; \
    if [ -n "$core_tag" ]; then \
      echo "gocfl-extensions: require gocfl-core $core_tag"; \
      (cd gocfl-extensions && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core@${core_tag}"); \
      if ! git diff --quiet -- gocfl-extensions/go.mod; then \
        git add gocfl-extensions/go.mod; \
        git commit -m "chore(gocfl-extensions): require gocfl-core ${core_tag}"; \
        committed=1; \
      fi; \
    fi; \
    t="gocfl-extensions/{{extensions}}"; echo "=== Tagging $t ==="; \
    git tag -a "$t" -m "gocfl-extensions {{extensions}}"; tags+=("$t"); \
  fi; \
  if [[ ! "{{cli}}" =~ ^[xX]$ ]]; then \
    updates=(); \
    core_tag="$(latest gocfl-core)"; \
    if [ -n "$core_tag" ]; then \
      echo "gocfl-cli: require gocfl-core $core_tag"; \
      (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-core@${core_tag}"); \
      updates+=("gocfl-core ${core_tag}"); \
    fi; \
    ext_tag="$(latest gocfl-extensions)"; \
    if [ -n "$ext_tag" ]; then \
      echo "gocfl-cli: require gocfl-extensions $ext_tag"; \
      (cd gocfl-cli && go mod edit -require="github.com/ocfl-archive/gocfl/gocfl-extensions@${ext_tag}"); \
      updates+=("gocfl-extensions ${ext_tag}"); \
    fi; \
    if ! git diff --quiet -- gocfl-cli/go.mod; then \
      msg="$(printf '%s, ' "${updates[@]}")"; msg="${msg%, }"; \
      git add gocfl-cli/go.mod; \
      git commit -m "chore(gocfl-cli): require ${msg}"; \
      committed=1; \
    fi; \
    t="gocfl-cli/{{cli}}"; echo "=== Tagging $t ==="; \
    git tag -a "$t" -m "gocfl-cli {{cli}}"; tags+=("$t"); \
  fi; \
  echo ""; echo "Created tags: ${tags[*]}"; \
  if [ "$committed" -eq 1 ]; then echo "Push with: git push origin HEAD ${tags[*]}"; else echo "Push with: git push origin ${tags[*]}"; fi

# sync internal deps and tag submodules in order (core -> extensions -> cli); use 'x' to skip
[windows]
tag core extensions cli:
  @$ErrorActionPreference = 'Stop'; \
  function Check($name, $val, $mod) { \
    if ($val -eq 'x' -or $val -eq 'X') { return }; \
    if (-not $val.StartsWith('v')) { Write-Error "Invalid version '$val' for $name. Use v* (e.g. v0.0.2) or 'x'."; exit 1 }; \
    git rev-parse -q --verify "refs/tags/$mod/$val" *> $null; \
    if ($LASTEXITCODE -eq 0) { Write-Error "Tag '$mod/$val' already exists."; exit 1 }; \
  }; \
  function Latest($mod) { $t = git tag -l "$mod/v*" --sort=-v:refname | Select-Object -First 1; if ($t) { return ($t -replace "^$mod/", '') }; return '' }; \
  function Require($dir, $path, $ver) { Push-Location $dir; try { go mod edit "-require=$path@$ver"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } } finally { Pop-Location } }; \
  function GitOk { & git @args; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }; \
  $c = '{{core}}'; $e = '{{extensions}}'; $l = '{{cli}}'; \
  Check 'core' $c 'gocfl-core'; Check 'extensions' $e 'gocfl-extensions'; Check 'cli' $l 'gocfl-cli'; \
  if ($c -in @('x','X') -and $e -in @('x','X') -and $l -in @('x','X')) { Write-Host 'Nothing to release (all arguments are x).'; exit 0 }; \
  $dirty = git status --porcelain --untracked-files=no; \
  if ($dirty) { Write-Error "Working tree has uncommitted changes to tracked files:`n$dirty"; exit 1 }; \
  $tags = @(); $committed = $false; \
  if ($c -notin @('x','X')) { \
    $t = "gocfl-core/$c"; Write-Host "=== Tagging $t ==="; \
    GitOk tag -a $t -m "gocfl-core $c"; $tags += $t; \
  }; \
  if ($e -notin @('x','X')) { \
    $coreTag = Latest 'gocfl-core'; \
    if ($coreTag) { \
      Write-Host "gocfl-extensions: require gocfl-core $coreTag"; \
      Require 'gocfl-extensions' 'github.com/ocfl-archive/gocfl/gocfl-core' $coreTag; \
      git diff --quiet -- gocfl-extensions/go.mod; \
      if ($LASTEXITCODE -ne 0) { GitOk add gocfl-extensions/go.mod; GitOk commit -m "chore(gocfl-extensions): require gocfl-core $coreTag"; $committed = $true }; \
    }; \
    $t = "gocfl-extensions/$e"; Write-Host "=== Tagging $t ==="; \
    GitOk tag -a $t -m "gocfl-extensions $e"; $tags += $t; \
  }; \
  if ($l -notin @('x','X')) { \
    $updates = @(); \
    $coreTag = Latest 'gocfl-core'; \
    if ($coreTag) { Write-Host "gocfl-cli: require gocfl-core $coreTag"; Require 'gocfl-cli' 'github.com/ocfl-archive/gocfl/gocfl-core' $coreTag; $updates += "gocfl-core $coreTag" }; \
    $extTag = Latest 'gocfl-extensions'; \
    if ($extTag) { Write-Host "gocfl-cli: require gocfl-extensions $extTag"; Require 'gocfl-cli' 'github.com/ocfl-archive/gocfl/gocfl-extensions' $extTag; $updates += "gocfl-extensions $extTag" }; \
    git diff --quiet -- gocfl-cli/go.mod; \
    if ($LASTEXITCODE -ne 0) { $msg = $updates -join ', '; GitOk add gocfl-cli/go.mod; GitOk commit -m "chore(gocfl-cli): require $msg"; $committed = $true }; \
    $t = "gocfl-cli/$l"; Write-Host "=== Tagging $t ==="; \
    GitOk tag -a $t -m "gocfl-cli $l"; $tags += $t; \
  }; \
  Write-Host ''; Write-Host "Created tags: $($tags -join ', ')"; \
  if ($committed) { Write-Host "Push with: git push origin HEAD $($tags -join ' ')" } else { Write-Host "Push with: git push origin $($tags -join ' ')" }
