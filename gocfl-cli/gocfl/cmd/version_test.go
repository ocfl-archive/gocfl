// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"bytes"
	"runtime/debug"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/info"
	"github.com/stretchr/testify/require"
)

func TestParseDirectRequires(t *testing.T) {
	sample := []byte(`module github.com/example/app

go 1.27.4

require github.com/single/direct v1.0.0
require github.com/single/indirect v0.1.0 // indirect

require (
	// comment inside block
	github.com/block/first v1.2.3
	github.com/block/second v2.0.0 // note
	github.com/block/indirect v0.9.9 // indirect
)
`)

	mods := info.ParseDirectRequires(sample)
	require.Equal(t, []info.ModuleInfo{
		{Path: "github.com/single/direct", Version: "v1.0.0"},
		{Path: "github.com/block/first", Version: "v1.2.3"},
		{Path: "github.com/block/second", Version: "v2.0.0"},
	}, mods)
}

func TestFormatVersionInfoFromBuildInfo(t *testing.T) {
	sample := []byte(`module github.com/example/app

go 1.27.4

require (
	github.com/example/dep v1.0.0
	github.com/example/replaced v2.0.0
	github.com/example/indirect v0.1.0 // indirect
)
`)
	bi := &debug.BuildInfo{
		GoVersion: "go1.27.5",
		Main: debug.Module{
			Path:    "github.com/example/app",
			Version: "v1.2.3",
		},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abcdef123456"},
			{Key: "vcs.time", Value: "2026-12-26T12:00:00Z"},
			{Key: "vcs.modified", Value: "true"},
		},
		Deps: []*debug.Module{
			{Path: "github.com/example/dep", Version: "v1.0.1"},
			{
				Path:    "github.com/example/replaced",
				Version: "v2.0.0",
				Replace: &debug.Module{Path: "../replaced", Version: ""},
			},
			{Path: "github.com/example/indirect", Version: "v0.1.0"},
		},
	}

	got := info.FormatVersionInfoFromBuildInfo(sample, bi)
	expected := `module github.com/example/app v1.2.3
go go1.27.5
vcs.revision abcdef123456
vcs.time 2026-12-26T12:00:00Z
vcs.modified true

require (
	github.com/example/dep v1.0.1
	github.com/example/replaced v2.0.0 => ../replaced
)
`
	require.Equal(t, expected, got)
}

func TestVersionCommand(t *testing.T) {
	var out bytes.Buffer

	ResetForTest()
	root := GetRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"version"})

	require.NoError(t, root.Execute())

	output := out.String()
	require.Contains(t, output, "module ")
	require.Contains(t, output, "go go")
	require.Contains(t, output, "require (")
	require.Contains(t, output, "\tgithub.com/ocfl-archive/gocfl/gocfl-core/v4 ")
	require.Contains(t, output, "\tgithub.com/spf13/cobra ")
	require.NotContains(t, output, "// indirect")
	require.NotContains(t, output, "Duration:")
}
