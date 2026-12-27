//go:build cgo && govips

package main

import (
	"github.com/davidbyttow/govips/v2/vips"
	"github.com/ocfl-archive/gocfl/gocfl-cli/gocfl/cmd"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/govips"
	_ "github.com/ocfl-archive/indexer/govips/v3"
)

func main() {
	vips.Startup(nil)
	defer vips.Shutdown()

	cmd.Execute()
}
