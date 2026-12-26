# CLI helpers

set shell := ["bash", "-uc"]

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
  go test -coverprofile= ./gocfl-core/... ./gocfl-extensions/... ./gocfl-cli/...

# clear test cache
rm-test-cache:
  go clean -testcache

# docs
docs:
  godoc -http=localhost:6060

# init-submodules
init-sub:
  git submodule update --init --recursive.
