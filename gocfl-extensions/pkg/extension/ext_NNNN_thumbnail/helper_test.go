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

package ext_NNNN_thumbnail

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSplitWindowsCommand(t *testing.T) {
	dir := t.TempDir()
	spacedDir := filepath.Join(dir, "Program Files", "ffmpeg", "bin")
	require.NoError(t, os.MkdirAll(spacedDir, 0755))
	fakeExe := filepath.Join(spacedDir, "ffmpeg.exe")
	require.NoError(t, os.WriteFile(fakeExe, []byte("exe"), 0755))

	t.Run("unquoted executable with spaces and backslashes", func(t *testing.T) {
		cmd := fakeExe + `  -i {source} -lavfi showspectrumpic=s={width}x{height} {destination} `
		parts, err := splitWindowsCommand(cmd)
		require.NoError(t, err)
		require.Equal(t, []string{
			fakeExe,
			"-i",
			"{source}",
			"-lavfi",
			"showspectrumpic=s={width}x{height}",
			"{destination}",
		}, parts)
	})

	t.Run("quoted script path with spaces", func(t *testing.T) {
		cmd := `powershell -File "C:/Users/micro/.gocfl/scripts/video2thumb.ps1" -Source {source}`
		parts, err := splitWindowsCommand(cmd)
		require.NoError(t, err)
		require.Equal(t, []string{
			"powershell",
			"-File",
			"C:/Users/micro/.gocfl/scripts/video2thumb.ps1",
			"-Source",
			"{source}",
		}, parts)
	})

	t.Run("unterminated quote returns error", func(t *testing.T) {
		_, err := splitWindowsCommand(`powershell -File "unterminated.ps1`)
		require.Error(t, err)
	})
}

func TestGetFunctionByType(t *testing.T) {
	eng, err := getThumbnails(&ConfigThumbnail{
		Enabled: true,
		Function: map[string]*ConfigThumbnailFunction{
			"video": {
				ID:      "Video#01",
				Command: "ffmpeg -i {source} {destination}",
				Mime:    []string{"video/.+"},
				Types:   []string{" Video "},
			},
			"audio": {
				ID:      "Audio#01",
				Command: "ffmpeg -i {source} {destination}",
				Mime:    []string{"audio/.+"},
				Types:   []string{"audio"},
			},
		},
	})
	require.NoError(t, err)

	fn, err := eng.GetFunctionByType("VIDEO")
	require.NoError(t, err)
	require.Equal(t, "Video#01", fn.GetID())

	fn, err = eng.GetFunctionByType(" audio ")
	require.NoError(t, err)
	require.Equal(t, "Audio#01", fn.GetID())

	_, err = eng.GetFunctionByType("   ")
	require.Error(t, err)

	_, err = eng.GetFunctionByType("text")
	require.Error(t, err)
}
