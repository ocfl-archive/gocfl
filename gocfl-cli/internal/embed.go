package internal

import (
	"embed"
)

//go:embed errors.toml base.toml profiles/*.toml
var FS embed.FS
