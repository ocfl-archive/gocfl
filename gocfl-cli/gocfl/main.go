//go:build !imagick && !(cgo && govips)

package main

import (
	"github.com/ocfl-archive/gocfl/gocfl-cli/gocfl/cmd"
)

/*
func init() {
	os.Setenv("SIEGFRIED_HOME", "c:/temp")
}
*/

func main() {
	cmd.Execute()
}
