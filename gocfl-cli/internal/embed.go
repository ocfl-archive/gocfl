package internal

import (
	"embed"
)

//go:embed errors.toml default.toml
var FS embed.FS
