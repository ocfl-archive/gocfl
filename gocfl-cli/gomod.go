package gocflcli

import _ "embed"

// GoMod contains the embedded go.mod file of gocfl-cli so the version command
// can distinguish direct dependencies from indirect ones in compiled binaries.
//
//go:embed go.mod
var GoMod []byte
