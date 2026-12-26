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

# create an annotated git tag for a submodule (core, extensions, cli)
[unix]
tag module version:
  @set -e; \
  case "{{module}}" in \
    core|extensions|cli) mod="gocfl-{{module}}" ;; \
    *) echo "Invalid module '{{module}}'. Use: core, extensions, or cli" >&2; exit 1 ;; \
  esac; \
  case "{{version}}" in \
    v*) ;; \
    *) echo "Invalid tag '{{version}}'. Tag must start with 'v' (e.g. v0.0.1)" >&2; exit 1 ;; \
  esac; \
  full_tag="${mod}/{{version}}"; \
  git tag -a "$full_tag" -m "${mod} {{version}}"; \
  echo "Created tag: $full_tag"; \
  echo "Push with: git push origin $full_tag"

# create an annotated git tag for a submodule (core, extensions, cli)
[windows]
tag module version:
  @$ErrorActionPreference = 'Stop'; \
  $m = '{{module}}'; \
  $v = '{{version}}'; \
  if ($m -notin @('core', 'extensions', 'cli')) { \
    Write-Error "Invalid module '$m'. Use: core, extensions, or cli"; exit 1 \
  }; \
  if (-not $v.StartsWith('v')) { \
    Write-Error "Invalid tag '$v'. Tag must start with 'v' (e.g. v0.0.1)"; exit 1 \
  }; \
  $mod = "gocfl-$m"; \
  $fullTag = "$mod/$v"; \
  git tag -a $fullTag -m "$mod $v"; \
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; \
  Write-Host "Created tag: $fullTag"; \
  Write-Host "Push with: git push origin $fullTag"
