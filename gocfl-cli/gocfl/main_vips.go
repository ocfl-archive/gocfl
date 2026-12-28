//go:build cgo && govips

package main

import (
	"fmt"
	"os"

	"github.com/davidbyttow/govips/v2/vips"
	"github.com/ocfl-archive/gocfl/gocfl-cli/gocfl/cmd"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/govips"
	_ "github.com/ocfl-archive/indexer/govips/v3"
)

func main() {
	if err := vips.Startup(nil); err != nil {
		fmt.Fprintf(os.Stderr, "govips failed to start libvips: %v\n", err)
		os.Exit(1)
	}
	defer vips.Shutdown()

	cmd.Execute()
}
