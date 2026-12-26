//go:build vips

package main

import (
	"github.com/davidbyttow/govips/v2/vips"
	"github.com/ocfl-archive/gocfl/gocfl-cli/gocfl/cmd"
)

func main() {
	vips.Startup(nil)
	defer vips.Shutdown()

	cmd.Execute()
}
